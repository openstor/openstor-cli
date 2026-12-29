package cmd

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/openstor/openstor-sdk/v8/pkg/admin"
)

func TestClientEnvironmentPrecedence(t *testing.T) {
	t.Setenv("OPENSTOR_CLI_REGION", "preferred")
	if clientEnv("OPENSTOR_CLI_REGION") != "preferred" {
		t.Fatal("canonical CLI value missing")
	}
	t.Setenv("OPENSTOR_CLI_REGION", "")
	if clientEnv("OPENSTOR_CLI_REGION") != "" {
		t.Fatal("explicit empty CLI value must win")
	}
}

func TestOCConfigDirectoryIndependentOfExecutable(t *testing.T) {
	want := ".openstor-cli"
	if runtime.GOOS == "windows" {
		want = "openstor-cli"
	}
	if got := defaultOpenStorCLIConfigDir(); got != want {
		t.Fatalf("directory %q, want %q", got, want)
	}
}

func TestClientErrorClassification(t *testing.T) {
	for _, tc := range []struct{ code, category string }{
		{"AccessDenied", "permission"}, {"SignatureDoesNotMatch", "authentication"},
		{"NotImplemented", "unsupported"}, {"NoSuchKey", "not_found"}, {"AdminRedirectDisabled", "endpoint"},
	} {
		code, category := classifyClientError(fmt.Errorf("wrapped: %w", admin.ErrorResponse{Code: tc.code, Message: "failure"}))
		if code != tc.code || category != tc.category {
			t.Fatalf("%s: %s %s", tc.code, code, category)
		}
	}
	_, category := classifyClientError(context.Canceled)
	if category != "canceled" {
		t.Fatal(category)
	}
}

func TestServiceCredentialValidation(t *testing.T) {
	for _, pair := range [][2]string{{"", ""}, {"service", "secret-key"}} {
		if err := validateServiceCredentials(pair[0], pair[1]); err != nil {
			t.Fatal(err)
		}
	}
	for _, pair := range [][2]string{{"", "secret-key"}, {"service", ""}, {"ab", "secret-key"}, {"service", "short"}, {"service", "12345678901234567890123456789012345678901"}} {
		if err := validateServiceCredentials(pair[0], pair[1]); err == nil {
			t.Fatal("invalid credentials accepted")
		}
	}
}

func TestConsoleLogTypes(t *testing.T) {
	for input, want := range map[string]string{"openstor": "openstor", "OpenStor": "openstor", "application": "application", "all": "all"} {
		got, err := normalizeConsoleLogType(input)
		if err != nil || got != want {
			t.Fatalf("%s: %s %v", input, got, err)
		}
	}
	for _, input := range []string{"minio", "unknown"} {
		if _, err := normalizeConsoleLogType(input); err == nil {
			t.Fatalf("invalid log type %q accepted", input)
		}
	}
}

func TestRestartRequiresNewInstances(t *testing.T) {
	before := admin.InfoMessage{Mode: "online", Servers: []admin.ServerProperties{{Endpoint: "one", Uptime: 20, State: "online"}, {Endpoint: "two", Uptime: 20, State: "online"}}}
	after := before
	after.Servers = append([]admin.ServerProperties(nil), before.Servers...)
	if restartedServers(before, after, time.Second) {
		t.Fatal("old ready instances accepted")
	}
	after.Servers[0].Uptime = 0
	if restartedServers(before, after, time.Second) {
		t.Fatal("partial restart accepted")
	}
	after.Servers[1].Uptime = 0
	if !restartedServers(before, after, time.Second) {
		t.Fatal("new instances rejected")
	}
	after.Servers[1].State = "offline"
	if restartedServers(before, after, time.Second) {
		t.Fatal("offline instance accepted")
	}
	after.Servers[1].State = "online"
	after.Servers[1].Endpoint = "unknown"
	if restartedServers(before, after, time.Second) {
		t.Fatal("changed membership accepted")
	}
}
