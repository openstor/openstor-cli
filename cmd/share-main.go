/*
 * MinIO Client (C) 2014, 2015 MinIO, Inc.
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
	"github.com/urfave/cli/v3"
)

var (
	shareFlags = []cli.Flag{}
)

var shareSubcommands = []*cli.Command{
	shareDownload,
	shareUpload,
	shareList,
}

// Share documents via URL.
var shareCmd = &cli.Command{
	Name:            "share",
	Usage:           "generate URL for temporary access to an object",
	Action:          commandAction(mainShare),
	Before:          commandBefore(setGlobalsFromContext),
	Flags:           append(shareFlags, globalFlags...),
	HideHelpCommand: true,
	Commands:        shareSubcommands,
}

// mainShare - main handler for mc share command.
func mainShare(ctx *cli.Command) error {
	commandNotFound(ctx, shareSubcommands)
	return nil
	// Sub-commands like "upload" and "download" have their own main.
}
