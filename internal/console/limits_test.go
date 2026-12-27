// Copyright 2026 soulteary. Licensed under the Apache License, Version 2.0.

package console

import (
	"net/http"
	"strconv"
	"testing"
)

func TestUploadLimitDefaultAndConfiguredCeilingStayIndependentOfServerObjectLimit(t *testing.T) {
	backend := &fakeMutationBackend{fakeBackend: &fakeBackend{}}
	defaultServer, err := New(Config{Backend: backend, Alias: "local", BaseURL: testOrigin, LoginCode: "test-login-code", AllowWrites: true})
	if err != nil {
		t.Fatal(err)
	}
	defer defaultServer.Close()
	cookie, reply := signIn(t, defaultServer)
	if reply.MaxUploadSize != 1<<30 {
		t.Fatalf("default max upload size = %d, want 1 GiB", reply.MaxUploadSize)
	}
	limits := []struct {
		size int64
		code int
	}{{1 << 30, http.StatusCreated}, {1<<30 + 1, http.StatusBadRequest}}
	for _, limit := range limits {
		body := `{"bucket":"bucket","key":"key","size":` + strconv.FormatInt(limit.size, 10) + `}`
		if w := jobRequest(defaultServer, http.MethodPost, "/api/uploads", body, cookie, reply.CSRFToken); w.Code != limit.code {
			t.Errorf("default size %d status = %d, want %d", limit.size, w.Code, limit.code)
		}
	}

	configured, err := New(Config{Backend: backend, Alias: "local", BaseURL: testOrigin, LoginCode: "test-login-code", AllowWrites: true, MaxUploadSize: 5 << 30})
	if err != nil {
		t.Fatal(err)
	}
	defer configured.Close()
	cookie, reply = signIn(t, configured)
	if reply.MaxUploadSize != 5<<30 {
		t.Fatalf("configured max upload size = %d, want 5 GiB", reply.MaxUploadSize)
	}
	for _, limit := range []struct {
		size int64
		code int
	}{{1<<30 + 1, http.StatusCreated}, {5 << 30, http.StatusCreated}, {5<<30 + 1, http.StatusBadRequest}} {
		body := `{"bucket":"bucket","key":"key","size":` + strconv.FormatInt(limit.size, 10) + `}`
		if w := jobRequest(configured, http.MethodPost, "/api/uploads", body, cookie, reply.CSRFToken); w.Code != limit.code {
			t.Errorf("configured size %d status = %d, want %d", limit.size, w.Code, limit.code)
		}
	}

}
