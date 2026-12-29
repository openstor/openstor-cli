/*
 * MinIO Client (C) 2019-2020 MinIO, Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/openstor/openstor-cli/internal/term"
	"github.com/openstor/openstor-cli/pkg/probe"
	minio "github.com/openstor/openstor-sdk/v8"
	"github.com/urfave/cli/v3"
)

var (
	retentionSetFlags = []cli.Flag{
		&cli.BoolFlag{
			Name: "recursive", Aliases: []string{"r"},
			Usage: "apply retention recursively",
		},
		&cli.BoolFlag{
			Name:  "bypass",
			Usage: "bypass governance",
		},
		&cli.StringFlag{
			Name: "version-id", Aliases: []string{"vid"},
			Usage: "apply retention to a specific object version",
		},
		&cli.StringFlag{
			Name:  "rewind",
			Usage: "roll back object(s) to current version at specified time",
		},
		&cli.BoolFlag{
			Name:  "versions",
			Usage: "apply retention object(s) and all its versions",
		},
		&cli.BoolFlag{
			Name:  "default",
			Usage: "set bucket default retention mode",
		},
		&cli.StringFlag{
			Name:  eventHoldFlag,
			Usage: "event hold state for the object retention request (on, off)",
		},
		&cli.StringFlag{
			Name:  eventHoldDurationFlag,
			Usage: "event hold duration in d days or y years (required for on)",
		},
	}
)

var retentionSetCmd = &cli.Command{
	Name:         "set",
	Usage:        "set retention for object(s)",
	Action:       commandAction(mainRetentionSet),
	OnUsageError: onUsageError,
	Before:       commandBefore(setGlobalsFromContext),
	Flags:        append(retentionSetFlags, globalFlags...),
	CustomHelpTemplate: `NAME:
  {{.FullName}} - {{.Usage}}

USAGE:
  {{.FullName}} [FLAGS] [governance | compliance] [VALIDITY] TARGET
  {{.FullName}} --event-hold off TARGET

FLAGS:
  {{range .VisibleFlags}}{{.}}
  {{end}}
VALIDITY:
  This argument must be formatted like Nd or Ny where 'd' denotes days and 'y' denotes years e.g. 10d, 3y.
  Event hold durations use the same format and are limited to 1-36500 days or 1-100 years.
  For event-hold ON, MODE and --event-hold-duration are required; VALIDITY is optional unless a fixed retention floor is wanted.
  For event-hold OFF on an existing object, no mode or validity is required to release it.
  Bucket defaults accept --event-hold-duration to enable the default event hold (with optional fixed validity).

EXAMPLES:
  1. Set object retention for a specific object
     $ {{.FullName}} compliance 30d store/mybucket/prefix/obj.csv

  2. Set object retention for recursively for all objects at a given prefix
     $ {{.FullName}} governance 30d store/mybucket/prefix --recursive

  3. Set object retention to a specific version of a specific object
     $ {{.FullName}} governance 30d store/mybucket/prefix/obj.csv --version-id "3Jr2x6fqlBUsVzbvPihBO3HgNpgZgAnp"

  4. Set object retention for recursively for all versions of all objects
     $ {{.FullName}} governance 30d store/mybucket/prefix --recursive --versions

  5. Set default lock retention configuration for a bucket
     $ {{.FullName}} --default governance 30d store/mybucket/

  6. Enable event-based retention on an object
     $ {{.FullName}} --event-hold on --event-hold-duration 7d governance store/mybucket/obj

  7. Release an active event hold on an object
     $ {{.FullName}} --event-hold off store/mybucket/obj

  8. Set an event-only bucket default and combined fixed/event defaults
     $ {{.FullName}} --default --event-hold-duration 7d governance store/mybucket/
     $ {{.FullName}} --default governance 30d --event-hold-duration 7d store/mybucket/
`}

type retentionSetOptions struct {
	target            string
	versionID         string
	recursive         bool
	timeRef           time.Time
	withVersions      bool
	mode              minio.RetentionMode
	validity          uint64
	unit              minio.ValidityUnit
	bypassGovernance  bool
	bucketMode        bool
	eventHold         minio.EventHoldStatus
	eventHoldDuration *minio.EventHoldDuration
}

type retentionSetFlagValues struct {
	versionID         string
	rewind            string
	eventHold         string
	eventHoldDuration string
	versions          bool
	recursive         bool
	bypass            bool
	defaultMode       bool
}

func parseSetRetentionArgs(cliCtx *cli.Command) (retentionSetOptions, *probe.Error) {
	return parseRetentionSetFlags(cliCtx.Args().Slice(), retentionSetFlagValues{
		versionID: cliCtx.String("version-id"), rewind: cliCtx.String("rewind"),
		eventHold: cliCtx.String(eventHoldFlag), eventHoldDuration: cliCtx.String(eventHoldDurationFlag),
		versions: cliCtx.Bool("versions"), recursive: cliCtx.Bool("recursive"),
		bypass: cliCtx.Bool("bypass"), defaultMode: cliCtx.Bool("default"),
	})
}

func parseRetentionSetFlags(args []string, flags retentionSetFlagValues) (retentionSetOptions, *probe.Error) {
	opts := retentionSetOptions{
		versionID: flags.versionID, timeRef: parseRewindFlag(flags.rewind), withVersions: flags.versions,
		recursive: flags.recursive, bypassGovernance: flags.bypass, bucketMode: flags.defaultMode,
	}
	now := UTCNow()
	if flags.defaultMode {
		status, err := parseEventHoldStatus(flags.eventHold)
		if err != nil {
			return opts, err
		}
		duration, err := parseEventHoldDuration(flags.eventHoldDuration)
		if err != nil {
			return opts, err
		}
		if status == minio.EventHoldDisabled {
			return opts, eventHoldInvalid("event hold OFF cannot be a bucket default")
		}
		if status == minio.EventHoldEnabled && duration == nil {
			return opts, eventHoldInvalid("event hold ON bucket default requires --event-hold-duration")
		}
		opts.eventHold = status
		opts.eventHoldDuration = duration
		if len(args) != 2 && len(args) != 3 {
			return opts, eventHoldInvalid("bucket default retention requires [governance | compliance] [VALIDITY] TARGET")
		}
		opts.mode = minio.RetentionMode(strings.ToUpper(args[0]))
		if !opts.mode.IsValid() {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid retention mode %q: use governance or compliance", args[0]))
		}
		if len(args) == 3 {
			validity, unit, err := parseRetentionValidity(args[1])
			if err != nil {
				return opts, eventHoldInvalid(fmt.Sprintf("invalid validity argument %q", args[1]))
			}
			opts.validity, opts.unit = validity, unit
		} else if duration == nil {
			return opts, eventHoldInvalid("bucket default retention requires VALIDITY or --event-hold-duration")
		}
		opts.target = args[len(args)-1]
		if opts.target == "" {
			return opts, eventHoldInvalid("invalid target url")
		}
		return opts, nil
	}

	status, duration, err := parseEventHoldOptions(flags.eventHold, flags.eventHoldDuration)
	if err != nil {
		return opts, err
	}
	opts.eventHold = status
	opts.eventHoldDuration = duration
	switch len(args) {
	case 1:
		if status != minio.EventHoldDisabled || duration != nil {
			return opts, eventHoldInvalid("retention requires [governance | compliance] VALIDITY TARGET")
		}
		opts.target = args[0]
	case 2:
		if status != minio.EventHoldEnabled || duration == nil {
			return opts, eventHoldInvalid("retention requires [governance | compliance] VALIDITY TARGET, or an event-hold ON mode and duration")
		}
		opts.mode = minio.RetentionMode(strings.ToUpper(args[0]))
		if !opts.mode.IsValid() {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid retention mode %q: use governance or compliance", args[0]))
		}
		if err := validateEventHoldUpload(status, duration, opts.mode, time.Time{}, now); err != nil {
			return opts, err
		}
		opts.target = args[1]
	case 3:
		opts.mode = minio.RetentionMode(strings.ToUpper(args[0]))
		if !opts.mode.IsValid() {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid retention mode %q: use governance or compliance", args[0]))
		}
		validity, unit, err := parseRetentionValidity(args[1])
		if err != nil {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid validity argument %q", args[1]))
		}
		opts.validity, opts.unit = validity, unit
		opts.target = args[2]
		date, dateErr := getRetainUntilDateFrom(now, validity, unit)
		if dateErr != nil {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid validity argument %q", args[1]))
		}
		retainUntil, parseErr := time.Parse(time.RFC3339, date)
		if parseErr != nil {
			return opts, eventHoldInvalid(fmt.Sprintf("invalid validity argument %q", args[1]))
		}
		if status != "" {
			if err := validateEventHoldUpload(status, duration, opts.mode, retainUntil, now); err != nil {
				return opts, err
			}
		}
	default:
		return opts, eventHoldInvalid("retention requires [governance | compliance] VALIDITY TARGET")
	}
	if opts.target == "" {
		return opts, eventHoldInvalid("invalid target url")
	}
	return opts, nil
}

// Set Retention for one object/version or many objects within a given prefix.
func setRetention(ctx context.Context, target, versionID string, timeRef time.Time, withOlderVersions, isRecursive bool,
	mode minio.RetentionMode, validity uint64, unit minio.ValidityUnit, bypassGovernance bool) error {
	return applyRetention(ctx, lockOpSet, target, versionID, timeRef, withOlderVersions, isRecursive, mode, validity, unit, bypassGovernance)
}

func setRetentionWithEventHold(ctx context.Context, target, versionID string, timeRef time.Time, withOlderVersions, isRecursive bool,
	mode minio.RetentionMode, validity uint64, unit minio.ValidityUnit, bypassGovernance bool, eventHold minio.EventHoldStatus, eventHoldDuration *minio.EventHoldDuration) error {
	return applyRetentionWithEventHold(ctx, lockOpSet, target, versionID, timeRef, withOlderVersions, isRecursive, mode, validity, unit, bypassGovernance, eventHold, eventHoldDuration)
}

func setBucketLock(urlStr string, mode minio.RetentionMode, validity uint64, unit minio.ValidityUnit) error {
	return applyBucketLockWithEventHold(lockOpSet, urlStr, mode, validity, unit, nil)
}

func setBucketLockWithEventHold(urlStr string, mode minio.RetentionMode, validity uint64, unit minio.ValidityUnit, eventHold *minio.EventHoldDuration) error {
	return applyBucketLockWithEventHold(lockOpSet, urlStr, mode, validity, unit, eventHold)
}

// main for retention set command.
func mainRetentionSet(cliCtx *cli.Command) error {
	ctx, cancelSetRetention := context.WithCancel(globalContext)
	defer cancelSetRetention()

	term.SetColor("RetentionSuccess", color.New(color.FgGreen, color.Bold))
	term.SetColor("RetentionFailure", color.New(color.FgYellow))

	if cliCtx.Args().Len() < 1 || cliCtx.Args().Len() > 3 {
		cli.ShowCommandHelpAndExit(context.Background(), cliCtx, "set", 1)
	}
	opts, parseErr := parseSetRetentionArgs(cliCtx)
	fatalIf(parseErr.Trace(), "Invalid retention arguments.")

	checkObjectLockSupport(ctx, opts.target)

	if opts.bucketMode {
		return setBucketLockWithEventHold(opts.target, opts.mode, opts.validity, opts.unit, opts.eventHoldDuration)
	}

	if opts.withVersions && opts.timeRef.IsZero() {
		opts.timeRef = time.Now().UTC()
	}

	return setRetentionWithEventHold(ctx, opts.target, opts.versionID, opts.timeRef, opts.withVersions, opts.recursive,
		opts.mode, opts.validity, opts.unit, opts.bypassGovernance, opts.eventHold, opts.eventHoldDuration)
}
