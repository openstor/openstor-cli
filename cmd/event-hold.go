package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/openstor/openstor-cli/pkg/probe"
	minio "github.com/openstor/openstor-sdk/v8"
)

const (
	eventHoldFlag         = "event-hold"
	eventHoldDurationFlag = "event-hold-duration"

	amzObjectLockEventHold              = "X-Amz-Object-Lock-Event-Hold"
	amzObjectLockEventHoldDurationDays  = "X-Amz-Object-Lock-Event-Hold-Duration-Days"
	amzObjectLockEventHoldDurationYears = "X-Amz-Object-Lock-Event-Hold-Duration-Years"
	maxEventHoldDays                    = uint64(36500)
	maxEventHoldYears                   = uint64(100)
)

func eventHoldInvalid(message string) *probe.Error {
	return probe.NewError(errors.New(message))
}

func parseEventHoldStatus(value string) (minio.EventHoldStatus, *probe.Error) {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "":
		return "", nil
	case "ON":
		return minio.EventHoldEnabled, nil
	case "OFF":
		return minio.EventHoldDisabled, nil
	default:
		return "", eventHoldInvalid(fmt.Sprintf("invalid event hold status %q: use on or off", value))
	}
}

func parseEventHoldDuration(value string) (*minio.EventHoldDuration, *probe.Error) {
	if value == "" {
		return nil, nil
	}
	validity, unit, err := parseRetentionValidity(value)
	if err != nil {
		return nil, eventHoldInvalid(fmt.Sprintf("invalid event hold duration %q: use Nd for days or Ny for years", value))
	}
	switch unit {
	case minio.Days:
		if validity > maxEventHoldDays {
			return nil, eventHoldInvalid("event hold duration must be between 1 and 36500 days")
		}
		v := uint(validity)
		return &minio.EventHoldDuration{Days: &v}, nil
	case minio.Years:
		if validity > maxEventHoldYears {
			return nil, eventHoldInvalid("event hold duration must be between 1 and 100 years")
		}
		v := uint(validity)
		return &minio.EventHoldDuration{Years: &v}, nil
	default:
		return nil, eventHoldInvalid(fmt.Sprintf("invalid event hold duration unit %q", unit))
	}
}

func validateEventHold(status minio.EventHoldStatus, duration *minio.EventHoldDuration) *probe.Error {
	if status == "" {
		if duration != nil {
			return eventHoldInvalid("event hold duration requires --event-hold on")
		}
		return nil
	}
	if !status.IsValid() {
		return eventHoldInvalid("invalid event hold status: use on or off")
	}
	switch status {
	case minio.EventHoldEnabled:
		if duration == nil {
			return eventHoldInvalid("event hold ON requires --event-hold-duration")
		}
		if err := validateEventHoldDurationValue(duration); err != nil {
			return err
		}
	case minio.EventHoldDisabled:
		if duration != nil {
			return eventHoldInvalid("event hold OFF cannot include --event-hold-duration")
		}
	}
	return nil
}

func validateEventHoldDurationValue(duration *minio.EventHoldDuration) *probe.Error {
	if duration == nil {
		return eventHoldInvalid("event hold duration is required")
	}
	if (duration.Days == nil) == (duration.Years == nil) {
		return eventHoldInvalid("event hold duration requires exactly one of days or years")
	}
	if duration.Days != nil && (uint64(*duration.Days) == 0 || uint64(*duration.Days) > maxEventHoldDays) {
		return eventHoldInvalid("event hold duration must be between 1 and 36500 days")
	}
	if duration.Years != nil && (uint64(*duration.Years) == 0 || uint64(*duration.Years) > maxEventHoldYears) {
		return eventHoldInvalid("event hold duration must be between 1 and 100 years")
	}
	return nil
}

func parseEventHoldOptions(statusValue, durationValue string) (minio.EventHoldStatus, *minio.EventHoldDuration, *probe.Error) {
	status, err := parseEventHoldStatus(statusValue)
	if err != nil {
		return "", nil, err
	}
	duration, err := parseEventHoldDuration(durationValue)
	if err != nil {
		return "", nil, err
	}
	if err := validateEventHold(status, duration); err != nil {
		return "", nil, err
	}
	return status, duration, nil
}

func eventHoldTotalDays(duration *minio.EventHoldDuration) (uint64, *probe.Error) {
	if err := validateEventHoldDurationValue(duration); err != nil {
		return 0, err
	}
	if duration.Days != nil {
		return uint64(*duration.Days), nil
	}
	return uint64(*duration.Years) * 365, nil
}

func validateEventHoldUpload(status minio.EventHoldStatus, duration *minio.EventHoldDuration, mode minio.RetentionMode, retainUntil, now time.Time) *probe.Error {
	if err := validateEventHold(status, duration); err != nil {
		return err
	}
	if status == "" {
		return nil
	}
	now = now.UTC().Truncate(time.Second)
	retainUntil = retainUntil.UTC().Truncate(time.Second)
	switch status {
	case minio.EventHoldEnabled:
		if !mode.IsValid() {
			return eventHoldInvalid("event hold ON requires a retention mode (governance or compliance)")
		}
		days, err := eventHoldTotalDays(duration)
		if err != nil {
			return err
		}
		if !retainUntil.IsZero() && retainUntil.Before(now.Add(time.Duration(days)*24*time.Hour)) {
			return eventHoldInvalid(fmt.Sprintf("event hold ON requires the retention date to be at least %d days in the future", days))
		}
	case minio.EventHoldDisabled:
		if !mode.IsValid() || retainUntil.IsZero() {
			return eventHoldInvalid("event hold OFF requires a retention mode and duration for a new object")
		}
		if !retainUntil.After(now) {
			return eventHoldInvalid("retention date must be in the future")
		}
	}
	return nil
}

func formatEventHoldDuration(duration *minio.EventHoldDuration) string {
	if duration == nil {
		return ""
	}
	if duration.Days != nil {
		return fmt.Sprintf("%dd", *duration.Days)
	}
	if duration.Years != nil {
		return fmt.Sprintf("%dy", *duration.Years)
	}
	return ""
}

func metadataValueFold(metadata map[string]string, key string) (string, bool) {
	for existing, value := range metadata {
		if strings.EqualFold(existing, key) {
			return value, true
		}
	}
	return "", false
}

func deleteEventHoldMetadata(metadata map[string]string) {
	for key := range metadata {
		switch strings.ToLower(key) {
		case strings.ToLower(amzObjectLockEventHold), strings.ToLower(amzObjectLockEventHoldDurationDays), strings.ToLower(amzObjectLockEventHoldDurationYears):
			delete(metadata, key)
		}
	}
}

func eventHoldMetadata(metadata map[string]string) (status minio.EventHoldStatus, duration *minio.EventHoldDuration, present bool, err *probe.Error) {
	statusValue, hasStatus := metadataValueFold(metadata, amzObjectLockEventHold)
	daysValue, hasDays := metadataValueFold(metadata, amzObjectLockEventHoldDurationDays)
	yearsValue, hasYears := metadataValueFold(metadata, amzObjectLockEventHoldDurationYears)
	present = hasStatus || hasDays || hasYears
	if !present {
		return "", nil, false, nil
	}
	if !hasStatus || strings.TrimSpace(statusValue) == "" {
		return "", nil, true, eventHoldInvalid("event hold duration requires an event hold status")
	}
	parsed, perr := parseEventHoldStatus(statusValue)
	if perr != nil {
		return "", nil, true, perr
	}
	if hasDays && hasYears {
		return "", nil, true, eventHoldInvalid("event hold duration requires exactly one of days or years")
	}
	if parsed == minio.EventHoldDisabled {
		if hasDays || hasYears {
			return "", nil, true, eventHoldInvalid("event hold OFF cannot include a duration")
		}
		return parsed, nil, true, nil
	}
	if !hasDays && !hasYears {
		return "", nil, true, eventHoldInvalid("event hold ON requires a duration")
	}
	var days, years *uint
	if hasDays {
		value, parseErr := strconv.ParseUint(strings.TrimSpace(daysValue), 10, 32)
		if parseErr != nil {
			return "", nil, true, eventHoldInvalid("event hold duration days must be a positive integer")
		}
		v := uint(value)
		days = &v
	}
	if hasYears {
		value, parseErr := strconv.ParseUint(strings.TrimSpace(yearsValue), 10, 32)
		if parseErr != nil {
			return "", nil, true, eventHoldInvalid("event hold duration years must be a positive integer")
		}
		v := uint(value)
		years = &v
	}
	duration = &minio.EventHoldDuration{Days: days, Years: years}
	if perr := validateEventHoldDurationValue(duration); perr != nil {
		return "", nil, true, perr
	}
	return parsed, duration, true, nil
}

func setEventHoldMetadataHeaders(metadata map[string]string, status minio.EventHoldStatus, duration *minio.EventHoldDuration) {
	deleteEventHoldMetadata(metadata)
	if status == "" {
		return
	}
	metadata[amzObjectLockEventHold] = string(status)
	if duration == nil {
		return
	}
	if duration.Days != nil {
		metadata[amzObjectLockEventHoldDurationDays] = strconv.FormatUint(uint64(*duration.Days), 10)
	}
	if duration.Years != nil {
		metadata[amzObjectLockEventHoldDurationYears] = strconv.FormatUint(uint64(*duration.Years), 10)
	}
}

func copyEventHoldMetadataFromHeader(metadata map[string]string, headers http.Header) {
	if headers == nil {
		return
	}
	status := strings.ToUpper(strings.TrimSpace(headers.Get(amzObjectLockEventHold)))
	if status == "" {
		return
	}
	metadata[amzObjectLockEventHold] = status
	if status == string(minio.EventHoldDisabled) {
		return
	}
	if days := strings.TrimSpace(headers.Get(amzObjectLockEventHoldDurationDays)); days != "" {
		metadata[amzObjectLockEventHoldDurationDays] = days
	}
	if years := strings.TrimSpace(headers.Get(amzObjectLockEventHoldDurationYears)); years != "" {
		metadata[amzObjectLockEventHoldDurationYears] = years
	}
}

type uploadLockOptions struct {
	mode              minio.RetentionMode
	retainUntil       time.Time
	eventHold         minio.EventHoldStatus
	eventHoldDuration *minio.EventHoldDuration
	hasEventHold      bool
}

func parseUploadLockOptions(modeValue, durationValue, eventHoldValue, eventHoldDurationValue string, now time.Time) (uploadLockOptions, *probe.Error) {
	var opts uploadLockOptions
	status, duration, err := parseEventHoldOptions(eventHoldValue, eventHoldDurationValue)
	if err != nil {
		return opts, err
	}
	modeValue = strings.TrimSpace(modeValue)
	durationValue = strings.TrimSpace(durationValue)
	if modeValue == "" && durationValue != "" {
		return opts, eventHoldInvalid("both --retention-mode and --retention-duration are required")
	}
	if modeValue != "" {
		opts.mode = minio.RetentionMode(strings.ToUpper(modeValue))
		if !opts.mode.IsValid() {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid retention mode %q: use governance or compliance", modeValue))
		}
	}
	if durationValue != "" {
		validity, unit, parseErr := parseRetentionValidity(durationValue)
		if parseErr != nil {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid retention duration %q: use Nd for days or Ny for years", durationValue))
		}
		date, dateErr := getRetainUntilDateFrom(now, validity, unit)
		if dateErr != nil {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid retention duration %q", durationValue))
		}
		parsed, timeErr := time.Parse(time.RFC3339, date)
		if timeErr != nil {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid retention duration %q", durationValue))
		}
		opts.retainUntil = parsed
	}
	if opts.mode != "" && opts.retainUntil.IsZero() && status != minio.EventHoldEnabled {
		return opts, eventHoldInvalid("both --retention-mode and --retention-duration are required")
	}
	if status != "" {
		if err := validateEventHoldUpload(status, duration, opts.mode, opts.retainUntil, now); err != nil {
			return opts, err
		}
		opts.eventHold = status
		opts.eventHoldDuration = duration
		opts.hasEventHold = true
	}
	return opts, nil
}
