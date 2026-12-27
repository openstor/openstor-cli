package cmd

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/openstor/openstor-sdk/v8/pkg/encrypt"
)

func eventHoldCopyMetadata() map[string]string {
	return map[string]string{
		AmzObjectLockMode:                            "GOVERNANCE",
		AmzObjectLockRetainUntilDate:                 "2099-01-01T00:00:00Z",
		"X-Amz-Object-Lock-Event-Hold":               "ON",
		"X-Amz-Object-Lock-Event-Hold-Duration-Days": "7",
	}
}

func ssecHeaders(key []byte) (algorithm, encodedKey, encodedMD5 string) {
	sum := md5.Sum(key)
	return "AES256", base64.StdEncoding.EncodeToString(key), base64.StdEncoding.EncodeToString(sum[:])
}

func assertDestinationSSEC(t *testing.T, headers http.Header, key []byte) {
	t.Helper()
	algorithm, encodedKey, encodedMD5 := ssecHeaders(key)
	if got := headers.Get(encrypt.SseCustomerAlgorithm); got != algorithm {
		t.Errorf("destination SSE-C algorithm = %q, want %q", got, algorithm)
	}
	if got := headers.Get(encrypt.SseCustomerKey); got != encodedKey {
		t.Errorf("destination SSE-C key = %q, want %q", got, encodedKey)
	}
	if got := headers.Get(encrypt.SseCustomerKeyMD5); got != encodedMD5 {
		t.Errorf("destination SSE-C key MD5 = %q, want %q", got, encodedMD5)
	}
}

func assertSourceSSECCopy(t *testing.T, headers http.Header, key []byte) {
	t.Helper()
	algorithm, encodedKey, encodedMD5 := ssecHeaders(key)
	if got := headers.Get(encrypt.SseCopyCustomerAlgorithm); got != algorithm {
		t.Errorf("source SSE-C copy algorithm = %q, want %q", got, algorithm)
	}
	if got := headers.Get(encrypt.SseCopyCustomerKey); got != encodedKey {
		t.Errorf("source SSE-C copy key = %q, want %q", got, encodedKey)
	}
	if got := headers.Get(encrypt.SseCopyCustomerKeyMD5); got != encodedMD5 {
		t.Errorf("source SSE-C copy key MD5 = %q, want %q", got, encodedMD5)
	}
}

func TestEventHoldCopySingleAppliesDestinationSSEC(t *testing.T) {
	sourceKey := []byte("0123456789abcdef0123456789abcdef")
	destinationKey := []byte("abcdef0123456789abcdef0123456789")
	sourceSSE, err := encrypt.NewSSEC(sourceKey)
	if err != nil {
		t.Fatal(err)
	}
	destinationSSE, err := encrypt.NewSSEC(destinationKey)
	if err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name             string
		size             int64
		disableMultipart bool
	}{
		{name: "small-default", size: 4096},
		{name: "disable-multipart-large", size: 65 << 20, disableMultipart: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			var mu sync.Mutex
			var observed http.Header
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("location") {
					w.Header().Set("Content-Type", "application/xml")
					fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
					return
				}
				requests.Add(1)
				if r.Method != http.MethodPut || r.URL.Path != "/bucket/dest" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				mu.Lock()
				observed = r.Header.Clone()
				mu.Unlock()
				w.Header().Set("Content-Type", "application/xml")
				fmt.Fprint(w, `<CopyObjectResult><ETag>"etag"</ETag><LastModified>2026-10-08T00:00:00Z</LastModified></CopyObjectResult>`)
			}))
			defer server.Close()

			client := eventHoldTestClient(t, server.URL+"/bucket/dest")
			err := client.Copy(context.Background(), "store/bucket/source", CopyOptions{
				metadata:         eventHoldCopyMetadata(),
				size:             test.size,
				srcSSE:           sourceSSE,
				tgtSSE:           destinationSSE,
				disableMultipart: test.disableMultipart,
			}, nil)
			if err != nil {
				t.Fatalf("Copy() error = %v", err)
			}
			if requests.Load() != 1 {
				t.Fatalf("requests = %d, want 1", requests.Load())
			}
			mu.Lock()
			headers := observed.Clone()
			mu.Unlock()
			assertDestinationSSEC(t, headers, destinationKey)
			assertSourceSSECCopy(t, headers, sourceKey)
			if got := headers.Get("X-Amz-Object-Lock-Event-Hold"); got != "ON" {
				t.Errorf("event hold = %q, want ON", got)
			}
			if got := headers.Get("X-Amz-Object-Lock-Event-Hold-Duration-Days"); got != "7" {
				t.Errorf("event hold duration = %q, want 7", got)
			}
			if got := headers.Get("X-Amz-Meta-X-Amz-Server-Side-Encryption-Customer-Key"); got != "" {
				t.Errorf("destination SSE-C key leaked into user metadata: %q", got)
			}
		})
	}
}

func TestCopyHeaderMetadataPreservesExactServerSideEncryption(t *testing.T) {
	headers := copyHeaderMetadata(map[string]string{
		"X-Amz-Server-Side-Encryption":                    "AES256",
		"x-amz-server-side-encryption-customer-algorithm": "AES256",
		"custom": "value",
	})
	if got := headers["X-Amz-Server-Side-Encryption"]; got != "AES256" {
		t.Fatalf("exact X-Amz-Server-Side-Encryption = %q (headers=%v), want AES256", got, headers)
	}
	if got := headers["x-amz-server-side-encryption-customer-algorithm"]; got != "AES256" {
		t.Fatalf("SSE-C algorithm = %q (headers=%v), want AES256", got, headers)
	}
	for key := range headers {
		if strings.HasPrefix(strings.ToLower(key), "x-amz-meta-x-amz-server-side-encryption") {
			t.Fatalf("server-side-encryption header was wrapped as user metadata: %v", headers)
		}
	}
	if got := headers["X-Amz-Meta-custom"]; got != "value" {
		t.Fatalf("user metadata custom = %q, want value", got)
	}
}

func TestEventHoldCopyComposeAppliesDestinationSSECAndSourceETagToEveryPart(t *testing.T) {
	sourceKey := []byte("0123456789abcdef0123456789abcdef")
	destinationKey := []byte("abcdef0123456789abcdef0123456789")
	sourceSSE, err := encrypt.NewSSEC(sourceKey)
	if err != nil {
		t.Fatal(err)
	}
	destinationSSE, err := encrypt.NewSSEC(destinationKey)
	if err != nil {
		t.Fatal(err)
	}
	size := cliMaxPartSize + 10

	var mu sync.Mutex
	var initiation http.Header
	var partHeaders []http.Header
	var partNumbers []string
	var statVersionID string
	var statSourceSSE string
	var statOrder, initiationOrder int
	sequence := 0
	completed := false
	aborted := false

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
			return
		}
		mu.Lock()
		sequence++
		current := sequence
		mu.Unlock()
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodHead && r.URL.Path == "/bucket/source":
			mu.Lock()
			statOrder = current
			statVersionID = q.Get("versionId")
			statSourceSSE = r.Header.Get(encrypt.SseCustomerAlgorithm)
			mu.Unlock()
			w.Header().Set("ETag", `"source-etag"`)
			w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
			w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && q.Has("uploads"):
			mu.Lock()
			initiationOrder = current
			initiation = r.Header.Clone()
			mu.Unlock()
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<InitiateMultipartUploadResult><Bucket>bucket</Bucket><Key>dest</Key><UploadId>upload-ssec</UploadId></InitiateMultipartUploadResult>`)
		case r.Method == http.MethodPut && q.Get("uploadId") == "upload-ssec":
			mu.Lock()
			partHeaders = append(partHeaders, r.Header.Clone())
			partNumbers = append(partNumbers, q.Get("partNumber"))
			mu.Unlock()
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprintf(w, `<CopyObjectPartResult><ETag>"part-%s"</ETag><LastModified>2026-10-08T00:00:00Z</LastModified></CopyObjectPartResult>`, q.Get("partNumber"))
		case r.Method == http.MethodPost && q.Get("uploadId") == "upload-ssec":
			_, _ = io.Copy(io.Discard, r.Body)
			mu.Lock()
			completed = true
			mu.Unlock()
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<CompleteMultipartUploadResult><Bucket>bucket</Bucket><Key>dest</Key><ETag>"complete-etag"</ETag></CompleteMultipartUploadResult>`)
		case r.Method == http.MethodDelete && q.Get("uploadId") == "upload-ssec":
			mu.Lock()
			aborted = true
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	client := eventHoldTestClient(t, server.URL+"/bucket/dest")
	perr := client.Copy(context.Background(), "store/bucket/source", CopyOptions{
		metadata:  eventHoldCopyMetadata(),
		size:      size,
		srcSSE:    sourceSSE,
		tgtSSE:    destinationSSE,
		versionID: "version-1",
	}, nil)
	if perr != nil {
		t.Fatalf("Copy() error = %v", perr)
	}

	mu.Lock()
	defer mu.Unlock()
	if statOrder == 0 || initiationOrder == 0 || statOrder >= initiationOrder {
		t.Fatalf("source stat order = %d, multipart initiation order = %d; want stat before initiation", statOrder, initiationOrder)
	}
	if statVersionID != "version-1" {
		t.Errorf("source stat versionId = %q, want version-1", statVersionID)
	}
	if statSourceSSE != "AES256" {
		t.Errorf("source stat SSE-C algorithm = %q, want AES256", statSourceSSE)
	}
	assertDestinationSSEC(t, initiation, destinationKey)
	if got := initiation.Get("X-Amz-Object-Lock-Event-Hold"); got != "ON" {
		t.Errorf("initiation event hold = %q, want ON", got)
	}
	if len(partHeaders) != 2 {
		t.Fatalf("UploadPartCopy requests = %d, want 2 (parts=%v)", len(partHeaders), partNumbers)
	}
	for index, headers := range partHeaders {
		assertDestinationSSEC(t, headers, destinationKey)
		assertSourceSSECCopy(t, headers, sourceKey)
		if got := headers.Get("X-Amz-Copy-Source-If-Match"); got != "source-etag" {
			t.Errorf("part %d copy-source-if-match = %q, want source-etag", index+1, got)
		}
		if got := headers.Get("X-Amz-Copy-Source"); !strings.Contains(got, "versionId=version-1") {
			t.Errorf("part %d copy-source = %q, want versionId=version-1", index+1, got)
		}
	}
	if !completed || aborted {
		t.Errorf("completed = %v, aborted = %v; want completed without abort", completed, aborted)
	}
}

func TestEventHoldCopyRejectsInvalidSizesBeforeDispatch(t *testing.T) {
	cases := []struct {
		name             string
		size             int64
		disableMultipart bool
	}{
		{name: "above-object-ceiling", size: cliMaxObjectSize + 1},
		{name: "above-part-layout", size: cliMaxPartSize*cliMaxPartsCount + 1},
		{name: "above-single-copy", size: cliMaxSinglePutObjectSize + 1, disableMultipart: true},
		{name: "unknown-negative", size: -1},
		{name: "unknown-zero", size: 0},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("location") {
					w.Header().Set("Content-Type", "application/xml")
					fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
					return
				}
				requests.Add(1)
				if r.Method == http.MethodPost && r.URL.Query().Has("uploads") {
					w.WriteHeader(http.StatusInternalServerError)
					fmt.Fprint(w, `<Error><Code>InternalError</Code><Message>unexpected initiation</Message></Error>`)
					return
				}
				if r.Method == http.MethodHead {
					w.Header().Set("ETag", `"etag"`)
					w.Header().Set("Content-Length", strconv.FormatInt(test.size, 10))
					w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
					w.WriteHeader(http.StatusOK)
					return
				}
				w.Header().Set("Content-Type", "application/xml")
				fmt.Fprint(w, `<CopyObjectResult><ETag>"etag"</ETag><LastModified>2026-10-08T00:00:00Z</LastModified></CopyObjectResult>`)
			}))
			defer server.Close()

			client := eventHoldTestClient(t, server.URL+"/bucket/dest")
			err := client.Copy(context.Background(), "store/bucket/source", CopyOptions{
				metadata:         eventHoldCopyMetadata(),
				size:             test.size,
				disableMultipart: test.disableMultipart,
			}, nil)
			if err == nil {
				t.Fatal("Copy accepted an invalid event-hold copy size")
			}
			if requests.Load() != 0 {
				t.Fatalf("Copy dispatched %d request(s) before rejecting size %d", requests.Load(), test.size)
			}
		})
	}
}

func TestEventHoldCopyComposeRejectsChangedSourceBeforeInitiation(t *testing.T) {
	const requestedSize = int64(65 << 20)
	for _, test := range []struct {
		name         string
		statSize     int64
		statETag     string
		sourceChange bool
	}{
		{name: "changed-size", statSize: requestedSize + 1, statETag: "source-etag"},
		{name: "changed-etag-during-parts", statSize: requestedSize, statETag: "stat-etag", sourceChange: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var uploads atomic.Int32
			var aborted atomic.Bool
			var completed atomic.Bool
			var mu sync.Mutex
			var partIfMatch string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Has("location") {
					w.Header().Set("Content-Type", "application/xml")
					fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
					return
				}
				q := r.URL.Query()
				switch {
				case r.Method == http.MethodHead && r.URL.Path == "/bucket/source":
					w.Header().Set("ETag", fmt.Sprintf(`"%s"`, test.statETag))
					w.Header().Set("Content-Length", strconv.FormatInt(test.statSize, 10))
					w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
					w.Header().Set("Content-Type", "application/octet-stream")
					w.WriteHeader(http.StatusOK)
				case r.Method == http.MethodPost && q.Has("uploads"):
					uploads.Add(1)
					w.Header().Set("Content-Type", "application/xml")
					fmt.Fprint(w, `<InitiateMultipartUploadResult><Bucket>bucket</Bucket><Key>dest</Key><UploadId>upload-change</UploadId></InitiateMultipartUploadResult>`)
				case r.Method == http.MethodPut && q.Get("uploadId") == "upload-change":
					mu.Lock()
					partIfMatch = r.Header.Get("X-Amz-Copy-Source-If-Match")
					mu.Unlock()
					if test.sourceChange {
						// The stored source has a newer ETag, so If-Match against the
						// stat generation fails before the part can be written.
						w.WriteHeader(http.StatusPreconditionFailed)
						fmt.Fprint(w, `<Error><Code>PreconditionFailed</Code><Message>source changed</Message></Error>`)
						return
					}
					w.Header().Set("Content-Type", "application/xml")
					fmt.Fprint(w, `<CopyObjectPartResult><ETag>"part-etag"</ETag><LastModified>2026-10-08T00:00:00Z</LastModified></CopyObjectPartResult>`)
				case r.Method == http.MethodPost && q.Get("uploadId") == "upload-change":
					_, _ = io.Copy(io.Discard, r.Body)
					completed.Store(true)
					w.Header().Set("Content-Type", "application/xml")
					fmt.Fprint(w, `<CompleteMultipartUploadResult><Bucket>bucket</Bucket><Key>dest</Key><ETag>"complete-etag"</ETag></CompleteMultipartUploadResult>`)
				case r.Method == http.MethodDelete && q.Get("uploadId") == "upload-change":
					aborted.Store(true)
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()

			client := eventHoldTestClient(t, server.URL+"/bucket/dest")
			err := client.Copy(context.Background(), "store/bucket/source", CopyOptions{
				metadata: eventHoldCopyMetadata(),
				size:     requestedSize,
			}, nil)
			if test.sourceChange {
				if err == nil {
					t.Fatal("Copy succeeded after source changed during parts")
				}
				if uploads.Load() != 1 {
					t.Fatalf("multipart uploads = %d, want 1", uploads.Load())
				}
				mu.Lock()
				gotIfMatch := partIfMatch
				mu.Unlock()
				if gotIfMatch != test.statETag {
					t.Fatalf("part copy-source-if-match = %q, want %q", gotIfMatch, test.statETag)
				}
				if !aborted.Load() || completed.Load() {
					t.Fatalf("aborted = %v, completed = %v; want failed part copy aborted without completion", aborted.Load(), completed.Load())
				}
				return
			}
			if err == nil {
				t.Fatal("Copy succeeded after source size changed")
			}
			if uploads.Load() != 0 {
				t.Fatalf("multipart uploads = %d, want 0 before initiation", uploads.Load())
			}
		})
	}
}
