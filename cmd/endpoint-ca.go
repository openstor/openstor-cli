package cmd

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

// endpointCASetting applies one endpoint's CA precedence without consulting the
// other endpoint: explicit flag, alias environment, global environment, alias
// configuration, then the CLI global Root CAs.
func endpointCASetting(command string, commandSelected bool, envName, alias, configured string) (string, bool) {
	if commandSelected || command != "" {
		return command, true
	}
	if value := os.Getenv(envName + "_" + alias); value != "" {
		return value, true
	}
	if value := os.Getenv(envName); value != "" {
		return value, true
	}
	if configured != "" {
		return configured, true
	}
	return "", false
}

func resolveEndpointCA(alias, command string, commandSelected bool, envName, configured, endpoint string) (string, error) {
	path, selected := endpointCASetting(command, commandSelected, envName, alias, configured)
	if !selected {
		return "", nil
	}
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("%s CA file path is empty", endpoint)
	}
	return path, nil
}

func resolveS3CA(alias string, cfg *aliasConfigV10) (string, error) {
	return resolveEndpointCA(alias, globalCA, globalCASelected, "OPENSTOR_CLI_CA", cfg.CAFile, "S3")
}

func resolveAdminCA(alias string, cfg *aliasConfigV10) (string, error) {
	return resolveEndpointCA(alias, globalAdminCA, globalAdminCASelected, "OPENSTOR_CLI_ADMIN_CA", cfg.AdminCAFile, "admin")
}

func resolveAdminConnection(alias string, cfg *aliasConfigV10) (string, string, error) {
	ca, err := resolveAdminCA(alias, cfg)
	if err != nil {
		return "", "", err
	}
	return adminSetting(globalAdminURL, "OPENSTOR_CLI_ADMIN_URL", alias, cfg.AdminURL, cfg.URL), ca, nil
}

func loadS3CAs(path string) (*x509.CertPool, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("read S3 CA: %w", err)
	}
	roots, err := x509.SystemCertPool()
	if err != nil || roots == nil {
		roots = x509.NewCertPool()
	}
	if !roots.AppendCertsFromPEM(data) {
		return nil, "", fmt.Errorf("S3 CA file contains no valid PEM certificates")
	}
	hash := sha256.Sum256(data)
	return roots, hex.EncodeToString(hash[:]), nil
}
