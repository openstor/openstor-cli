// Copyright 2026 soulteary. Licensed under the Apache License, Version 2.0.

package storageclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/openstor/openstor-cli/internal/consoleapi"
)

func TestConsoleTypedErrorsForEventHoldChecksumAndConditionalDelete(t *testing.T) {
	for _, test := range []struct {
		name       string
		operation  string
		status     int
		code       string
		message    string
		wantStatus int
		wantCode   string
		wantText   string
	}{
		{
			name: "event-hold-worm-delete", operation: "delete", status: http.StatusBadRequest,
			code: "InvalidRequest", message: "Object is WORM protected and cannot be overwritten",
			wantStatus: http.StatusConflict, wantCode: "object_locked", wantText: "Object Lock",
		},
		{
			name: "malformed-object-lock-event-hold-config", operation: "delete", status: http.StatusBadRequest,
			code: "InvalidRequest", message: "secret-marker invalid object lock event hold configuration",
			wantStatus: http.StatusBadRequest, wantCode: "InvalidRequest", wantText: "invalid",
		},
		{
			name: "malformed-object-lock-event-hold-headers", operation: "delete", status: http.StatusBadRequest,
			code: "InvalidRequest", message: "secret-marker invalid object lock event hold headers",
			wantStatus: http.StatusBadRequest, wantCode: "InvalidRequest", wantText: "invalid",
		},
		{
			name: "malformed-object-lock-legal-hold-config", operation: "delete", status: http.StatusBadRequest,
			code: "InvalidRequest", message: "secret-marker invalid object lock legal hold configuration",
			wantStatus: http.StatusBadRequest, wantCode: "InvalidRequest", wantText: "invalid",
		},
		{
			name: "malformed-object-lock-headers", operation: "delete", status: http.StatusBadRequest,
			code: "InvalidRequest", message: "secret-marker x-amz-object-lock-retain-until-date and x-amz-object-lock-mode must both be supplied",
			wantStatus: http.StatusBadRequest, wantCode: "InvalidRequest", wantText: "invalid",
		},
		{
			name: "conditional-delete-precondition", operation: "delete", status: http.StatusPreconditionFailed,
			code: "PreconditionFailed", message: "secret-marker delete condition",
			wantStatus: http.StatusPreconditionFailed, wantCode: "precondition_failed", wantText: "condition",
		},
		{
			name: "bad-digest", operation: "upload", status: http.StatusBadRequest,
			code: "BadDigest", message: "secret-marker digest",
			wantStatus: http.StatusBadRequest, wantCode: "checksum_mismatch", wantText: "checksum",
		},
		{
			name: "sha256-mismatch", operation: "upload", status: http.StatusBadRequest,
			code: "XAmzContentSHA256Mismatch", message: "secret-marker sha256",
			wantStatus: http.StatusBadRequest, wantCode: "checksum_mismatch", wantText: "checksum",
		},
		{
			name: "invalid-digest", operation: "upload", status: http.StatusBadRequest,
			code: "InvalidDigest", message: "secret-marker invalid digest",
			wantStatus: http.StatusBadRequest, wantCode: "checksum_invalid", wantText: "checksum",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if locationResponse(w, r) {
					return
				}
				if test.operation == "upload" && r.Method == http.MethodHead {
					w.Header().Set("X-OpenStor-Conditional-Writes", "v1")
					w.WriteHeader(http.StatusNotFound)
					return
				}
				_, _ = io.Copy(io.Discard, r.Body)
				w.WriteHeader(test.status)
				fmt.Fprintf(w, `<Error><Code>%s</Code><Message>%s</Message></Error>`, test.code, test.message)
			}))
			defer server.Close()
			client := testClient(t, Config{S3URL: server.URL})
			var err error
			if test.operation == "delete" {
				err = client.DeleteObject(context.Background(), "bucket", "object")
			} else {
				_, err = client.Upload(context.Background(), "bucket", "object", strings.NewReader("payload"), 7, consoleapi.UploadOptions{Overwrite: true}, nil)
			}
			var apiErr *consoleapi.Error
			if !errors.As(err, &apiErr) || apiErr == nil {
				t.Fatalf("error = %T %v, want *consoleapi.Error", err, err)
			}
			if apiErr.Status != test.wantStatus || apiErr.Code != test.wantCode {
				t.Fatalf("error = %d/%s (%q), want %d/%s", apiErr.Status, apiErr.Code, apiErr.Message, test.wantStatus, test.wantCode)
			}
			if strings.Contains(apiErr.Message, "secret-marker") {
				t.Fatalf("error message exposed upstream details: %q", apiErr.Message)
			}
			if !strings.Contains(apiErr.Message, test.wantText) {
				t.Fatalf("error message %q does not explain %q", apiErr.Message, test.wantText)
			}
		})
	}
}

func TestConsoleMultipartPartChecksumErrorIsTypedAndAborts(t *testing.T) {
	var aborts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if locationResponse(w, r) {
			return
		}
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodPost && q.Has("uploads"):
			fmt.Fprint(w, `<InitiateMultipartUploadResult><UploadId>owned</UploadId></InitiateMultipartUploadResult>`)
		case r.Method == http.MethodPut && q.Has("partNumber"):
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `<Error><Code>XAmzContentSHA256Mismatch</Code><Message>secret-marker part sha</Message></Error>`)
		case r.Method == http.MethodDelete && q.Get("uploadId") == "owned":
			aborts.Add(1)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	client := testClient(t, Config{S3URL: server.URL})
	_, err := client.Upload(context.Background(), "bucket", "object", &generatedUploadReader{remaining: uploadPartSize + 1}, uploadPartSize+1, consoleapi.UploadOptions{Overwrite: true}, nil)
	var apiErr *consoleapi.Error
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadRequest || apiErr.Code != "checksum_mismatch" || strings.Contains(apiErr.Message, "secret-marker") {
		t.Fatalf("multipart checksum error = %v", err)
	}
	if aborts.Load() != 1 {
		t.Fatal("multipart checksum failure did not abort its owned upload")
	}
}
