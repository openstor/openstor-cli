package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	minio "github.com/openstor/openstor-sdk/v8"
	"github.com/openstor/openstor-sdk/v8/pkg/credentials"
	"github.com/urfave/cli/v3"
)

func eventHoldTestClient(t *testing.T, endpoint string) *S3Client {
	t.Helper()
	client, err := newFactory()(&Config{
		HostURL: endpoint, AccessKey: "access", SecretKey: "secret-key", Signature: "s3v4",
	})
	if err != nil {
		t.Fatal(err)
	}
	s3, ok := client.(*S3Client)
	if !ok {
		t.Fatalf("client type = %T, want *S3Client", client)
	}
	return s3
}

func TestEventHoldOptionsAreRegisteredForRetentionCopyAndMirror(t *testing.T) {
	for name, flags := range map[string][]cli.Flag{
		"cp":            cpFlags,
		"mirror":        mirrorFlags,
		"retention set": retentionSetFlags,
	} {
		found := map[string]bool{}
		for _, flag := range flags {
			for _, flagName := range flag.Names() {
				found[flagName] = true
			}
		}
		for _, want := range []string{"event-hold", "event-hold-duration"} {
			if !found[want] {
				t.Errorf("%s command is missing --%s", name, want)
			}
		}
	}
}

func TestS3PutSendsEventHoldHeaders(t *testing.T) {
	var requests atomic.Int32
	var observed http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
			return
		}
		requests.Add(1)
		if r.Method != http.MethodPut || r.URL.Path != "/bucket/object" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = io.Copy(io.Discard, r.Body)
		observed = r.Header.Clone()
		w.Header().Set("ETag", `"etag"`)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := eventHoldTestClient(t, server.URL+"/bucket/object")
	_, perr := client.Put(context.Background(), strings.NewReader("payload"), 7, nil, PutOptions{
		metadata: map[string]string{
			AmzObjectLockMode:                            "GOVERNANCE",
			"X-Amz-Object-Lock-Event-Hold":               "ON",
			"X-Amz-Object-Lock-Event-Hold-Duration-Days": "7",
		},
	})
	if perr != nil {
		t.Fatalf("Put() error = %v", perr)
	}
	if requests.Load() != 1 {
		t.Fatalf("requests = %d, want 1", requests.Load())
	}
	if got := observed.Get("X-Amz-Object-Lock-Event-Hold"); got != "ON" {
		t.Errorf("event hold header = %q, want ON", got)
	}
	if got := observed.Get("X-Amz-Object-Lock-Event-Hold-Duration-Days"); got != "7" {
		t.Errorf("event hold duration header = %q, want 7", got)
	}
	if got := observed.Get("X-Amz-Object-Lock-Mode"); got != "GOVERNANCE" {
		t.Errorf("retention mode header = %q, want GOVERNANCE", got)
	}
	if observed.Get("X-Amz-Meta-X-Amz-Object-Lock-Event-Hold") != "" {
		t.Error("event hold header leaked into user metadata")
	}
	if observed.Get("Content-Md5") == "" && observed.Get("Content-MD5") == "" {
		t.Error("object lock PUT is missing Content-MD5")
	}
}

func TestS3CopySendsEventHoldHeaders(t *testing.T) {
	var requests atomic.Int32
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
		observed = r.Header.Clone()
		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprintf(w, `<CopyObjectResult><ETag>"etag"</ETag><LastModified>2026-10-08T00:00:00Z</LastModified></CopyObjectResult>`)
	}))
	defer server.Close()
	client := eventHoldTestClient(t, server.URL+"/bucket/dest")
	err := client.Copy(context.Background(), "store/bucket/source", CopyOptions{
		metadata: map[string]string{
			AmzObjectLockMode:                            "GOVERNANCE",
			"X-Amz-Object-Lock-Event-Hold":               "ON",
			"X-Amz-Object-Lock-Event-Hold-Duration-Days": "7",
		},
		size: 7,
	}, nil)
	if err != nil {
		t.Fatalf("Copy() error = %v", err)
	}
	if requests.Load() != 1 {
		t.Fatalf("requests = %d, want 1", requests.Load())
	}
	if got := observed.Get("X-Amz-Object-Lock-Event-Hold"); got != "ON" {
		t.Errorf("event hold header = %q, want ON", got)
	}
	if got := observed.Get("X-Amz-Object-Lock-Event-Hold-Duration-Days"); got != "7" {
		t.Errorf("event hold duration header = %q, want 7", got)
	}
	if got := observed.Get("X-Amz-Object-Lock-Mode"); got != "GOVERNANCE" {
		t.Errorf("retention mode header = %q, want GOVERNANCE", got)
	}
	if observed.Get("X-Amz-Meta-X-Amz-Object-Lock-Event-Hold") != "" {
		t.Error("event hold header leaked into user metadata")
	}
}

func TestS3PutAndCopyRejectInvalidEventHoldBeforeDispatch(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := eventHoldPutAndCopyClient(t, server.URL)
	now := time.Now().UTC().Add(time.Hour).Format(time.RFC3339)
	cases := []map[string]string{
		{"X-Amz-Object-Lock-Event-Hold": "ON", "X-Amz-Object-Lock-Event-Hold-Duration-Days": "7"},
		{"X-Amz-Object-Lock-Event-Hold": "ON", AmzObjectLockMode: "GOVERNANCE"},
		{"X-Amz-Object-Lock-Event-Hold-Duration-Days": "7", AmzObjectLockMode: "GOVERNANCE"},
		{"X-Amz-Object-Lock-Event-Hold": "OFF", "X-Amz-Object-Lock-Event-Hold-Duration-Days": "7", AmzObjectLockMode: "GOVERNANCE", AmzObjectLockRetainUntilDate: now},
		{"X-Amz-Object-Lock-Event-Hold": "MAYBE", AmzObjectLockMode: "GOVERNANCE", "X-Amz-Object-Lock-Event-Hold-Duration-Days": "7"},
		{AmzObjectLockMode: "GOVERNANCE", AmzObjectLockRetainUntilDate: time.Now().UTC().Add(24 * time.Hour).Format(time.RFC3339), "X-Amz-Object-Lock-Event-Hold": "ON", "X-Amz-Object-Lock-Event-Hold-Duration-Days": "7"},
		{AmzObjectLockMode: "GOVERNANCE", "X-Amz-Object-Lock-Event-Hold": "ON", "X-Amz-Object-Lock-Event-Hold-Duration-Days": "36501"},
	}
	for index, metadata := range cases {
		t.Run(fmt.Sprintf("put-%d", index), func(t *testing.T) {
			requests.Store(0)
			if _, err := client.Put(context.Background(), strings.NewReader("x"), 1, nil, PutOptions{metadata: metadata}); err == nil {
				t.Fatal("Put accepted invalid event hold metadata")
			}
			if requests.Load() != 0 {
				t.Fatalf("Put dispatched %d request(s) for invalid event hold metadata", requests.Load())
			}
		})
		t.Run(fmt.Sprintf("copy-%d", index), func(t *testing.T) {
			requests.Store(0)
			if err := client.Copy(context.Background(), "store/bucket/source", CopyOptions{metadata: metadata, size: 1}, nil); err == nil {
				t.Fatal("Copy accepted invalid event hold metadata")
			}
			if requests.Load() != 0 {
				t.Fatalf("Copy dispatched %d request(s) for invalid event hold metadata", requests.Load())
			}
		})
	}
}

func eventHoldPutAndCopyClient(t *testing.T, serverURL string) *S3Client {
	t.Helper()
	client := eventHoldTestClient(t, serverURL+"/bucket/object")
	return client
}

func TestS3StatIncludesEventHoldMetadataFromHead(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
			return
		}
		if r.Method != http.MethodHead || r.URL.Path != "/bucket/object" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("ETag", `"etag"`)
		w.Header().Set("Content-Length", "7")
		w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("X-Amz-Object-Lock-Mode", "GOVERNANCE")
		w.Header().Set("X-Amz-Object-Lock-Retain-Until-Date", "2026-12-31T00:00:00Z")
		w.Header().Set("X-Amz-Object-Lock-Event-Hold", "ON")
		w.Header().Set("X-Amz-Object-Lock-Event-Hold-Duration-Days", "7")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := eventHoldTestClient(t, server.URL+"/bucket/object")
	content, perr := client.Stat(context.Background(), StatOptions{})
	if perr != nil {
		t.Fatalf("Stat() error = %v", perr)
	}
	want := map[string]string{
		"X-Amz-Object-Lock-Event-Hold":               "ON",
		"X-Amz-Object-Lock-Event-Hold-Duration-Days": "7",
	}
	for key, value := range want {
		if content.Metadata[key] != value {
			t.Errorf("stat metadata[%q] = %q, want %q (metadata=%v)", key, content.Metadata[key], value, content.Metadata)
		}
	}
}

func TestCLIClientUploadLimitsAndChecksumModes(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = io.Copy(io.Discard, r.Body)
		w.Header().Set("ETag", `"etag"`)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := eventHoldTestClient(t, server.URL+"/bucket/object")
	limits := client.api.UploadLimits()
	if limits.MaxObjectSize != 50_000_000_000_000 {
		t.Errorf("MaxObjectSize = %d, want exact 50 TB", limits.MaxObjectSize)
	}
	if limits.MaxSinglePutObjectSize != 5*1024*1024*1024*1024 {
		t.Errorf("MaxSinglePutObjectSize = %d, want 5 TiB", limits.MaxSinglePutObjectSize)
	}
	if limits.MaxPartSize != 5*1024*1024*1024 || limits.MaxPartsCount != 10000 {
		t.Errorf("unexpected part limits: %+v", limits)
	}

	requests.Store(0)
	if _, err := client.Put(context.Background(), bytes.NewReader(nil), 50_000_000_000_001, nil, PutOptions{}); err == nil {
		t.Fatal("Put accepted an object above 50 TB")
	}
	if requests.Load() != 0 {
		t.Fatalf("Put dispatched %d request(s) above 50 TB", requests.Load())
	}
	requests.Store(0)
	if _, err := client.Put(context.Background(), bytes.NewReader(nil), 5*1024*1024*1024*1024+1, nil, PutOptions{disableMultipart: true}); err == nil {
		t.Fatal("single PUT accepted an object above 5 TiB")
	}
	if requests.Load() != 0 {
		t.Fatalf("single PUT dispatched %d request(s) above 5 TiB", requests.Load())
	}

	requests.Store(0)
	_, err := client.api.PutObject(context.Background(), "bucket", "object", bytes.NewReader([]byte("x")), 1,
		minio.PutObjectOptions{Checksum: minio.ChecksumCRC32C})
	if err == nil || !strings.Contains(err.Error(), "TrailingHeaders") {
		t.Fatalf("ordinary client checksum error = %v, want explicit TrailingHeaders requirement", err)
	}
	if requests.Load() != 0 {
		t.Fatalf("ordinary client dispatched %d checksum request(s)", requests.Load())
	}
}

func TestExplicitChecksumClientIsIndependentFromOrdinaryCLIClient(t *testing.T) {
	var observed atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method == http.MethodPut && r.URL.Path == "/bucket/object" &&
			(r.Header.Get("X-Amz-Trailer") != "" || strings.Contains(string(body), "x-amz-checksum-crc32c")) {
			observed.Store(true)
		}
		w.Header().Set("ETag", `"etag"`)
		w.Header().Set("X-Amz-Checksum-CRC32C", "AAAAAA==")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client, err := minio.New(strings.TrimPrefix(server.URL, "http://"), &minio.Options{
		Creds: credentials.NewStaticV4("access", "secret-key", ""), Secure: false, Region: "us-east-1",
		BucketLookup: minio.BucketLookupPath, TrailingHeaders: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.PutObject(context.Background(), "bucket", "object", bytes.NewReader([]byte("payload")), 7,
		minio.PutObjectOptions{Checksum: minio.ChecksumCRC32C}); err != nil {
		t.Fatal(err)
	}
	if !observed.Load() {
		t.Fatal("explicit checksum-enabled client did not send a trailing checksum request")
	}
}
