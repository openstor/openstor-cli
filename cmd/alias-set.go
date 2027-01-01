/*
 * MinIO Client (C) 2017-2020 MinIO, Inc.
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
	"bufio"
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/openstor/openstor-cli/internal/term"
	"github.com/openstor/openstor-cli/pkg/probe"
	minio "github.com/openstor/openstor-sdk/v8"
	"github.com/urfave/cli/v3"
	xterm "golang.org/x/term"
)

const cred = "YellowItalics"

var aliasSetFlags = []cli.Flag{
	&cli.StringFlag{
		Name:  "path",
		Value: "auto",
		Usage: "bucket path lookup supported by the server. Valid options are '[auto, on, off]'",
	},
	&cli.StringFlag{
		Name:  "api",
		Usage: "API signature. Only S3v4 is supported",
	},
}

var aliasSetCmd = &cli.Command{
	Name:    "set",
	Aliases: []string{"s"},
	Usage:   "set a new alias to configuration file",
	Action: commandAction(func(cli *cli.Command) error {
		return mainAliasSet(cli)
	}),
	OnUsageError:    onUsageError,
	Before:          commandBefore(setGlobalsFromContext),
	Flags:           append(aliasSetFlags, globalFlags...),
	HideHelpCommand: true,
	CustomHelpTemplate: `NAME:
  {{.FullName}} - {{.Usage}}

USAGE:
  {{.FullName}} ALIAS URL ACCESSKEY SECRETKEY

FLAGS:
  {{range .VisibleFlags}}{{.}}
  {{end}}
EXAMPLES:
  1. Add OpenStor service under "store" alias. For security reasons turn off bash history momentarily.
     {{DisableHistory}}
     {{Prompt}} {{.FullName}} store http://localhost:9000 openstor openstor123
     {{EnableHistory}}

  2. Add OpenStor service under "store" alias, to use dns style bucket lookup. For security reasons
     turn off bash history momentarily.
     {{DisableHistory}}
     {{Prompt}} {{.FullName}} store http://localhost:9000 openstor openstor123 --api "s3v4" --path "off"
     {{EnableHistory}}

  3. Add Amazon S3 storage service under "mys3" alias. For security reasons turn off bash history momentarily.
     {{DisableHistory}}
     {{Prompt}} {{.FullName}} mys3 https://s3.amazonaws.com \
                 BKIKJAA5BMMU2RHO6IBB V8f1CwQqAcwo80UEIJEjc5gVQUSSx5ohQ9GSrr12
     {{EnableHistory}}

  4. Add Amazon S3 storage service under "mys3" alias, prompting for keys.
     {{Prompt}} {{.FullName}} mys3 https://s3.amazonaws.com --api "s3v4" --path "off"
     Enter Access Key: BKIKJAA5BMMU2RHO6IBB
     Enter Secret Key: V8f1CwQqAcwo80UEIJEjc5gVQUSSx5ohQ9GSrr12

  5. Add Amazon S3 storage service under "mys3" alias using piped keys.
     {{DisableHistory}}
     {{Prompt}} echo -e "BKIKJAA5BMMU2RHO6IBB\nV8f1CwQqAcwo80UEIJEjc5gVQUSSx5ohQ9GSrr12" | \
                 {{.FullName}} mys3 https://s3.amazonaws.com --api "s3v4" --path "off"
     {{EnableHistory}}
`,
}

// checkAliasSetSyntax - verifies input arguments to 'alias set'.
func checkAliasSetSyntax(ctx *cli.Command, accessKey string, secretKey string) {
	args := ctx.Args().Slice()
	argsNr := len(args)
	if argsNr > 4 || argsNr < 2 {
		fatalIf(errInvalidArgument().Trace(ctx.Args().Tail()...),
			"Incorrect number of arguments for alias set command.")
	}

	alias := cleanAlias(argumentAt(args, 0))
	url := argumentAt(args, 1)
	api := ctx.String("api")
	path := ctx.String("path")

	if !isValidAlias(alias) {
		fatalIf(errInvalidAlias(alias), "Invalid alias.")
	}

	if !isValidHostURL(url) {
		fatalIf(errInvalidURL(url), "Invalid URL.")
	}

	if !isValidAccessKey(accessKey) {
		fatalIf(errInvalidArgument().Trace(accessKey),
			"Invalid access key `"+accessKey+"`.")
	}

	if !isValidSecretKey(secretKey) {
		fatalIf(errInvalidArgument().Trace(secretKey),
			"Invalid secret key `"+secretKey+"`.")
	}

	if api != "" && !isValidAPI(api) { // Empty value set to default "S3v4".
		fatalIf(errInvalidArgument().Trace(api),
			"Unrecognized API signature. Only `S3v4` is supported.")
	}

	if !isValidPath(path) {
		fatalIf(errInvalidArgument().Trace(path),
			"Unrecognized path value. Valid options are `[auto, on, off]`.")
	}
}

// setAlias - set an alias config.
func setAlias(alias string, aliasCfgV10 aliasConfigV10) aliasMessage {
	mcCfgV10, err := loadOpenStorCLIConfig()
	fatalIf(err.Trace(globalOpenStorCLIConfigVersion), "Unable to load config `"+mustGetOpenStorCLIConfigPath()+"`.")

	// Add new host.
	mcCfgV10.Aliases[alias] = aliasCfgV10

	err = saveOpenStorCLIConfig(mcCfgV10)
	fatalIf(err.Trace(alias), "Unable to update hosts in config version `"+mustGetOpenStorCLIConfigPath()+"`.")

	return aliasMessage{
		Alias:       alias,
		URL:         aliasCfgV10.URL,
		CAFile:      aliasCfgV10.CAFile,
		AdminURL:    aliasCfgV10.AdminURL,
		AdminCAFile: aliasCfgV10.AdminCAFile,
		AccessKey:   aliasCfgV10.AccessKey,
		SecretKey:   aliasCfgV10.SecretKey,
		API:         aliasCfgV10.API,
		Path:        aliasCfgV10.Path,
	}
}

// probeS3Signature checks that the S3 endpoint accepts SigV4 credentials.
func probeS3Signature(ctx context.Context, accessKey, secretKey, url, caFile string) (string, *probe.Error) {
	probeBucketName := randString(60, rand.NewSource(time.Now().UnixNano()), "probe-bucket-sign-")
	// Test s3 connection for API auto probe
	s3Config := &Config{
		// S3 connection parameters
		Insecure:  globalInsecure,
		CAFile:    caFile,
		AccessKey: accessKey,
		SecretKey: secretKey,
		HostURL:   urlJoinPath(url, probeBucketName),
		Debug:     globalDebug,
	}

	probeSignatureType := func(stype string) (string, *probe.Error) {
		s3Config.Signature = stype
		s3Client, err := S3New(s3Config)
		if err != nil {
			return "", err
		}

		if _, err := s3Client.Stat(ctx, StatOptions{}); err != nil {
			e := err.ToGoError()
			if _, ok := e.(BucketDoesNotExist); ok {
				// Bucket doesn't exist, means signature probing worked successfully.
				return stype, nil
			}
			// AccessDenied means Stat() is not allowed but credentials are valid.
			// AccessDenied is only returned when policy doesn't allow HeadBucket
			// operations.
			if minio.ToErrorResponse(err.ToGoError()).Code == "AccessDenied" {
				return stype, nil
			}

			// For any other errors we fail.
			return "", err.Trace(s3Config.Signature)
		}
		return stype, nil
	}

	stype, err := probeSignatureType("s3v4")
	if err != nil {
		return "", err.Trace("s3v4")
	}
	return stype, nil
}

// BuildS3Config constructs an S3 Config and does
// signature auto-probe when needed.
func BuildS3Config(ctx context.Context, url, accessKey, secretKey, api, path, caFile string) (*Config, *probe.Error) {
	if caFile != "" {
		if _, _, err := loadS3CAs(caFile); err != nil {
			return nil, probe.NewError(err)
		}
	}
	s3Config := NewS3Config(url, &aliasConfigV10{
		CAFile:    caFile,
		AccessKey: accessKey,
		SecretKey: secretKey,
		URL:       url,
		Path:      path,
	})

	// If api is provided we do not auto probe signature, this is
	// required in situations when signature type is provided by the user.
	if api != "" {
		s3Config.Signature = api
		return s3Config, nil
	}
	// Probe S3 signature version
	api, err := probeS3Signature(ctx, accessKey, secretKey, url, caFile)
	if err != nil {
		return nil, err.Trace(url, accessKey, secretKey, api, path)
	}

	s3Config.Signature = api
	// Success.
	return s3Config, nil
}

// fetchAliasKeys - returns the user accessKey and secretKey
func fetchAliasKeys(args []string) (string, string) {
	accessKey := ""
	secretKey := ""
	term.SetColor(cred, color.New(color.FgYellow, color.Italic))
	isTerminal := xterm.IsTerminal(int(os.Stdin.Fd()))
	reader := bufio.NewReader(os.Stdin)

	argsNr := len(args)

	if argsNr == 2 {
		if isTerminal {
			fmt.Printf("%s", term.Colorize(cred, "Enter Access Key: "))
		}
		value, _, _ := reader.ReadLine()
		accessKey = string(value)
	} else {
		accessKey = argumentAt(args, 2)
	}

	if argsNr == 2 || argsNr == 3 {
		if isTerminal {
			fmt.Printf("%s", term.Colorize(cred, "Enter Secret Key: "))
			bytePassword, _ := xterm.ReadPassword(int(os.Stdin.Fd()))
			fmt.Printf("\n")
			secretKey = string(bytePassword)
		} else {
			value, _, _ := reader.ReadLine()
			secretKey = string(value)
		}
	} else {
		secretKey = argumentAt(args, 3)
	}

	return accessKey, secretKey
}

func mainAliasSet(cli *cli.Command) error {
	term.SetColor("AliasMessage", color.New(color.FgGreen))
	var (
		args  = cli.Args().Slice()
		alias = cleanAlias(argumentAt(args, 0))
		url   = trimTrailingSeparator(argumentAt(args, 1))
		api   = cli.String("api")
		path  = cli.String("path")
	)

	adminURL := commandStringOverride(cli, "admin-url")
	adminCA, adminCASelected := commandStringOverrideSelected(cli, "admin-ca")
	if adminURL != "" {
		if _, err := validateAdminEndpoint(adminURL); err != nil {
			return err
		}
	}
	if adminCASelected && strings.TrimSpace(adminCA) == "" {
		return fmt.Errorf("resolve admin CA path: admin CA file path is empty")
	}
	if adminCA != "" {
		// Persist a stable path so later commands can run from another directory.
		absoluteCA, err := filepath.Abs(adminCA)
		if err != nil {
			return fmt.Errorf("resolve admin CA path: %w", err)
		}
		adminCA = absoluteCA
		if _, _, err := loadAdminCAs(adminCA); err != nil {
			return err
		}
	}
	caFile, caSelected := commandStringOverrideSelected(cli, "ca")
	if caSelected && strings.TrimSpace(caFile) == "" {
		return fmt.Errorf("resolve S3 CA path: S3 CA file path is empty")
	}
	if caFile != "" {
		// Persist a stable path so later commands can run from another directory.
		absoluteCA, err := filepath.Abs(caFile)
		if err != nil {
			return fmt.Errorf("resolve S3 CA path: %w", err)
		}
		caFile = absoluteCA
		if _, _, err := loadS3CAs(caFile); err != nil {
			return err
		}
	}
	accessKey, secretKey := fetchAliasKeys(args)
	checkAliasSetSyntax(cli, accessKey, secretKey)

	ctx, cancelAliasAdd := context.WithCancel(globalContext)
	defer cancelAliasAdd()

	probeCA, caErr := resolveEndpointCA(alias, caFile, caSelected, "OPENSTOR_CLI_CA", "", "S3")
	if caErr != nil {
		return caErr
	}
	if probeCA != "" && probeCA != caFile {
		if _, _, loadErr := loadS3CAs(probeCA); loadErr != nil {
			return loadErr
		}
	}

	s3Config, err := BuildS3Config(ctx, url, accessKey, secretKey, api, path, probeCA)
	fatalIf(err.Trace(cli.Args().Slice()...), "Unable to initialize new alias from the provided credentials.")

	msg := setAlias(alias, aliasConfigV10{
		AdminURL:    adminURL,
		AdminCAFile: adminCA,
		CAFile:      caFile,
		URL:         s3Config.HostURL,
		AccessKey:   s3Config.AccessKey,
		SecretKey:   s3Config.SecretKey,
		API:         s3Config.Signature,
		Path:        path,
	}) // Add an alias with specified credentials.

	msg.op = "set"

	printMsg(msg)
	return nil
}
