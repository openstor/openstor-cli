package cmd

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/openstor/openstor-cli/pkg/probe"
	minio "github.com/openstor/openstor-sdk/v8"
)

func TestParseEventHoldOptionsValidation(t *testing.T) {
	valid := []struct {
		status, duration string
		wantStatus       minio.EventHoldStatus
		wantDays         uint
		wantYears        uint
	}{
		{"", "", "", 0, 0},
		{"on", "7d", minio.EventHoldEnabled, 7, 0},
		{"ON", "2Y", minio.EventHoldEnabled, 0, 2},
		{"off", "", minio.EventHoldDisabled, 0, 0},
	}
	for _, test := range valid {
		status, duration, err := parseEventHoldOptions(test.status, test.duration)
		if err != nil || status != test.wantStatus {
			t.Fatalf("parseEventHoldOptions(%q,%q) = %q, %+v, %v", test.status, test.duration, status, duration, err)
		}
		if test.wantDays > 0 && (duration == nil || duration.Days == nil || *duration.Days != test.wantDays) {
			t.Fatalf("days = %+v, want %d", duration, test.wantDays)
		}
		if test.wantYears > 0 && (duration == nil || duration.Years == nil || *duration.Years != test.wantYears) {
			t.Fatalf("years = %+v, want %d", duration, test.wantYears)
		}
	}
	invalid := [][2]string{
		{"on", ""}, {"on", "0d"}, {"on", "36501d"}, {"on", "101y"}, {"on", "7m"},
		{"off", "7d"}, {"", "7d"}, {"maybe", "7d"}, {"on", "-1d"}, {"on", " 7d"},
	}
	for _, test := range invalid {
		if status, duration, err := parseEventHoldOptions(test[0], test[1]); err == nil {
			t.Fatalf("parseEventHoldOptions(%q,%q) accepted %q %+v", test[0], test[1], status, duration)
		}
	}
}

func TestParseUploadLockOptionsInheritanceAndValidation(t *testing.T) {
	now := time.Date(2026, time.December, 27, 0, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name                             string
		mode, duration, status, eventDur string
		wantErr                          bool
	}{
		{"ordinary", "", "", "", "", false},
		{"fixed", "governance", "30d", "", "", false},
		{"event-only-on", "governance", "", "on", "7d", false},
		{"fixed-and-event-on", "compliance", "30d", "on", "7d", false},
		{"event-on-shorter-fixed", "governance", "1d", "on", "7d", true},
		{"event-on-equal-fixed-years", "governance", "1y", "on", "365d", false},
		{"event-on-without-mode", "", "", "on", "7d", true},
		{"event-on-without-duration", "governance", "", "on", "", true},
		{"event-off-missing-duration", "governance", "", "off", "", true},
		{"event-off-fixed", "governance", "30d", "off", "", false},
		{"event-off-duration", "governance", "30d", "off", "7d", true},
		{"duration-without-mode", "", "30d", "", "", true},
		{"mode-without-duration", "governance", "", "", "", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			opts, err := parseUploadLockOptions(test.mode, test.duration, test.status, test.eventDur, now)
			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %v (opts=%+v)", err, test.wantErr, opts)
			}
		})
	}
}

func TestParseRetentionSetFlagsEventHold(t *testing.T) {
	now := time.Now().UTC()
	for _, test := range []struct {
		name     string
		args     []string
		flags    retentionSetFlagValues
		wantErr  bool
		wantMode minio.RetentionMode
		wantEH   minio.EventHoldStatus
		bucket   bool
	}{
		{name: "legacy-object", args: []string{"governance", "30d", "store/bucket/object"}, wantMode: minio.Governance},
		{name: "event-only-on", args: []string{"compliance", "store/bucket/object"}, flags: retentionSetFlagValues{eventHold: "on", eventHoldDuration: "7d"}, wantMode: minio.Compliance, wantEH: minio.EventHoldEnabled},
		{name: "fixed-and-event-on", args: []string{"governance", "30d", "store/bucket/object"}, flags: retentionSetFlagValues{eventHold: "on", eventHoldDuration: "7d"}, wantMode: minio.Governance, wantEH: minio.EventHoldEnabled},
		{name: "off-release", args: []string{"store/bucket/object"}, flags: retentionSetFlagValues{eventHold: "off"}, wantEH: minio.EventHoldDisabled},
		{name: "off-fixed", args: []string{"governance", "30d", "store/bucket/object"}, flags: retentionSetFlagValues{eventHold: "off"}, wantMode: minio.Governance, wantEH: minio.EventHoldDisabled},
		{name: "on-without-duration", args: []string{"governance", "store/bucket/object"}, flags: retentionSetFlagValues{eventHold: "on"}, wantErr: true},
		{name: "on-date-before-event-floor", args: []string{"governance", "1d", "store/bucket/object"}, flags: retentionSetFlagValues{eventHold: "on", eventHoldDuration: "7d"}, wantErr: true},
		{name: "bucket-event-only", args: []string{"governance", "store/bucket"}, flags: retentionSetFlagValues{defaultMode: true, eventHoldDuration: "7d"}, wantMode: minio.Governance, bucket: true},
		{name: "bucket-combined", args: []string{"governance", "30d", "store/bucket"}, flags: retentionSetFlagValues{defaultMode: true, eventHoldDuration: "7d"}, wantMode: minio.Governance, bucket: true},
		{name: "bucket-off-rejected", args: []string{"governance", "30d", "store/bucket"}, flags: retentionSetFlagValues{defaultMode: true, eventHold: "off"}, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			opts, err := parseRetentionSetFlags(test.args, test.flags)
			if (err != nil) != test.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if opts.mode != test.wantMode || opts.eventHold != test.wantEH || opts.bucketMode != test.bucket {
				t.Fatalf("opts = %+v", opts)
			}
			if test.flags.eventHoldDuration != "" && opts.eventHoldDuration == nil {
				t.Fatal("event hold duration was not parsed")
			}
			if !now.IsZero() && opts.timeRef.After(time.Now().Add(time.Minute)) {
				t.Fatal("unexpected rewind time")
			}
		})
	}
}

func TestRetentionEventHoldXMLRoundTripAndDisplay(t *testing.T) {
	var putBody []byte
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
			return
		}
		requests.Add(1)
		switch {
		case r.Method == http.MethodPut && r.URL.Query().Has("retention") && r.URL.Path == "/bucket/object":
			putBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Query().Has("retention") && r.URL.Path == "/bucket/object":
			fmt.Fprint(w, `<Retention><Mode>GOVERNANCE</Mode><EventHold>ON</EventHold><EventHoldDuration><Days>7</Days></EventHoldDuration></Retention>`)
		case r.Method == http.MethodPut && r.URL.Query().Has("object-lock") && r.URL.Path == "/bucket/":
			putBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Query().Has("object-lock") && r.URL.Path == "/bucket/":
			fmt.Fprint(w, `<ObjectLockConfiguration><ObjectLockEnabled>Enabled</ObjectLockEnabled><Rule><DefaultRetention><Mode>GOVERNANCE</Mode><DefaultEventHold><Days>7</Days></DefaultEventHold></DefaultRetention></Rule></ObjectLockConfiguration>`)
		default:
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	client := eventHoldTestClient(t, server.URL+"/bucket/object")
	invalidHold := minio.EventHoldEnabled
	if err := client.PutObjectRetentionWithEventHold(context.Background(), "", "", time.Time{}, &invalidHold, nil, false); err == nil {
		t.Fatal("expected rejection before sending")
	}
	if requests.Load() != 0 {
		t.Fatal("invalid empty hold request reached server")
	}
	status := minio.EventHoldEnabled
	days := uint(7)
	if err := client.PutObjectRetentionWithEventHold(context.Background(), "version-1", minio.Governance, time.Time{}, &status, &minio.EventHoldDuration{Days: &days}, false); err != nil {
		t.Fatal(err)
	}
	body := string(putBody)
	if !strings.Contains(body, "<EventHold>ON</EventHold>") || !strings.Contains(body, "<EventHoldDuration><Days>7</Days></EventHoldDuration>") || !strings.Contains(body, "<Mode>GOVERNANCE</Mode>") {
		t.Fatalf("retention XML = %s", body)
	}
	mode, until, gotStatus, gotDuration, err := client.GetObjectRetentionWithEventHold(context.Background(), "version-1")
	if err != nil || mode != minio.Governance || !until.IsZero() || gotStatus != minio.EventHoldEnabled || gotDuration == nil || gotDuration.Days == nil || *gotDuration.Days != 7 {
		t.Fatalf("GetObjectRetentionWithEventHold = %s %v %s %+v %v", mode, until, gotStatus, gotDuration, err)
	}

	if err := client.SetObjectLockConfigWithEventHold(context.Background(), minio.Governance, 0, "", &minio.EventHoldDuration{Days: &days}); err != nil {
		t.Fatal(err)
	}
	body = string(putBody)
	if !strings.Contains(body, "<DefaultEventHold><Days>7</Days></DefaultEventHold>") || strings.Contains(body, "<Days>7</Days></DefaultRetention>") {
		t.Fatalf("bucket lock XML = %s", body)
	}
	_, gotMode, gotValidity, gotUnit, gotEventHold, lockErr := client.GetObjectLockConfigWithEventHold(context.Background())
	if lockErr != nil || gotMode != minio.Governance || gotValidity != 0 || gotUnit != "" || gotEventHold == nil || gotEventHold.Days == nil || *gotEventHold.Days != 7 {
		t.Fatalf("GetObjectLockConfigWithEventHold = %s %d %q %+v %v", gotMode, gotValidity, gotUnit, gotEventHold, lockErr)
	}

	record := retentionInfoMessageRecord{Mode: minio.Governance, EventHold: "ON", EventHoldDuration: "7d", URLPath: "store/bucket/object"}
	text := record.String()
	if !strings.Contains(text, "EventHold") || !strings.Contains(text, "ON") || !strings.Contains(text, "7d") {
		t.Fatalf("retention display = %q", text)
	}
	bucket := retentionBucketMessage{Mode: minio.Governance, EventHoldDuration: "7d", Status: "success"}
	if !strings.Contains(bucket.String(), "event hold for 7d") || strings.Contains(bucket.String(), "0DAYS") {
		t.Fatalf("bucket retention display = %q", bucket.String())
	}
	message := retentionCmdMessage{Op: lockOpSet, Mode: minio.Governance, EventHold: "ON", EventHoldDuration: "7d", URLPath: "store/bucket/object"}
	if !strings.Contains(message.String(), "event-hold=ON") {
		t.Fatalf("retention set display = %q", message.String())
	}
}

func TestEventHoldMetadataNormalization(t *testing.T) {
	metadata := map[string]string{
		amzObjectLockEventHold:             "OFF",
		amzObjectLockEventHoldDurationDays: "7",
		AmzObjectLockMode:                  "GOVERNANCE",
		AmzObjectLockRetainUntilDate:       "2030-12-31T00:00:00Z",
	}
	if _, _, _, err := eventHoldMetadata(metadata); err == nil {
		t.Fatal("event hold metadata accepted OFF with a duration")
	}
	content := &ClientContent{Metadata: map[string]string{}}
	copyEventHoldMetadataFromHeader(content.Metadata, http.Header{
		"X-Amz-Object-Lock-Event-Hold":               {"OFF"},
		"X-Amz-Object-Lock-Event-Hold-Duration-Days": {"7"},
	})
	if content.Metadata[amzObjectLockEventHold] != "OFF" {
		t.Fatal("OFF status not copied")
	}
	if _, ok := content.Metadata[amzObjectLockEventHoldDurationDays]; ok {
		t.Fatal("OFF released duration was preserved and would be rejected by the server")
	}
}

func TestS3CopyComposeSendsEventHoldOnInitiation(t *testing.T) {
	var initiation http.Header
	var uploadID = "upload-event-hold"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
			return
		}
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodHead && r.URL.Path == "/bucket/source":
			w.Header().Set("ETag", `"source-etag"`)
			w.Header().Set("Content-Length", strconv.FormatInt(65<<20, 10))
			w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
			w.Header().Set("Content-Type", "application/octet-stream")
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && q.Has("uploads"):
			initiation = r.Header.Clone()
			fmt.Fprintf(w, `<InitiateMultipartUploadResult><Bucket>bucket</Bucket><Key>dest</Key><UploadId>%s</UploadId></InitiateMultipartUploadResult>`, uploadID)
		case r.Method == http.MethodPut && q.Get("uploadId") == uploadID:
			fmt.Fprint(w, `<CopyObjectPartResult><ETag>"part-etag"</ETag><LastModified>2026-10-08T00:00:00Z</LastModified></CopyObjectPartResult>`)
		case r.Method == http.MethodPost && q.Get("uploadId") == uploadID:
			io.Copy(io.Discard, r.Body)
			fmt.Fprint(w, `<CompleteMultipartUploadResult><Bucket>bucket</Bucket><Key>dest</Key><ETag>"complete-etag-1"</ETag></CompleteMultipartUploadResult>`)
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	client := eventHoldTestClient(t, server.URL+"/bucket/dest")
	err := client.Copy(context.Background(), "store/bucket/source", CopyOptions{
		metadata: map[string]string{
			AmzObjectLockMode:                            "GOVERNANCE",
			"X-Amz-Object-Lock-Event-Hold":               "ON",
			"X-Amz-Object-Lock-Event-Hold-Duration-Days": "7",
		},
		size: 65 << 20,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if initiation.Get("X-Amz-Object-Lock-Event-Hold") != "ON" || initiation.Get("X-Amz-Object-Lock-Event-Hold-Duration-Days") != "7" || initiation.Get("X-Amz-Object-Lock-Mode") != "GOVERNANCE" {
		t.Fatalf("multipart copy initiation headers = %v", initiation)
	}
}

func TestUploadSourceToTargetURLEventHoldOverrideAndPreserve(t *testing.T) {
	previousLoader := loadOpenStorCLIConfig
	loadOpenStorCLIConfig = func() (*configV10, *probe.Error) { return newConfigV10(), nil }
	t.Cleanup(func() { loadOpenStorCLIConfig = previousLoader })

	var putHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Query().Has("location"):
			w.Header().Set("Content-Type", "application/xml")
			fmt.Fprint(w, `<LocationConstraint>us-east-1</LocationConstraint>`)
		case r.Method == http.MethodHead && r.URL.Path == "/source/source":
			w.Header().Set("ETag", `"source-etag"`)
			w.Header().Set("Content-Length", "4")
			w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
			w.Header().Set("Content-Type", "text/plain")
			w.Header().Set("X-Amz-Object-Lock-Mode", "GOVERNANCE")
			w.Header().Set("X-Amz-Object-Lock-Retain-Until-Date", "2030-12-31T00:00:00Z")
			w.Header().Set("X-Amz-Object-Lock-Event-Hold", "ON")
			w.Header().Set("X-Amz-Object-Lock-Event-Hold-Duration-Days", "7")
		case r.Method == http.MethodGet && r.URL.Path == "/source/source":
			w.Header().Set("Content-Length", "4")
			w.Header().Set("Last-Modified", "Thu, 08 Oct 2026 00:00:00 GMT")
			w.Header().Set("ETag", `"source-etag"`)
			fmt.Fprint(w, "data")
		case r.Method == http.MethodPut && r.URL.Path == "/target/object":
			_, _ = io.Copy(io.Discard, r.Body)
			putHeaders = r.Header.Clone()
			w.Header().Set("ETag", `"put-etag"`)
		default:
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	host := strings.TrimPrefix(server.URL, "http://")
	t.Setenv("OPENSTOR_CLI_HOST_sourcealias", "http://access:secret@"+host)
	t.Setenv("OPENSTOR_CLI_HOST_targetalias", "http://access:secret@"+host)

	call := func(urls URLs) {
		t.Helper()
		result := uploadSourceToTargetURL(context.Background(), urls, nil, nil, false)
		if result.Error != nil {
			t.Fatalf("uploadSourceToTargetURL error = %v", result.Error)
		}
	}

	sourceContent := &ClientContent{
		URL:  *newClientURL(server.URL + "/source/source"),
		Size: 4,
	}
	targetOverride := URLs{
		SourceAlias:   "sourcealias",
		SourceContent: sourceContent,
		TargetAlias:   "targetalias",
		TargetContent: &ClientContent{
			URL:               *newClientURL(server.URL + "/target/object"),
			RetentionEnabled:  true,
			RetentionMode:     "governance",
			RetentionDuration: "30d",
			EventHoldEnabled:  true,
			EventHold:         "on",
			EventHoldDuration: "7d",
		},
	}
	call(targetOverride)
	if putHeaders.Get("X-Amz-Object-Lock-Event-Hold") != "ON" || putHeaders.Get("X-Amz-Object-Lock-Event-Hold-Duration-Days") != "7" ||
		putHeaders.Get("X-Amz-Object-Lock-Mode") != "GOVERNANCE" || putHeaders.Get("X-Amz-Object-Lock-Retain-Until-Date") == "" {
		t.Fatalf("override PUT headers = %v", putHeaders)
	}

	putHeaders = nil
	preserve := URLs{
		SourceAlias:   "sourcealias",
		SourceContent: sourceContent,
		TargetAlias:   "targetalias",
		TargetContent: &ClientContent{URL: *newClientURL(server.URL + "/target/object")},
	}
	call(preserve)
	if putHeaders.Get("X-Amz-Object-Lock-Event-Hold") != "ON" || putHeaders.Get("X-Amz-Object-Lock-Event-Hold-Duration-Days") != "7" ||
		putHeaders.Get("X-Amz-Object-Lock-Mode") != "GOVERNANCE" || putHeaders.Get("X-Amz-Object-Lock-Retain-Until-Date") != "2030-12-31T00:00:00Z" {
		t.Fatalf("preserved PUT headers = %v", putHeaders)
	}
}
