package cmd

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/openstor/openstor-cli/internal/term"
	"github.com/openstor/openstor-cli/pkg/probe"
	"github.com/openstor/openstor-sdk/v8/pkg/admin"
	"github.com/urfave/cli/v3"
)

func preserveEndpointCAState(t *testing.T) {
	t.Helper()
	previousAdminURL, previousAdminCA, previousAdminCASelected := globalAdminURL, globalAdminCA, globalAdminCASelected
	previousCA, previousCASelected := globalCA, globalCASelected
	previousRoots := globalRootCAs
	previousInsecure, previousDebug := globalInsecure, globalDebug
	t.Cleanup(func() {
		globalAdminURL, globalAdminCA, globalAdminCASelected = previousAdminURL, previousAdminCA, previousAdminCASelected
		globalCA, globalCASelected = previousCA, previousCASelected
		globalRootCAs = previousRoots
		globalInsecure, globalDebug = previousInsecure, previousDebug
	})
	globalAdminURL, globalAdminCA, globalAdminCASelected = "", "", false
	globalCA, globalCASelected = "", false
	globalInsecure, globalDebug = false, false
}

func testEndpointHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/openstor/admin/v3/info":
		adminInfoFixture(w, r)
	case r.Method == http.MethodHead:
		w.WriteHeader(http.StatusNotFound)
	default:
		w.Header().Set("Content-Type", "application/xml")
		_, _ = io.WriteString(w, `<ListAllMyBucketsResult><Buckets></Buckets></ListAllMyBucketsResult>`)
	}
}

func newTestTLSServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: serial, Subject: pkix.Name{CommonName: "OpenStor endpoint test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, DNSNames: []string{"localhost"},
		BasicConstraintsValid: true, IsCA: true,
		KeyUsage:    x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(handler)
	server.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	server.StartTLS()
	t.Cleanup(server.Close)
	return server
}

func writeTestCertFile(t *testing.T, path string, certificates ...*x509.Certificate) string {
	t.Helper()
	var data []byte
	for _, certificate := range certificates {
		data = append(data, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certificate.Raw})...)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func rootPoolFor(certificates ...*x509.Certificate) *x509.CertPool {
	pool := x509.NewCertPool()
	for _, certificate := range certificates {
		pool.AddCert(certificate)
	}
	return pool
}

func s3ListAttempt(factory func(*Config) (Client, *probe.Error), config Config) error {
	client, err := factory(&config)
	if err != nil {
		return err.ToGoError()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, requestErr := client.(*S3Client).api.ListBuckets(ctx)
	return requestErr
}

func adminInfoAttempt(factory func(*Config) (*admin.AdminClient, *probe.Error), config Config) error {
	client, err := factory(&config)
	if err != nil {
		return err.ToGoError()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	_, requestErr := client.ServerInfo(ctx)
	return requestErr
}

func resetConfigCacheForTest() {
	cfgMutex.Lock()
	cacheCfgV10 = nil
	cfgMutex.Unlock()
}

func TestEndpointCAPrecedence(t *testing.T) {
	preserveEndpointCAState(t)
	for _, endpoint := range []struct {
		name, envName string
		resolve       func(string, *aliasConfigV10) (string, error)
		setGlobal     func(string, bool)
		setConfigured func(*aliasConfigV10, string)
	}{
		{"S3", "OPENSTOR_CLI_CA", resolveS3CA,
			func(value string, selected bool) { globalCA, globalCASelected = value, selected },
			func(cfg *aliasConfigV10, value string) { cfg.CAFile = value }},
		{"admin", "OPENSTOR_CLI_ADMIN_CA", resolveAdminCA,
			func(value string, selected bool) { globalAdminCA, globalAdminCASelected = value, selected },
			func(cfg *aliasConfigV10, value string) { cfg.AdminCAFile = value }},
	} {
		t.Run(endpoint.name, func(t *testing.T) {
			t.Setenv(endpoint.envName, "")
			t.Setenv(endpoint.envName+"_store", "")
			endpoint.setGlobal("", false)
			cfg := &aliasConfigV10{}
			endpoint.setConfigured(cfg, "/configured.pem")
			t.Setenv(endpoint.envName+"_store", "/alias-env.pem")
			t.Setenv(endpoint.envName, "/global-env.pem")
			if path, err := endpoint.resolve("store", cfg); err != nil || path != "/alias-env.pem" {
				t.Fatalf("alias environment precedence = %q, %v", path, err)
			}
			endpoint.setGlobal("/command.pem", true)
			if path, err := endpoint.resolve("store", cfg); err != nil || path != "/command.pem" {
				t.Fatalf("command precedence = %q, %v", path, err)
			}
			endpoint.setGlobal("", false)
			t.Setenv(endpoint.envName+"_store", "")
			if path, err := endpoint.resolve("store", cfg); err != nil || path != "/global-env.pem" {
				t.Fatalf("global environment precedence = %q, %v", path, err)
			}
			t.Setenv(endpoint.envName, "")
			if path, err := endpoint.resolve("store", cfg); err != nil || path != "/configured.pem" {
				t.Fatalf("alias configuration precedence = %q, %v", path, err)
			}
			endpoint.setConfigured(cfg, "")
			if path, err := endpoint.resolve("store", cfg); err != nil || path != "" {
				t.Fatalf("global Root CAs fallback = %q, %v", path, err)
			}
			endpoint.setGlobal("", true)
			endpoint.setConfigured(cfg, "/configured.pem")
			if _, err := endpoint.resolve("store", cfg); err == nil {
				t.Fatal("explicitly empty CA flag did not fail closed")
			}
		})
	}

	globalCA, globalCASelected = "", false
	globalAdminCA, globalAdminCASelected = "", false
	cfg := &aliasConfigV10{CAFile: "/s3.pem", AdminCAFile: "/admin.pem"}
	if path, err := resolveS3CA("store", cfg); err != nil || path != "/s3.pem" {
		t.Fatalf("S3 CA = %q, %v", path, err)
	}
	if path, err := resolveAdminCA("store", cfg); err != nil || path != "/admin.pem" {
		t.Fatalf("admin CA = %q, %v", path, err)
	}
	cfg.AdminCAFile = ""
	if path, err := resolveAdminCA("store", cfg); err != nil || path != "" {
		t.Fatalf("admin CA inherited S3 CA: %q, %v", path, err)
	}
	cfg.CAFile = ""
	cfg.AdminCAFile = "/admin.pem"
	if path, err := resolveS3CA("store", cfg); err != nil || path != "" {
		t.Fatalf("S3 CA inherited admin CA: %q, %v", path, err)
	}
}

func TestEndpointCAParserFlagAndEnvironmentPrecedence(t *testing.T) {
	for _, endpoint := range []struct {
		name, flag, envName string
	}{
		{name: "S3", flag: "ca", envName: "OPENSTOR_CLI_CA"},
		{name: "admin", flag: "admin-ca", envName: "OPENSTOR_CLI_ADMIN_CA"},
	} {
		t.Run(endpoint.name, func(t *testing.T) {
			for _, test := range []struct {
				name                         string
				position                     string
				commandSet                   bool
				command, aliasEnv, globalEnv string
				configured, want             string
				wantErr                      bool
			}{
				{name: "root flag", position: "root", commandSet: true, command: "/root.pem", aliasEnv: "/alias-env.pem", globalEnv: "/global-env.pem", configured: "/configured.pem", want: "/root.pem"},
				{name: "child flag", position: "child", commandSet: true, command: "/child.pem", aliasEnv: "/alias-env.pem", globalEnv: "/global-env.pem", configured: "/configured.pem", want: "/child.pem"},
				{name: "leaf flag", position: "leaf", commandSet: true, command: "/leaf.pem", globalEnv: "/global-env.pem", configured: "/configured.pem", want: "/leaf.pem"},
				{name: "alias environment", aliasEnv: "/alias-env.pem", globalEnv: "/global-env.pem", configured: "/configured.pem", want: "/alias-env.pem"},
				{name: "global environment", globalEnv: "/global-env.pem", configured: "/configured.pem", want: "/global-env.pem"},
				{name: "alias configuration", configured: "/configured.pem", want: "/configured.pem"},
				{name: "explicit empty flag", position: "leaf", commandSet: true, aliasEnv: "/alias-env.pem", configured: "/configured.pem", wantErr: true},
			} {
				t.Run(test.name, func(t *testing.T) {
					t.Setenv(endpoint.envName+"_store", test.aliasEnv)
					t.Setenv(endpoint.envName, test.globalEnv)
					flag := func() cli.Flag { return &cli.StringFlag{Name: endpoint.flag} }
					leaf := &cli.Command{Name: "set", Flags: []cli.Flag{flag()}, Action: commandAction(func(command *cli.Command) error {
						value, selected := commandStringOverrideSelected(command, endpoint.flag)
						got, err := resolveEndpointCA("store", value, selected, endpoint.envName, test.configured, endpoint.name)
						if test.wantErr {
							if err == nil {
								t.Fatal("explicitly empty CA flag did not fail closed")
							}
							return nil
						}
						if err != nil || got != test.want {
							t.Fatalf("resolved CA = %q, %v; want %q", got, err, test.want)
						}
						return nil
					})}
					parent := &cli.Command{Name: "alias", Flags: []cli.Flag{flag()}, Commands: []*cli.Command{leaf}}
					root := cloneCommand(&cli.Command{Name: "openstor-cli", Flags: []cli.Flag{flag()}, Commands: []*cli.Command{parent}, ExitErrHandler: ignoreCLIExit})
					args := []string{"openstor-cli", "alias", "set"}
					if test.commandSet {
						argument := "--" + endpoint.flag + "=" + test.command
						switch test.position {
						case "root":
							args = []string{"openstor-cli", argument, "alias", "set"}
						case "child":
							args = []string{"openstor-cli", "alias", argument, "set"}
						case "leaf":
							args = append(args, argument)
						}
					}
					if err := runCLICommand(context.Background(), root, args); err != nil {
						t.Fatal(err)
					}
				})
			}
		})
	}
}

func TestEndpointCADefaultRootFallbackAndRealTLSEndpoints(t *testing.T) {
	preserveEndpointCAState(t)
	t.Setenv("OPENSTOR_CLI_CA", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA", "")
	t.Setenv("OPENSTOR_CLI_CA_store", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA_store", "")

	shared := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	globalRootCAs = rootPoolFor(shared.Certificate())
	s3Factory := newFactory()
	adminFactory := NewAdminFactory()
	if err := s3ListAttempt(s3Factory, Config{HostURL: shared.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4"}); err != nil {
		t.Fatalf("default S3 Root CAs fallback failed: %v", err)
	}
	if err := adminInfoAttempt(adminFactory, Config{HostURL: shared.URL, AccessKey: "access", SecretKey: "secret"}); err != nil {
		t.Fatalf("default admin Root CAs fallback failed: %v", err)
	}

	s3Server := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	adminServer := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	if s3Server.Certificate().Equal(adminServer.Certificate()) {
		t.Fatal("fixture servers unexpectedly share a certificate")
	}
	dir := t.TempDir()
	s3CA := writeTestCertFile(t, filepath.Join(dir, "s3.pem"), s3Server.Certificate())
	adminCA := writeTestCertFile(t, filepath.Join(dir, "admin.pem"), adminServer.Certificate())
	sharedCA := writeTestCertFile(t, filepath.Join(dir, "shared.pem"), s3Server.Certificate(), adminServer.Certificate())

	// Explicit CA material replaces the default and the two endpoints do not inherit from each other.
	globalRootCAs = x509.NewCertPool()
	if err := s3ListAttempt(s3Factory, Config{HostURL: s3Server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: s3CA}); err != nil {
		t.Fatalf("S3 CA rejected its own endpoint: %v", err)
	}
	if err := adminInfoAttempt(adminFactory, Config{HostURL: adminServer.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: adminCA}); err != nil {
		t.Fatalf("admin CA rejected its own endpoint: %v", err)
	}
	if err := s3ListAttempt(s3Factory, Config{HostURL: adminServer.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: s3CA}); err == nil {
		t.Fatal("S3 CA trusted the independent admin endpoint")
	}
	if err := adminInfoAttempt(adminFactory, Config{HostURL: s3Server.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: adminCA}); err == nil {
		t.Fatal("admin CA trusted the independent S3 endpoint")
	}
	for _, server := range []*httptest.Server{s3Server, adminServer} {
		if err := s3ListAttempt(s3Factory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: sharedCA}); err != nil {
			t.Fatalf("shared S3 CA failed for %s: %v", server.URL, err)
		}
		if err := adminInfoAttempt(adminFactory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: sharedCA}); err != nil {
			t.Fatalf("shared admin CA failed for %s: %v", server.URL, err)
		}
	}

	globalRootCAs = rootPoolFor(adminServer.Certificate())
	if err := s3ListAttempt(s3Factory, Config{HostURL: s3Server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: s3CA}); err != nil {
		t.Fatalf("S3 explicit CA failed with independent global roots: %v", err)
	}
	if err := s3ListAttempt(s3Factory, Config{HostURL: adminServer.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: s3CA}); err == nil {
		t.Fatal("explicit S3 CA fell back to global admin roots")
	}
	if err := adminInfoAttempt(adminFactory, Config{HostURL: adminServer.URL, AccessKey: "access", SecretKey: "secret"}); err != nil {
		t.Fatalf("admin default roots failed: %v", err)
	}
	if err := adminInfoAttempt(adminFactory, Config{HostURL: s3Server.URL, AccessKey: "access", SecretKey: "secret"}); err == nil {
		t.Fatal("S3 CA implicitly granted admin trust")
	}
	globalRootCAs = rootPoolFor(s3Server.Certificate())
	if err := adminInfoAttempt(adminFactory, Config{HostURL: adminServer.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: adminCA}); err != nil {
		t.Fatalf("admin explicit CA failed with independent global roots: %v", err)
	}
	if err := adminInfoAttempt(adminFactory, Config{HostURL: s3Server.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: adminCA}); err == nil {
		t.Fatal("explicit admin CA fell back to global S3 roots")
	}
}

func TestEndpointCAInvalidSelectionFailsClosed(t *testing.T) {
	preserveEndpointCAState(t)
	t.Setenv("OPENSTOR_CLI_CA", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA", "")
	t.Setenv("OPENSTOR_CLI_CA_store", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA_store", "")

	var requests atomic.Int32
	server := newTestTLSServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		testEndpointHandler(w, r)
	}))
	globalRootCAs = rootPoolFor(server.Certificate())
	dir := t.TempDir()
	validCA := writeTestCertFile(t, filepath.Join(dir, "valid.pem"), server.Certificate())
	emptyCA := filepath.Join(dir, "empty.pem")
	if err := os.WriteFile(emptyCA, nil, 0600); err != nil {
		t.Fatal(err)
	}
	invalidCA := filepath.Join(dir, "invalid.pem")
	if err := os.WriteFile(invalidCA, []byte("not a certificate"), 0600); err != nil {
		t.Fatal(err)
	}
	missingCA := filepath.Join(dir, "missing.pem")
	unreadableCA := writeTestCertFile(t, filepath.Join(dir, "unreadable.pem"), server.Certificate())
	if err := os.Chmod(unreadableCA, 0); err != nil {
		t.Fatal(err)
	}
	s3Factory := newFactory()
	adminFactory := NewAdminFactory()
	for name, path := range map[string]string{"missing": missingCA, "empty": emptyCA, "invalid PEM": invalidCA, "directory": dir} {
		t.Run(name, func(t *testing.T) {
			if err := s3ListAttempt(s3Factory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: path}); err == nil {
				t.Fatal("S3 accepted invalid selected CA")
			}
			if err := adminInfoAttempt(adminFactory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: path}); err == nil {
				t.Fatal("admin accepted invalid selected CA")
			}
		})
	}
	t.Run("unreadable", func(t *testing.T) {
		if _, err := os.ReadFile(unreadableCA); err == nil {
			t.Skip("file permissions are not enforced for this user or platform")
		}
		if err := s3ListAttempt(s3Factory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: unreadableCA}); err == nil {
			t.Fatal("S3 accepted an unreadable selected CA")
		}
		if err := adminInfoAttempt(adminFactory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: unreadableCA}); err == nil {
			t.Fatal("admin accepted an unreadable selected CA")
		}
	})
	if requests.Load() != 0 {
		t.Fatalf("invalid CA reached the endpoint %d times", requests.Load())
	}

	t.Setenv("OPENSTOR_CLI_CA_store", missingCA)
	t.Setenv("OPENSTOR_CLI_CA", validCA)
	cfg := &aliasConfigV10{CAFile: validCA}
	path, err := resolveS3CA("store", cfg)
	if err != nil || path != missingCA {
		t.Fatalf("S3 alias environment did not override lower sources: %q, %v", path, err)
	}
	if err := s3ListAttempt(s3Factory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: path}); err == nil {
		t.Fatal("invalid higher-precedence S3 CA fell back to lower source")
	}
	t.Setenv("OPENSTOR_CLI_CA_store", "")
	t.Setenv("OPENSTOR_CLI_CA", missingCA)
	cfg = &aliasConfigV10{CAFile: validCA}
	path, err = resolveS3CA("store", cfg)
	if err != nil || path != missingCA {
		t.Fatalf("S3 global environment did not override alias configuration: %q, %v", path, err)
	}
	if err := s3ListAttempt(s3Factory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: path}); err == nil {
		t.Fatal("invalid global S3 CA fell back to alias configuration")
	}
	t.Setenv("OPENSTOR_CLI_ADMIN_CA_store", missingCA)
	t.Setenv("OPENSTOR_CLI_ADMIN_CA", validCA)
	cfg = &aliasConfigV10{AdminCAFile: validCA}
	path, err = resolveAdminCA("store", cfg)
	if err != nil || path != missingCA {
		t.Fatalf("admin alias environment did not override lower sources: %q, %v", path, err)
	}
	if err := adminInfoAttempt(adminFactory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", AdminCAFile: path}); err == nil {
		t.Fatal("invalid higher-precedence admin CA fell back to lower source")
	}
	if _, err := BuildS3Config(context.Background(), server.URL, "access", "secret", "s3v4", "on", invalidCA); err == nil {
		t.Fatal("BuildS3Config accepted invalid CA without probing")
	}
	builtCAConfig, buildCAProbeErr := BuildS3Config(context.Background(), server.URL, "access", "secret", "s3v4", "on", validCA)
	if buildCAProbeErr != nil {
		t.Fatalf("BuildS3Config failed with selected CA: %v", buildCAProbeErr.ToGoError())
	}
	requireSameCAFile(t, builtCAConfig.CAFile, validCA)
}

func TestEndpointCACacheIsolation(t *testing.T) {
	preserveEndpointCAState(t)
	t.Setenv("OPENSTOR_CLI_CA", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA", "")
	t.Setenv("OPENSTOR_CLI_CA_store", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA_store", "")
	globalRootCAs = x509.NewCertPool()

	server := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	dir := t.TempDir()
	caA := writeTestCertFile(t, filepath.Join(dir, "a.pem"), server.Certificate())
	other := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	caB := writeTestCertFile(t, filepath.Join(dir, "b.pem"), other.Certificate())
	caACopy := writeTestCertFile(t, filepath.Join(dir, "a-copy.pem"), server.Certificate())

	s3Factory := newFactory()
	baseS3 := Config{HostURL: "https://127.0.0.1:9443", AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: caA}
	first, err := s3Factory(&baseS3)
	if err != nil {
		t.Fatal(err)
	}
	again, err := s3Factory(&baseS3)
	if err != nil || first.(*S3Client).api != again.(*S3Client).api {
		t.Fatal("identical S3 CA did not reuse the cached client")
	}
	copied := baseS3
	copied.CAFile = caACopy
	reused, err := s3Factory(&copied)
	if err != nil || first.(*S3Client).api != reused.(*S3Client).api {
		t.Fatal("same S3 CA content at another path did not reuse the cached client")
	}
	changed := baseS3
	changed.CAFile = caB
	otherClient, err := s3Factory(&changed)
	if err != nil || first.(*S3Client).api == otherClient.(*S3Client).api {
		t.Fatal("different S3 CA fingerprints shared a cached client")
	}

	adminFactory := NewAdminFactory()
	baseAdmin := Config{HostURL: "https://127.0.0.1:9444", AccessKey: "access", SecretKey: "secret", AdminCAFile: caA}
	adminFirst, err := adminFactory(&baseAdmin)
	if err != nil {
		t.Fatal(err)
	}
	adminAgain, err := adminFactory(&baseAdmin)
	if err != nil || adminFirst != adminAgain {
		t.Fatal("identical admin CA did not reuse the cached client")
	}
	adminCopied := baseAdmin
	adminCopied.AdminCAFile = caACopy
	adminReused, err := adminFactory(&adminCopied)
	if err != nil || adminFirst != adminReused {
		t.Fatal("same admin CA content at another path did not reuse the cached client")
	}
	adminChanged := baseAdmin
	adminChanged.AdminCAFile = caB
	adminOther, err := adminFactory(&adminChanged)
	if err != nil || adminFirst == adminOther {
		t.Fatal("different admin CA fingerprints shared a cached client")
	}
	if err := os.WriteFile(caA, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s3Factory(&baseS3); err == nil {
		t.Fatal("invalidated S3 CA reused a cached client")
	}
	if _, err := adminFactory(&baseAdmin); err == nil {
		t.Fatal("invalidated admin CA reused a cached client")
	}
}

func TestS3CAWithCustomTransport(t *testing.T) {
	preserveEndpointCAState(t)
	t.Setenv("OPENSTOR_CLI_CA", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA", "")
	globalRootCAs = x509.NewCertPool()
	server := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	ca := writeTestCertFile(t, filepath.Join(t.TempDir(), "ca.pem"), server.Certificate())
	factory := newFactory()

	custom := &http.Transport{}
	if err := s3ListAttempt(factory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: ca, Transport: custom}); err != nil {
		t.Fatalf("compatible custom transport rejected CA: %v", err)
	}
	origPool := x509.NewCertPool()
	withTLS := &http.Transport{TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: origPool}}
	if err := s3ListAttempt(factory, Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: ca, Transport: withTLS}); err != nil {
		t.Fatalf("compatible custom TLS transport did not apply CA: %v", err)
	}
	if withTLS.TLSClientConfig.RootCAs != origPool {
		t.Fatal("caller custom TLS transport RootCAs pool was replaced")
	}
	for name, transport := range map[string]*http.Transport{
		"DialTLSContext": {DialTLSContext: func(context.Context, string, string) (net.Conn, error) {
			return nil, errors.New("custom dialer")
		}},
		"DialTLS": {DialTLS: func(string, string) (net.Conn, error) {
			return nil, errors.New("custom dialer")
		}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := factory(&Config{HostURL: server.URL, AccessKey: "access", SecretKey: "secret", Signature: "s3v4", CAFile: ca, Transport: transport})
			if err == nil || !strings.Contains(err.ToGoError().Error(), "custom TLS dialer") {
				t.Fatalf("incompatible custom transport was not rejected: %v", err)
			}
		})
	}
}

func requireSameCAFile(t *testing.T, gotPath, wantPath string) {
	t.Helper()
	if gotPath == "" || !filepath.IsAbs(gotPath) {
		t.Fatalf("expected persisted absolute CA path, got %q", gotPath)
	}
	gotInfo, err := os.Stat(gotPath)
	if err != nil {
		t.Fatalf("stat persisted CA %q: %v", gotPath, err)
	}
	wantInfo, err := os.Stat(wantPath)
	if err != nil {
		t.Fatalf("stat expected CA %q: %v", wantPath, err)
	}
	if !os.SameFile(gotInfo, wantInfo) {
		t.Fatalf("persisted CA path %q is not the expected CA file %q", gotPath, wantPath)
	}
}

func TestAliasSetCAPersistenceAndProbe(t *testing.T) {
	preserveEndpointCAState(t)
	t.Setenv("OPENSTOR_CLI_CA", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA", "")
	t.Setenv("OPENSTOR_CLI_CA_store", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA_store", "")
	t.Setenv("OPENSTOR_CLI_CA_other", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA_other", "")

	previousDir := openStorCLIConfigDir
	previousLoader := loadOpenStorCLIConfig
	previousFatal := term.Fatalln
	previousWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := os.Chdir(previousWD); err != nil {
			t.Errorf("defer restore working directory: %v", err)
		}
	}()
	t.Cleanup(func() {
		openStorCLIConfigDir = previousDir
		loadOpenStorCLIConfig = previousLoader
		term.Fatalln = previousFatal
		if err := os.Chdir(previousWD); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
		resetConfigCacheForTest()
	})
	term.Fatalln = func(data ...interface{}) { panic(fmt.Sprint(data...)) }

	s3Server := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	otherS3Server := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	adminServer := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	root := t.TempDir()
	work := filepath.Join(root, "work")
	otherWork := filepath.Join(root, "other")
	configDir := filepath.Join(root, "config")
	for _, dir := range []string{work, otherWork, configDir} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	s3CA := writeTestCertFile(t, filepath.Join(work, "s3-ca.pem"), s3Server.Certificate())
	otherS3CA := writeTestCertFile(t, filepath.Join(work, "other-s3-ca.pem"), otherS3Server.Certificate())
	adminCA := writeTestCertFile(t, filepath.Join(work, "admin-ca.pem"), adminServer.Certificate())
	emptyCA := filepath.Join(work, "empty.pem")
	if err := os.WriteFile(emptyCA, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(work); err != nil {
		t.Fatal(err)
	}

	runAliasSet := func(config string, args ...string) error {
		resetConfigCacheForTest()
		command := registerApp("openstor-cli")
		command.Writer, command.ErrWriter = io.Discard, io.Discard
		line := []string{"openstor-cli", "--config-dir", config, "alias", "set"}
		line = append(line, args...)
		return runCLICommand(context.Background(), command, line)
	}
	if err := runAliasSet(configDir,
		"--ca", "s3-ca.pem", "--admin-url", adminServer.URL, "--admin-ca", "admin-ca.pem",
		"store", s3Server.URL, "access", "secret123"); err != nil {
		t.Fatalf("alias set with CA and signature probe failed: %v", err)
	}
	if err := runAliasSet(configDir, "--ca", "other-s3-ca.pem", "other", otherS3Server.URL, "access", "secret123"); err != nil {
		t.Fatalf("second alias set with an independent CA failed: %v", err)
	}
	configPath := filepath.Join(configDir, "config.json")
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	var saved configV10
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	store := saved.Aliases["store"]
	requireSameCAFile(t, store.CAFile, s3CA)
	requireSameCAFile(t, store.AdminCAFile, adminCA)
	if store.API == "" || store.URL != s3Server.URL || store.AdminURL != adminServer.URL {
		t.Fatalf("alias set did not persist probed endpoint/API: %#v", store)
	}
	other := saved.Aliases["other"]
	requireSameCAFile(t, other.CAFile, otherS3CA)
	if other.URL != otherS3Server.URL || other.AdminCAFile != "" {
		t.Fatalf("second alias did not retain only its own S3 CA: %#v", other)
	}

	if err := os.Chdir(otherWork); err != nil {
		t.Fatal(err)
	}
	// A new CLI process has no command flag state from the alias invocation.
	globalCA, globalCASelected = "", false
	globalAdminCA, globalAdminCASelected = "", false
	resetConfigCacheForTest()
	loadOpenStorCLIConfig = loadOpenStorCLIConfigFactory()
	s3Client, clientErr := newClient("store")
	if clientErr != nil {
		t.Fatalf("persisted S3 CA was not usable from another directory: %v", clientErr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, err := s3Client.(*S3Client).api.ListBuckets(ctx); err != nil {
		t.Fatalf("persisted S3 CA failed after directory change: %v", err)
	}
	otherClient, otherErr := newClient("other")
	if otherErr != nil {
		t.Fatalf("second alias did not load its own persisted CA: %v", otherErr)
	}
	if _, err := otherClient.(*S3Client).api.ListBuckets(ctx); err != nil {
		t.Fatalf("second alias did not use only its own CA: %v", err)
	}
	adminClient, adminErr := newAdminClient("store")
	if adminErr != nil {
		t.Fatalf("persisted admin CA was not usable from another directory: %v", adminErr)
	}
	if _, err := adminClient.ServerInfo(ctx); err != nil {
		t.Fatalf("persisted admin CA failed after directory change: %v", err)
	}
	if err := os.Chdir(previousWD); err != nil {
		t.Fatalf("restore working directory before TempDir cleanup: %v", err)
	}

	for name, args := range map[string][]string{
		"invalid S3 CA":    {"--ca", "missing.pem", "bad", s3Server.URL, "access", "secret123"},
		"empty S3 CA":      {"--ca", "empty.pem", "bad-empty", s3Server.URL, "access", "secret123"},
		"empty flag CA":    {"--ca=", "bad-flag", s3Server.URL, "access", "secret123"},
		"invalid admin CA": {"--api", "s3v4", "--ca", "s3-ca.pem", "--admin-ca", "missing.pem", "bad-admin", s3Server.URL, "access", "secret123"},
	} {
		t.Run(name, func(t *testing.T) {
			before, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatal(err)
			}
			err = runAliasSet(configDir, args...)
			if err == nil {
				t.Fatal("invalid CA did not fail alias set")
			}
			after, err := os.ReadFile(configPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(before) != string(after) {
				t.Fatal("failed alias set modified the saved configuration")
			}
		})
	}
}

func TestAliasSetProbeUsesEnvCAAndFailsClosed(t *testing.T) {
	preserveEndpointCAState(t)
	t.Setenv("OPENSTOR_CLI_CA", "")
	t.Setenv("OPENSTOR_CLI_ADMIN_CA", "")
	t.Setenv("OPENSTOR_CLI_CA_envglobal", "")
	t.Setenv("OPENSTOR_CLI_CA_envalias", "")
	t.Setenv("OPENSTOR_CLI_CA_badenv", "")
	t.Setenv("OPENSTOR_CLI_CA_wrongenv", "")
	t.Setenv("OPENSTOR_CLI_CA_flagwins", "")

	previousDir := openStorCLIConfigDir
	previousLoader := loadOpenStorCLIConfig
	previousFatal := term.Fatalln
	t.Cleanup(func() {
		openStorCLIConfigDir = previousDir
		loadOpenStorCLIConfig = previousLoader
		term.Fatalln = previousFatal
		resetConfigCacheForTest()
	})
	term.Fatalln = func(data ...interface{}) { panic(fmt.Sprint(data...)) }

	s3Server := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	otherServer := newTestTLSServer(t, http.HandlerFunc(testEndpointHandler))
	root := t.TempDir()
	configDir := filepath.Join(root, "config")
	if err := os.MkdirAll(configDir, 0700); err != nil {
		t.Fatal(err)
	}
	s3CA := writeTestCertFile(t, filepath.Join(root, "s3-ca.pem"), s3Server.Certificate())
	otherCA := writeTestCertFile(t, filepath.Join(root, "other-ca.pem"), otherServer.Certificate())
	invalidCA := filepath.Join(root, "invalid.pem")
	if err := os.WriteFile(invalidCA, []byte("not-a-cert"), 0600); err != nil {
		t.Fatal(err)
	}
	missingCA := filepath.Join(root, "missing.pem")

	runAliasSet := func(args ...string) (runErr error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				runErr = fmt.Errorf("fatal: %v", recovered)
			}
		}()
		globalCA, globalCASelected = "", false
		globalAdminCA, globalAdminCASelected = "", false
		resetConfigCacheForTest()
		command := registerApp("openstor-cli")
		command.Writer, command.ErrWriter = io.Discard, io.Discard
		line := []string{"openstor-cli", "--config-dir", configDir, "alias", "set"}
		line = append(line, args...)
		return runCLICommand(context.Background(), command, line)
	}

	readSaved := func(t *testing.T) configV10 {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(configDir, "config.json"))
		if err != nil {
			t.Fatal(err)
		}
		var saved configV10
		if err := json.Unmarshal(raw, &saved); err != nil {
			t.Fatal(err)
		}
		return saved
	}

	t.Run("global env CA probes without persisting caFile", func(t *testing.T) {
		globalRootCAs = x509.NewCertPool()
		t.Setenv("OPENSTOR_CLI_CA", s3CA)
		if err := runAliasSet("envglobal", s3Server.URL, "access", "secret123"); err != nil {
			t.Fatalf("alias set with OPENSTOR_CLI_CA failed: %v", err)
		}
		saved := readSaved(t)
		got, ok := saved.Aliases["envglobal"]
		if !ok {
			t.Fatal("alias envglobal was not saved")
		}
		if got.CAFile != "" {
			t.Fatalf("env CA was persisted into config.json: %q", got.CAFile)
		}
		if got.API == "" {
			t.Fatalf("expected signature probe to populate API: %#v", got)
		}
	})

	t.Run("alias env CA probes without persisting caFile", func(t *testing.T) {
		globalRootCAs = x509.NewCertPool()
		t.Setenv("OPENSTOR_CLI_CA", otherCA)
		t.Setenv("OPENSTOR_CLI_CA_envalias", s3CA)
		if err := runAliasSet("envalias", s3Server.URL, "access", "secret123"); err != nil {
			t.Fatalf("alias set with OPENSTOR_CLI_CA_<alias> failed: %v", err)
		}
		saved := readSaved(t)
		got, ok := saved.Aliases["envalias"]
		if !ok {
			t.Fatal("alias envalias was not saved")
		}
		if got.CAFile != "" {
			t.Fatalf("alias env CA was persisted into config.json: %q", got.CAFile)
		}
	})

	t.Run("invalid or missing alias env CA fails closed without fallback to global roots", func(t *testing.T) {
		globalRootCAs = rootPoolFor(s3Server.Certificate())
		for name, badPath := range map[string]string{"missing": missingCA, "invalid": invalidCA} {
			t.Run(name, func(t *testing.T) {
				t.Setenv("OPENSTOR_CLI_CA", s3CA)
				t.Setenv("OPENSTOR_CLI_CA_badenv", badPath)
				if err := runAliasSet("badenv", s3Server.URL, "access", "secret123"); err == nil {
					t.Fatalf("alias set with %s OPENSTOR_CLI_CA_badenv unexpectedly succeeded", name)
				}
				saved := readSaved(t)
				if _, exists := saved.Aliases["badenv"]; exists {
					t.Fatalf("failed alias set saved alias badenv")
				}
			})
		}
	})

	t.Run("mismatched alias env CA fails closed without fallback to global roots", func(t *testing.T) {
		globalRootCAs = rootPoolFor(s3Server.Certificate())
		t.Setenv("OPENSTOR_CLI_CA", s3CA)
		t.Setenv("OPENSTOR_CLI_CA_wrongenv", otherCA)
		if err := runAliasSet("wrongenv", s3Server.URL, "access", "secret123"); err == nil {
			t.Fatal("alias set with mismatched OPENSTOR_CLI_CA_wrongenv fell back to global roots")
		}
		saved := readSaved(t)
		if _, exists := saved.Aliases["wrongenv"]; exists {
			t.Fatal("failed alias set saved alias wrongenv")
		}
	})

	t.Run("explicit --ca overrides invalid env CA and is persisted", func(t *testing.T) {
		globalRootCAs = x509.NewCertPool()
		t.Setenv("OPENSTOR_CLI_CA", invalidCA)
		t.Setenv("OPENSTOR_CLI_CA_flagwins", missingCA)
		if err := runAliasSet("--ca", s3CA, "flagwins", s3Server.URL, "access", "secret123"); err != nil {
			t.Fatalf("alias set with explicit --ca overriding invalid env failed: %v", err)
		}
		saved := readSaved(t)
		got, ok := saved.Aliases["flagwins"]
		if !ok {
			t.Fatal("alias flagwins was not saved")
		}
		requireSameCAFile(t, got.CAFile, s3CA)
	})
}

func TestEndpointCAHasNoConsoleSurface(t *testing.T) {
	for _, flag := range globalFlags {
		names := flag.Names()
		for _, name := range names {
			if strings.Contains(name, "console") || strings.Contains(name, "oidc") {
				t.Fatalf("global flags gained Console-specific option %q", name)
			}
		}
	}
	for _, command := range appCmds {
		if command.Name == "console" || command.Name == "dashboard" {
			t.Fatalf("app commands gained Console-specific command %q", command.Name)
		}
	}
}
