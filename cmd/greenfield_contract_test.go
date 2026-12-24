package cmd

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/openstor/openstor-cli/pkg/quick"
	"github.com/urfave/cli/v3"
)

func TestRemovedCommandsAndFlagsAreAbsent(t *testing.T) {
	root := registerApp("openstor-cli")
	find := func(parent *cli.Command, name string) *cli.Command {
		for _, command := range parent.Commands {
			if command.Name == name {
				return command
			}
		}
		return nil
	}
	for _, name := range []string{"sql", "update", "config", "subnet", "report", "health"} {
		if command := find(root, name); command != nil {
			t.Fatalf("removed top-level command %q is still registered", name)
		}
	}
	admin := find(root, "admin")
	if admin == nil {
		t.Fatal("admin command missing")
	}
	for _, name := range []string{"kms", "subnet", "report", "health", "heal", "obd"} {
		if command := find(admin, name); command != nil {
			t.Fatalf("removed admin command %q is still registered", name)
		}
	}
	alias := find(root, "alias")
	if alias == nil {
		t.Fatal("alias command missing")
	}
	if command := find(alias, "add"); command != nil {
		t.Fatal("removed alias add command is still registered")
	}
	mirror := find(root, "mirror")
	if mirror == nil {
		t.Fatal("mirror command missing")
	}
	for _, flag := range mirror.Flags {
		if strings.Split(flag.Names()[0], ",")[0] == "force" {
			t.Fatal("removed mirror force flag is still registered")
		}
	}
}

func TestQuickConfigPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "openstor-cli")
	previous := openStorCLIConfigDir
	openStorCLIConfigDir = dir
	t.Cleanup(func() { openStorCLIConfigDir = previous })
	if err := createOpenStorCLIConfigDir(); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm().Perm() != 0700 {
			t.Fatalf("configuration directory mode %o, want 0700", info.Mode().Perm())
		}
	}
	config := newConfigV10()
	config.Aliases["store"] = aliasConfigV10{URL: "http://localhost:9000", AccessKey: "access", SecretKey: "secret-key", API: "S3v4", Path: "auto"}
	path := filepath.Join(dir, "config.json")
	qc, err := quick.NewConfig(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := qc.Save(path); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("configuration file mode %o, want 0600", info.Mode().Perm())
		}
	}
}
