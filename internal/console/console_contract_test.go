package console

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestConsoleBaseHTMLIsEnglishAndUsesCanonicalIdentity(t *testing.T) {
	path := filepath.Join("web", "index.html")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	html := string(data)
	if regexp.MustCompile(`[\p{Han}]`).MatchString(strings.ReplaceAll(html, `<option value="zh">中文</option>`, "")) {
		t.Fatal("base index.html contains non-English text outside the language option")
	}
	for _, forbidden := range []string{"X-Otterio", "otterio", "OC ·", "OC Local", "restart OC", "oc-language-change", "sql", "SelectParameters", "SSE-KMS", "LDAP", "SUBNET"} {
		if strings.Contains(html, forbidden) {
			t.Fatalf("base index.html contains removed or legacy identity %q", forbidden)
		}
	}
	for _, removedPage := range []string{`id="replication"`, `id="ilm"`, `id="kms"`, `id="ldap"`, `id="sql"`, `id="subnet"`} {
		if strings.Contains(html, removedPage) {
			t.Fatalf("console HTML contains removed feature entry %s", removedPage)
		}
	}
}
