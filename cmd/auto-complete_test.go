/*
 * MinIO Client (C) 2020 MinIO, Inc.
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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestAutoCompletionCompletness(t *testing.T) {

	var checkCompletion func(cmd *cli.Command, cmdPath string) error

	checkCompletion = func(cmd *cli.Command, cmdPath string) error {
		if cmd.Commands != nil {
			for _, subCmd := range cmd.Commands {
				if cmd.Hidden {
					continue
				}
				err := checkCompletion(subCmd, cmdPath+"/"+subCmd.Name)
				if err != nil {
					return err
				}
			}
			return nil
		}
		_, ok := completeCmds[cmdPath]
		if !ok && !cmd.Hidden {
			return fmt.Errorf("Completion for `%s` not found", cmdPath)
		}
		return nil
	}

	for _, cmd := range appCmds {
		if cmd.Hidden {
			continue
		}
		err := checkCompletion(cmd, "/"+cmd.Name)
		if err != nil {
			t.Fatalf("Missing completion function: %v", err)
		}

	}
}

func TestAutoCompletionVisibilityAndAliases(t *testing.T) {
	root := cloneCommand(&cli.Command{
		Name: "oc",
		Commands: []*cli.Command{{
			Name: "admin",
			Flags: []cli.Flag{
				&cli.BoolFlag{Name: "hidden-option", Aliases: []string{"x"}, Hidden: true},
				&cli.StringFlag{Name: "visible-option"},
			},
			Commands: []*cli.Command{
				{Name: "visible", Aliases: []string{"short"}},
				{Name: "hidden-command", Hidden: true},
			},
		}},
	})
	configureCommandCompletion(root, "")
	visible := root.Command("admin")
	if visible == nil || visible.Command("visible") == nil {
		t.Fatal("visible command missing")
	}
	if visible.Command("hidden-command") != nil {
		// Hidden commands remain part of the command tree but must not be
		// suggested by completion.
		if !visible.Command("hidden-command").Hidden {
			t.Fatal("hidden command lost its hidden marker")
		}
	}
	for _, flag := range visible.Flags {
		visibleFlag, ok := flag.(interface{ IsVisible() bool })
		if !ok {
			t.Fatalf("flag %q does not report visibility", flag.Names()[0])
		}
		switch flag.Names()[0] {
		case "hidden-option":
			if visibleFlag.IsVisible() {
				t.Fatal("hidden flag marked visible")
			}
		case "visible-option":
			if !visibleFlag.IsVisible() {
				t.Fatal("visible flag marked hidden")
			}
		}
	}
}

func TestNativeShellCompletionScriptsAndPredictions(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		script, err := completionScript(shell, "openstor-cli")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(script, "openstor-cli") || !strings.Contains(script, "--generate-shell-completion") {
			t.Fatalf("unexpected %s completion script: %q", shell, script)
		}
	}
	if _, err := completionScript("unsupported", "openstor-cli"); err == nil {
		t.Fatal("unsupported shell accepted")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "file with space.txt")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	preds := predictFiles(filepath.Join(dir, "file"))
	if len(preds) != 1 || preds[0] != path {
		t.Fatalf("file prediction = %q, want %q", preds, path)
	}
}

func TestInstallCompletionForShell(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	already, err := installCompletionForShell("bash", "openstor-cli")
	if err != nil || already {
		t.Fatalf("first bash install: already=%v err=%v", already, err)
	}
	rc, err := os.ReadFile(filepath.Join(home, ".bashrc"))
	if err != nil || !strings.Contains(string(rc), "source <(openstor-cli completion bash)") {
		t.Fatalf("bashrc=%q err=%v", rc, err)
	}
	already, err = installCompletionForShell("bash", "openstor-cli")
	if err != nil || !already {
		t.Fatalf("second bash install: already=%v err=%v", already, err)
	}
	already, err = installCompletionForShell("fish", "openstor-cli")
	if err != nil || already {
		t.Fatalf("fish install: already=%v err=%v", already, err)
	}
	fishPath := filepath.Join(home, ".config", "fish", "completions", "openstor-cli.fish")
	if data, err := os.ReadFile(fishPath); err != nil || !strings.Contains(string(data), "openstor-cli") {
		t.Fatalf("fish completion=%q err=%v", data, err)
	}
}
