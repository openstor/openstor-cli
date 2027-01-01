/*
 * MinIO Client (C) 2014-2020 MinIO, Inc.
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
	"net/url"

	"github.com/openstor/openstor-cli/internal/term"
	json "github.com/openstor/openstor-cli/pkg/colorjson"
	"github.com/openstor/openstor-cli/pkg/probe"
	"github.com/urfave/cli/v3"
)

//   Configure an alias in OpenStor CLI client
//
//   ----
//   NOTE: that the alias command only writes values to the config file.
//   It does not use any configuration values from the environment variables.
//
//   One needs to edit configuration file manually, this is purposefully done
//   so to avoid taking credentials over cli arguments. It is a security precaution
//   ----
//

var (
	aliasFlags = []cli.Flag{}
)

var aliasSubcommands = []*cli.Command{
	aliasSetCmd,
	aliasListCmd,
	aliasRemoveCmd,
}

var aliasCmd = &cli.Command{
	Name:            "alias",
	Usage:           "set, remove and list aliases in configuration file",
	Action:          commandAction(mainAlias),
	Before:          commandBefore(setGlobalsFromContext),
	HideHelpCommand: true,
	Flags:           append(aliasFlags, globalFlags...),
	Commands:        aliasSubcommands,
}

// mainAlias handles the alias command group, whose subcommands maintain the configuration file.
func mainAlias(ctx *cli.Command) error {
	commandNotFound(ctx, aliasSubcommands)
	return nil
	// Sub-commands like add, list and remove have their own main.
}

// aliasMessage container for content message structure
type aliasMessage struct {
	op          string
	prettyPrint bool
	Status      string `json:"status"`
	Alias       string `json:"alias"`
	URL         string `json:"URL"`
	CAFile      string `json:"caFile,omitempty"`
	AdminURL    string `json:"adminURL,omitempty"`
	AdminCAFile string `json:"adminCAFile,omitempty"`
	AccessKey   string `json:"accessKey,omitempty"`
	SecretKey   string `json:"secretKey,omitempty"`
	API         string `json:"api,omitempty"`
	Path        string `json:"path,omitempty"`
}

// Print the config information of one alias, when prettyPrint flag
// is activated, fields contents are cut and '...' will be added to
// show a pretty table of all aliases configurations
func (h aliasMessage) String() string {
	h = h.redacted()
	switch h.op {
	case "list":
		// Create a new pretty table with cols configuration
		t := newPrettyRecord(2,
			Row{"Alias", "Alias"},
			Row{"URL", "URL"},
			Row{"CA", "Path"},
			Row{"AdminURL", "URL"},
			Row{"AdminCA", "Path"},
			Row{"AccessKey", "AccessKey"},
			Row{"SecretKey", "SecretKey"},
			Row{"API", "API"},
			Row{"Path", "Path"},
		)
		return t.buildRecord(h.Alias, h.URL, h.CAFile, h.AdminURL, h.AdminCAFile, h.AccessKey, h.SecretKey, h.API, h.Path)
	case "remove":
		return term.Colorize("AliasMessage", "Removed `"+h.Alias+"` successfully.")
	case "set":
		return term.Colorize("AliasMessage", "Added `"+h.Alias+"` successfully.")
	default:
		return ""
	}
}

// JSON jsonified host message
func (h aliasMessage) JSON() string {
	h = h.redacted()
	h.Status = "success"
	jsonMessageBytes, e := json.MarshalIndent(h, "", " ")
	fatalIf(probe.NewError(e), "Unable to marshal into JSON.")

	return string(jsonMessageBytes)
}

// Export commands retain their explicit backup contract; normal status output
// must not reveal credentials, including the JSON response to alias set.
func (h aliasMessage) redacted() aliasMessage {
	if h.AccessKey != "" {
		h.AccessKey = traceRedacted
	}
	if h.SecretKey != "" {
		h.SecretKey = traceRedacted
	}
	if u, err := url.Parse(h.URL); err == nil {
		h.URL = redactTraceURL(u).String()
	}
	if u, err := url.Parse(h.AdminURL); err == nil {
		h.AdminURL = redactTraceURL(u).String()
	}
	return h
}
