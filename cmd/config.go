/*
 * MinIO Client (C) 2015-2020 MinIO, Inc.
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
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/openstor/openstor-cli/pkg/probe"
)

// openStorCLIConfigDir contains the whole path to the CLI config dir.
var openStorCLIConfigDir string

// setOpenStorCLIConfigDir - set a custom OpenStor CLI config folder.
func setOpenStorCLIConfigDir(configDir string) {
	openStorCLIConfigDir = configDir
}

// getOpenStorCLIConfigDir - construct OpenStor CLI config folder.
func getOpenStorCLIConfigDir() (string, *probe.Error) {
	if openStorCLIConfigDir != "" {
		return openStorCLIConfigDir, nil
	}
	if dir := os.Getenv("OPENSTOR_CLI_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	homeDir, e := os.UserHomeDir()
	if e != nil {
		return "", probe.NewError(e)
	}
	configDir := filepath.Join(homeDir, defaultOpenStorCLIConfigDir())
	return configDir, nil
}

// Return the default OpenStor CLI config directory.
// Generally you want to use getOpenStorCLIConfigDir which returns custom overrides.
func defaultOpenStorCLIConfigDir() string {
	if runtime.GOOS == "windows" {
		return "openstor-cli"
	}
	return ".openstor-cli"
}

// mustGetOpenStorCLIConfigDir - construct OpenStor CLI config folder or fail
func mustGetOpenStorCLIConfigDir() (configDir string) {
	configDir, err := getOpenStorCLIConfigDir()
	fatalIf(err.Trace(), "Unable to get OpenStor CLI config directory.")

	return configDir
}

// createOpenStorCLIConfigDir - create OpenStor CLI config folder
func createOpenStorCLIConfigDir() *probe.Error {
	p, err := getOpenStorCLIConfigDir()
	if err != nil {
		return err.Trace()
	}
	if e := os.MkdirAll(p, 0700); e != nil {
		return probe.NewError(e)
	}
	return nil
}

// getOpenStorCLIConfigPath - construct OpenStor CLI configuration path
func getOpenStorCLIConfigPath() (string, *probe.Error) {
	if openStorCLIConfigDir != "" {
		return filepath.Join(openStorCLIConfigDir, globalOpenStorCLIConfigFile), nil
	}
	dir, err := getOpenStorCLIConfigDir()
	if err != nil {
		return "", err.Trace()
	}
	return filepath.Join(dir, globalOpenStorCLIConfigFile), nil
}

// mustGetOpenStorCLIConfigPath - similar to getOpenStorCLIConfigPath, ignores errors
func mustGetOpenStorCLIConfigPath() string {
	path, err := getOpenStorCLIConfigPath()
	fatalIf(err.Trace(), "Unable to get OpenStor CLI config path.")

	return path
}

// newOpenStorCLIConfig - initializes a new version '10' config.
func newOpenStorCLIConfig() *configV10 {
	cfg := newConfigV10()
	cfg.loadDefaults()
	return cfg
}

// loadMcConfigCached - returns loadOpenStorCLIConfig with a closure for config cache.
func loadOpenStorCLIConfigFactory() func() (*configV10, *probe.Error) {
	// Load once and cache in a closure.
	cfgCache, err := loadConfigV10()

	// loadOpenStorCLIConfig - reads configuration file and returns config.
	return func() (*configV10, *probe.Error) {
		return cfgCache, err
	}
}

// loadOpenStorCLIConfig - returns configuration, initialized later.
var loadOpenStorCLIConfig func() (*configV10, *probe.Error)

// saveOpenStorCLIConfig - saves configuration file and returns error if any.
func saveOpenStorCLIConfig(config *configV10) *probe.Error {
	if config == nil {
		return errInvalidArgument().Trace()
	}

	err := createOpenStorCLIConfigDir()
	if err != nil {
		return err.Trace(mustGetOpenStorCLIConfigDir())
	}

	// Save the config.
	if err := saveConfigV10(config); err != nil {
		return err.Trace(mustGetOpenStorCLIConfigPath())
	}

	// Refresh the config cache.
	loadOpenStorCLIConfig = loadOpenStorCLIConfigFactory()
	return nil
}

// isOpenStorCLIConfigExists returns err if config doesn't exist.
func isOpenStorCLIConfigExists() bool {
	configFile, err := getOpenStorCLIConfigPath()
	if err != nil {
		return false
	}
	if _, e := os.Stat(configFile); e != nil {
		return false
	}
	return true
}

// cleanAlias removes any forbidden trailing slashes or backslashes
// before validation.
func cleanAlias(s string) string {
	s = strings.TrimSuffix(s, "/")
	s = strings.TrimSuffix(s, "\\")
	return s
}

// isValidAlias - Check if alias valid.
func isValidAlias(alias string) bool {
	return regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9-_]+$").MatchString(alias)
}

// getAliasConfig retrieves host specific configuration such as access keys, signature type.
func getAliasConfig(alias string) (*aliasConfigV10, *probe.Error) {
	cliCfg, err := loadOpenStorCLIConfig()
	if err != nil {
		return nil, err.Trace(alias)
	}

	// if host is exact return quickly.
	if _, ok := cliCfg.Aliases[alias]; ok {
		hostCfg := cliCfg.Aliases[alias]
		return &hostCfg, nil
	}

	// return error if cannot be matched.
	return nil, errNoMatchingHost(alias).Trace(alias)
}

// mustGetHostConfig retrieves host specific configuration such as access keys, signature type.
func mustGetHostConfig(alias string) *aliasConfigV10 {
	aliasCfg, _ := getAliasConfig(alias)
	// If alias is not found,
	// look for it in the environment variable.
	if aliasCfg == nil {
		if envConfig, ok := os.LookupEnv(openStorCLIHostEnvPrefix + alias); ok {
			aliasCfg, _ = expandAliasFromEnv(envConfig)
		}
	}
	return aliasCfg
}

var (
	hostKeys      = regexp.MustCompile("^(https?://)(.*?):(.*)@(.*?)$")
	hostKeyTokens = regexp.MustCompile("^(https?://)(.*?):(.*?):(.*)@(.*?)$")
)

// parse url usually obtained from env.
func parseEnvURLStr(envURL string) (*url.URL, string, string, string, *probe.Error) {
	var accessKey, secretKey, sessionToken string
	var parsedURL string
	if hostKeyTokens.MatchString(envURL) {
		parts := hostKeyTokens.FindStringSubmatch(envURL)
		if len(parts) != 6 {
			return nil, "", "", "", errInvalidArgument().Trace(envURL)
		}
		accessKey = parts[2]
		secretKey = parts[3]
		sessionToken = parts[4]
		parsedURL = fmt.Sprintf("%s%s", parts[1], parts[5])
	} else if hostKeys.MatchString(envURL) {
		parts := hostKeys.FindStringSubmatch(envURL)
		if len(parts) != 5 {
			return nil, "", "", "", errInvalidArgument().Trace(envURL)
		}
		accessKey = parts[2]
		secretKey = parts[3]
		parsedURL = fmt.Sprintf("%s%s", parts[1], parts[4])
	}
	var u *url.URL
	var e error
	if parsedURL != "" {
		u, e = url.Parse(parsedURL)
	} else {
		u, e = url.Parse(envURL)
	}
	if e != nil {
		return nil, "", "", "", probe.NewError(e)
	}
	// Look for if URL has invalid values and return error.
	if !((u.Scheme == "http" || u.Scheme == "https") &&
		(u.Path == "/" || u.Path == "") && u.Opaque == "" &&
		!u.ForceQuery && u.RawQuery == "" && u.Fragment == "") {
		return nil, "", "", "", errInvalidArgument().Trace(u.String())
	}
	if accessKey == "" && secretKey == "" {
		if u.User != nil {
			accessKey = u.User.Username()
			secretKey, _ = u.User.Password()
		}
	}
	return u, accessKey, secretKey, sessionToken, nil
}

const openStorCLIHostEnvPrefix = "OPENSTOR_CLI_HOST_"

func expandAliasFromEnv(envURL string) (*aliasConfigV10, *probe.Error) {
	u, accessKey, secretKey, sessionToken, err := parseEnvURLStr(envURL)
	if err != nil {
		return nil, err.Trace(envURL)
	}

	return &aliasConfigV10{
		URL:          u.String(),
		API:          "S3v4",
		AccessKey:    accessKey,
		SecretKey:    secretKey,
		SessionToken: sessionToken,
	}, nil
}

// expandAlias expands aliased URL if any match is found, returns as is otherwise.
func expandAlias(aliasedURL string) (alias string, urlStr string, aliasCfg *aliasConfigV10, err *probe.Error) {
	// Extract alias from the URL.
	alias, path := url2Alias(aliasedURL)

	var envConfig string
	var ok bool

	envConfig, ok = os.LookupEnv(openStorCLIHostEnvPrefix + alias)

	if ok {
		aliasCfg, err = expandAliasFromEnv(envConfig)
		if err != nil {
			return "", "", nil, err.Trace(aliasedURL)
		}
		// OPENSTOR_CLI_HOST overrides S3 credentials/address, while explicitly configured
		// management settings remain available unless OPENSTOR_CLI_ADMIN_* overrides them.
		if stored, storedErr := getAliasConfig(alias); storedErr == nil {
			aliasCfg.AdminURL = stored.AdminURL
			aliasCfg.AdminCAFile = stored.AdminCAFile
			aliasCfg.CAFile = stored.CAFile
		}
		return alias, urlJoinPath(aliasCfg.URL, path), aliasCfg, nil
	}

	// Find the matching alias entry and expand the URL.
	if aliasCfg = mustGetHostConfig(alias); aliasCfg != nil {
		return alias, urlJoinPath(aliasCfg.URL, path), aliasCfg, nil
	}
	return "", aliasedURL, nil, nil // No matching entry found. Return original URL as is.
}

// mustExpandAlias expands aliased URL if any match is found, returns as is otherwise.
func mustExpandAlias(aliasedURL string) (alias string, urlStr string, aliasCfg *aliasConfigV10) {
	alias, urlStr, aliasCfg, _ = expandAlias(aliasedURL)
	return alias, urlStr, aliasCfg
}
