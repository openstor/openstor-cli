package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/openstor/openstor-cli/pkg/probe"
)

func runPreserveMetadataVersionTest(t *testing.T, versionID string) {
	t.Helper()
	previousLoader := loadOpenStorCLIConfig
	loadOpenStorCLIConfig = func() (*configV10, *probe.Error) { return newConfigV10(), nil }
	t.Cleanup(func() { loadOpenStorCLIConfig = previousLoader })

	var mu sync.Mutex
	var observedVersionQuery string
	var currentRequested bool
	var copyHeaders http.Header
	var copySource string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
			return
		}
		switch {
		case r.Method == http.MethodHead && r.URL.Path == "/bucket/source":
			selected := r.URL.Query().Get("versionId")
			mu.Lock()
			if selected == versionID {
				observedVersionQuery = selected
			} else {
				currentRequested = true
			}
			mu.Unlock()
			w.Header().Set("ETag", `"source-etag"`)
			w.Header().Set("Content-Length", "4")
			w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
			w.Header().Set("Content-Type", "text/plain")
			if selected == versionID {
				w.Header().Set("X-Amz-Object-Lock-Mode", "GOVERNANCE")
				w.Header().Set("X-Amz-Object-Lock-Retain-Until-Date", "2099-01-01T00:00:00Z")
				w.Header().Set("X-Amz-Object-Lock-Event-Hold", "ON")
				w.Header().Set("X-Amz-Object-Lock-Event-Hold-Duration-Days", "7")
			} else {
				w.Header().Set("X-Amz-Object-Lock-Mode", "COMPLIANCE")
				w.Header().Set("X-Amz-Object-Lock-Retain-Until-Date", "2098-01-01T00:00:00Z")
				w.Header().Set("X-Amz-Object-Lock-Event-Hold", "ON")
				w.Header().Set("X-Amz-Object-Lock-Event-Hold-Duration-Days", "9")
			}
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut && r.URL.Path == "/bucket/target":
			_, _ = io.Copy(io.Discard, r.Body)
			mu.Lock()
			copyHeaders = r.Header.Clone()
			copySource = r.Header.Get("X-Amz-Copy-Source")
			mu.Unlock()
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<CopyObjectResult><ETag>"copy-etag"</ETag><LastModified>2026-10-08T00:00:00Z</LastModified></CopyObjectResult>`)
		default:
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	host := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("OPENSTOR_CLI_HOST_store", "http://access:secret@"+host)

	urls := URLs{
		SourceAlias: "store",
		SourceContent: &ClientContent{
			URL:       *newClientURL(server.URL + "/bucket/source"),
			Size:      4,
			VersionID: versionID,
		},
		TargetAlias:   "store",
		TargetContent: &ClientContent{URL: *newClientURL(server.URL + "/bucket/target")},
	}
	result := uploadSourceToTargetURL(context.Background(), urls, nil, nil, true)
	if result.Error != nil {
		t.Fatalf("uploadSourceToTargetURL error = %v", result.Error)
	}
	mu.Lock()
	defer mu.Unlock()
	if currentRequested {
		t.Error("preserve metadata HEAD requested the current source version instead of the selected version")
	}
	if observedVersionQuery != versionID {
		t.Fatalf("source HEAD versionId = %q, want %q", observedVersionQuery, versionID)
	}
	if !strings.Contains(copySource, "versionId="+versionID) {
		t.Fatalf("copy source = %q, want versionId=%s", copySource, versionID)
	}
	if got := copyHeaders.Get("X-Amz-Object-Lock-Mode"); got != "GOVERNANCE" {
		t.Errorf("preserved mode = %q, want historical GOVERNANCE", got)
	}
	if got := copyHeaders.Get("X-Amz-Object-Lock-Event-Hold"); got != "ON" {
		t.Errorf("preserved event hold = %q, want ON", got)
	}
	if got := copyHeaders.Get("X-Amz-Object-Lock-Event-Hold-Duration-Days"); got != "7" {
		t.Errorf("preserved event hold duration = %q, want historical 7", got)
	}
	if got := copyHeaders.Get("X-Amz-Object-Lock-Retain-Until-Date"); got != "2099-01-01T00:00:00Z" {
		t.Errorf("preserved retain-until = %q, want historical date", got)
	}
}

func TestPreserveCopyUsesHistoricalSourceVersionMetadata(t *testing.T) {
	runPreserveMetadataVersionTest(t, "hist-version")
}

func TestPreserveCopyUsesNullSourceVersionMetadata(t *testing.T) {
	runPreserveMetadataVersionTest(t, "null")
}
