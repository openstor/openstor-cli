/*
 * MinIO Client (C) 2019 MinIO, Inc.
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
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/urfave/cli/v3"
)

type completionArgs struct {
	Last          string
	LastCompleted string
	Completed     []string
}

type completionPredictor func(completionArgs) []string

func predictOr(predictors ...completionPredictor) completionPredictor {
	return func(a completionArgs) []string {
		var out []string
		seen := make(map[string]bool)
		for _, predictor := range predictors {
			for _, value := range predictor(a) {
				if !seen[value] {
					seen[value] = true
					out = append(out, value)
				}
			}
		}
		sort.Strings(out)
		return out
	}
}

func predictFiles(last string) []string {
	dir, prefix := filepath.Split(last)
	searchDir := dir
	if searchDir == "" {
		searchDir = "."
	}
	entries, err := os.ReadDir(searchDir)
	if err != nil {
		return nil
	}
	var predictions []string
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		path := entry.Name()
		if dir != "" {
			path = filepath.Join(dir, entry.Name())
		}
		if entry.IsDir() {
			path += "/"
		}
		predictions = append(predictions, path)
	}
	return predictions
}

// fsComplete knows how to complete file/dir names by the given path
type fsComplete struct{}

// predictPathWithTilde completes an FS path which starts with a `~/`
func (fs fsComplete) predictPathWithTilde(a completionArgs) []string {
	homeDir, err := os.UserHomeDir()
	if err != nil || homeDir == "" {
		return nil
	}
	// Clean the home directory path
	homeDir = strings.TrimRight(homeDir, "/")

	// Replace the first occurrence of ~ with the real path and complete
	a.Last = strings.Replace(a.Last, "~", homeDir, 1)
	predictions := predictFiles(a.Last)

	// Restore ~ to avoid disturbing the completion user experience
	for i := range predictions {
		predictions[i] = strings.Replace(predictions[i], homeDir, "~", 1)
	}

	return predictions
}

func (fs fsComplete) Predict(a completionArgs) []string {
	if strings.HasPrefix(a.Last, "~/") {
		return fs.predictPathWithTilde(a)
	}
	return predictFiles(a.Last)
}

func completeAdminConfigKeys(aliasPath string, keyPrefix string) (prediction []string) {
	// Convert alias/bucket/incompl to alias/bucket/ to list its contents
	parentDirPath := filepath.Dir(aliasPath) + "/"
	clnt, err := newAdminClient(parentDirPath)
	if err != nil {
		return nil
	}

	h, e := clnt.HelpConfigKV(globalContext, "", "", false)
	if e != nil {
		return nil
	}

	for _, hkv := range h.KeysHelp {
		if strings.HasPrefix(hkv.Key, keyPrefix) {
			prediction = append(prediction, hkv.Key)
		}
	}

	return prediction
}

// Complete S3 path. If the prediction result is only one directory,
// then recursively scans it so the completion stays responsive.
func completeS3Path(s3Path string) (prediction []string) {

	// Convert alias/bucket/incompl to alias/bucket/ to list its contents
	parentDirPath := filepath.Dir(s3Path) + "/"
	clnt, err := newClient(parentDirPath)
	if err != nil {
		return nil
	}

	// Calculate alias from the path
	alias := splitStr(s3Path, "/", 3)[0]

	// List dirPath content and only pick elements that corresponds
	// to the path that we want to complete
	for content := range clnt.List(globalContext, ListOptions{Recursive: false, ShowDir: DirFirst}) {
		cmplS3Path := alias + getKey(content)
		if content.Type.IsDir() {
			if !strings.HasSuffix(cmplS3Path, "/") {
				cmplS3Path += "/"
			}
		}
		if strings.HasPrefix(cmplS3Path, s3Path) {
			prediction = append(prediction, cmplS3Path)
		}
	}

	// If completion found only one directory, recursively scan it.
	if len(prediction) == 1 && strings.HasSuffix(prediction[0], "/") {
		prediction = append(prediction, completeS3Path(prediction[0])...)
	}

	return
}

type adminConfigComplete struct{}

func (adm adminConfigComplete) Predict(a completionArgs) (prediction []string) {
	defer func() {
		sort.Strings(prediction)
	}()

	loadOpenStorCLIConfig = loadOpenStorCLIConfigFactory()
	conf, err := loadOpenStorCLIConfig()
	if err != nil {
		return
	}

	// We have already predicted the keys, we are done.
	if len(a.Completed) == 3 {
		return
	}

	arg := a.Last
	lastArg := a.LastCompleted
	if _, ok := conf.Aliases[filepath.Clean(a.LastCompleted)]; !ok {
		if strings.IndexByte(arg, '/') == -1 {
			// Only predict alias since '/' is not found
			for alias := range conf.Aliases {
				if strings.HasPrefix(alias, arg) {
					prediction = append(prediction, alias+"/")
				}
			}
		} else {
			prediction = completeAdminConfigKeys(arg, "")
		}
	} else {
		prediction = completeAdminConfigKeys(lastArg, arg)
	}
	return
}

// s3Complete knows how to complete an mc s3 path
type s3Complete struct {
	deepLevel int
}

func (s3 s3Complete) Predict(a completionArgs) (prediction []string) {
	defer func() {
		sort.Strings(prediction)
	}()

	loadOpenStorCLIConfig = loadOpenStorCLIConfigFactory()
	conf, err := loadOpenStorCLIConfig()
	if err != nil {
		return nil
	}

	arg := a.Last

	if strings.IndexByte(arg, '/') == -1 {
		// Only predict alias since '/' is not found
		for alias := range conf.Aliases {
			if strings.HasPrefix(alias, arg) {
				prediction = append(prediction, alias+"/")
			}
		}
		if len(prediction) == 1 && strings.HasSuffix(prediction[0], "/") {
			prediction = append(prediction, completeS3Path(prediction[0])...)
		}
	} else {
		// Complete S3 path until the specified path deep level
		if s3.deepLevel > 0 {
			if strings.Count(arg, "/") >= s3.deepLevel {
				return []string{arg}
			}
		}
		// Predict S3 path
		prediction = completeS3Path(arg)
	}

	return
}

// aliasComplete only completes aliases
type aliasComplete struct{}

func (al aliasComplete) Predict(a completionArgs) (prediction []string) {
	defer func() {
		sort.Strings(prediction)
	}()

	loadOpenStorCLIConfig = loadOpenStorCLIConfigFactory()
	conf, err := loadOpenStorCLIConfig()
	if err != nil {
		return nil
	}

	arg := a.Last
	for alias := range conf.Aliases {
		if strings.HasPrefix(alias, arg) {
			prediction = append(prediction, alias+"/")
		}
	}

	return
}

var adminConfigCompleter completionPredictor = adminConfigComplete{}.Predict
var s3Completer completionPredictor = s3Complete{}.Predict
var aliasCompleter completionPredictor = aliasComplete{}.Predict
var fsCompleter completionPredictor = fsComplete{}.Predict

// The list of all commands supported by mc with their mapping
// with their bash completer function
var completeCmds = map[string]completionPredictor{
	"/doctor": aliasCompleter,
	// S3 API level commands
	"/ls":     predictOr(s3Completer, fsCompleter),
	"/cp":     predictOr(s3Completer, fsCompleter),
	"/mv":     predictOr(s3Completer, fsCompleter),
	"/rm":     predictOr(s3Completer, fsCompleter),
	"/rb":     predictOr(completionPredictor(s3Complete{deepLevel: 2}.Predict), fsCompleter),
	"/cat":    predictOr(s3Completer, fsCompleter),
	"/head":   predictOr(s3Completer, fsCompleter),
	"/diff":   predictOr(s3Completer, fsCompleter),
	"/find":   predictOr(s3Completer, fsCompleter),
	"/mirror": predictOr(s3Completer, fsCompleter),
	"/pipe":   predictOr(s3Completer, fsCompleter),
	"/stat":   predictOr(s3Completer, fsCompleter),
	"/watch":  predictOr(s3Completer, fsCompleter),
	"/policy": predictOr(s3Completer, fsCompleter),
	"/tree":   predictOr(completionPredictor(s3Complete{deepLevel: 2}.Predict), fsCompleter),
	"/du":     predictOr(completionPredictor(s3Complete{deepLevel: 2}.Predict), fsCompleter),

	"/retention/set":   s3Completer,
	"/retention/clear": s3Completer,
	"/retention/info":  s3Completer,

	"/legalhold/set":   s3Completer,
	"/legalhold/clear": s3Completer,
	"/legalhold/info":  s3Completer,

	"/mb": aliasCompleter,

	"/event/add":    completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/event/list":   completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/event/remove": completionPredictor(s3Complete{deepLevel: 2}.Predict),

	"/encrypt/set":   completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/encrypt/info":  completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/encrypt/clear": completionPredictor(s3Complete{deepLevel: 2}.Predict),

	"/replicate/add":    completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/replicate/edit":   completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/replicate/ls":     completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/replicate/rm":     completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/replicate/export": completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/replicate/import": completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/replicate/status": completionPredictor(s3Complete{deepLevel: 2}.Predict),

	"/tag/list":   s3Completer,
	"/tag/remove": s3Completer,
	"/tag/set":    s3Completer,

	"/version/info":    completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/version/enable":  completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/version/suspend": completionPredictor(s3Complete{deepLevel: 2}.Predict),

	"/lock/compliance": s3Completer,
	"/lock/governance": s3Completer,
	"/lock/clear":      s3Completer,
	"/lock/info":       s3Completer,

	"/share/download": s3Completer,
	"/share/list":     nil,
	"/share/upload":   s3Completer,

	"/ilm/ls":     completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/ilm/add":    completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/ilm/edit":   completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/ilm/rm":     completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/ilm/export": completionPredictor(s3Complete{deepLevel: 2}.Predict),
	"/ilm/import": completionPredictor(s3Complete{deepLevel: 2}.Predict),

	"/undo": s3Completer,

	// Admin API commands MinIO only.

	"/admin/info": aliasCompleter,

	"/admin/config/get":     adminConfigCompleter,
	"/admin/config/set":     adminConfigCompleter,
	"/admin/config/reset":   adminConfigCompleter,
	"/admin/config/import":  aliasCompleter,
	"/admin/config/export":  aliasCompleter,
	"/admin/config/history": aliasCompleter,
	"/admin/config/restore": aliasCompleter,

	"/admin/trace":     aliasCompleter,
	"/admin/console":   aliasCompleter,
	"/admin/top/locks": aliasCompleter,

	"/admin/service/stop":    aliasCompleter,
	"/admin/service/restart": aliasCompleter,

	"/admin/prometheus/generate": aliasCompleter,

	"/admin/profile/start": aliasCompleter,
	"/admin/profile/stop":  aliasCompleter,

	"/admin/policy/info":   aliasCompleter,
	"/admin/policy/set":    aliasCompleter,
	"/admin/policy/unset":  aliasCompleter,
	"/admin/policy/update": aliasCompleter,
	"/admin/policy/add":    aliasCompleter,
	"/admin/policy/list":   aliasCompleter,
	"/admin/policy/remove": aliasCompleter,

	"/admin/user/add":     aliasCompleter,
	"/admin/user/disable": aliasCompleter,
	"/admin/user/enable":  aliasCompleter,
	"/admin/user/list":    aliasCompleter,
	"/admin/user/remove":  aliasCompleter,
	"/admin/user/info":    aliasCompleter,
	"/admin/user/policy":  aliasCompleter,

	"/admin/user/svcacct/add":     aliasCompleter,
	"/admin/user/svcacct/ls":      aliasCompleter,
	"/admin/user/svcacct/rm":      aliasCompleter,
	"/admin/user/svcacct/info":    aliasCompleter,
	"/admin/user/svcacct/set":     aliasCompleter,
	"/admin/user/svcacct/enable":  aliasCompleter,
	"/admin/user/svcacct/disable": aliasCompleter,

	"/admin/group/add":     aliasCompleter,
	"/admin/group/disable": aliasCompleter,
	"/admin/group/enable":  aliasCompleter,
	"/admin/group/list":    aliasCompleter,
	"/admin/group/remove":  aliasCompleter,
	"/admin/group/info":    aliasCompleter,

	"/admin/bucket/remote/add":       aliasCompleter,
	"/admin/bucket/remote/edit":      aliasCompleter,
	"/admin/bucket/remote/ls":        aliasCompleter,
	"/admin/bucket/remote/rm":        aliasCompleter,
	"/admin/bucket/remote/bandwidth": aliasCompleter,
	"/admin/bucket/quota":            aliasCompleter,

	"/alias/set":    nil,
	"/alias/list":   aliasCompleter,
	"/alias/remove": aliasCompleter,
}

func completeFlags(cmd *cli.Command, prefix string) []string {
	seen := make(map[string]bool)
	var flags []string
	lineage := cmd.Lineage()
	for _, scope := range lineage {
		for _, flag := range scope.Flags {
			if visible, ok := flag.(interface{ IsVisible() bool }); ok && !visible.IsVisible() {
				continue
			}
			for _, name := range flag.Names() {
				spelling := "--" + name
				if len(name) == 1 {
					spelling = "-" + name
				}
				if strings.HasPrefix(spelling, prefix) && !seen[spelling] {
					seen[spelling] = true
					flags = append(flags, spelling)
				}
			}
		}
	}
	sort.Strings(flags)
	return flags
}

func commandShellCompleteFor(path string, predictor completionPredictor) cli.ShellCompleteFunc {
	return func(ctx context.Context, cmd *cli.Command) {
		if cmd.Root().Metadata[commandNativeCompletionKey] != true {
			cli.DefaultCompleteWithFlags(ctx, cmd)
			return
		}
		args := cmd.Args().Slice()
		last := ""
		var completed []string
		if len(args) > 0 {
			last = args[len(args)-1]
			completed = args[:len(args)-1]
		}
		if strings.HasPrefix(last, "-") {
			for _, flag := range completeFlags(cmd, last) {
				fmt.Fprintln(cmd.Root().Writer, flag)
			}
			return
		}
		var predictions []string
		if predictor != nil {
			lastCompleted := ""
			if len(completed) > 0 {
				lastCompleted = completed[len(completed)-1]
			}
			predictions = predictor(completionArgs{Last: last, LastCompleted: lastCompleted, Completed: completed})
		}
		if len(predictions) > 0 {
			for _, prediction := range predictions {
				fmt.Fprintln(cmd.Root().Writer, prediction)
			}
			return
		}
		for _, child := range cmd.Commands {
			if child.Hidden {
				continue
			}
			for _, name := range child.Names() {
				fmt.Fprintln(cmd.Root().Writer, name)
			}
		}
	}
}

// configureCommandCompletion installs native shell completion handlers and
// OpenStor's path predictors on a freshly cloned command tree.
func configureCommandCompletion(cmd *cli.Command, parentPath string) {
	path := parentPath + "/" + cmd.Name
	cmd.ShellComplete = commandShellCompleteFor(path, completeCmds[path])
	for _, subCmd := range cmd.Commands {
		configureCommandCompletion(subCmd, path)
	}
}

const bashCompletionTemplate = `# OpenStor CLI bash completion.
_openstor_cli_complete() {
  local cur words line out
  COMPREPLY=()
  cur="${COMP_WORDS[COMP_CWORD]}"
  words=("${COMP_WORDS[@]:0:COMP_CWORD}")
  out=$("${words[@]}" "$cur" --generate-shell-completion 2>/dev/null)
  while IFS= read -r line; do
    [ -n "$line" ] && COMPREPLY+=("$line")
  done <<< "$out"
}
complete -o bashdefault -o default -F _openstor_cli_complete %[1]s
`

const zshCompletionTemplate = `#compdef %[1]s
compdef _%[2]s %[1]s

_%[2]s() {
  local -a args opts
  args=("${(@Q)words[1,CURRENT]}")
  opts=("${(@f)$("${args[@]}" --generate-shell-completion 2>/dev/null)}")
  if [[ "${opts[1]}" != "" ]]; then
    _describe 'values' opts
  else
    _files
  fi
}

if [ "$funcstack[1]" = "_%[2]s" ]; then
  _%[2]s
fi
`

const fishCompletionTemplate = `# OpenStor CLI fish completion.
function __%[2]s_perform_completion
  set -l args (commandline -opc)
  set -l lastArg (commandline -ct)
  set -l results ($args[1] $args[2..-1] $lastArg --generate-shell-completion 2> /dev/null)
  for line in $results
    if string match -q -- '*\:*' "$line"
      set -l parts (string split -m 1 ":" -- "$line")
      if test (count $parts) -eq 2
        printf "%%s	%%s
" "$parts[1]" "$parts[2]"
      else
        printf "%%s
" "$line"
      end
    else
      printf "%%s
" "$line"
    end
  end
end

complete -c %[1]s -e
complete -c %[1]s -f -a '(__%[2]s_perform_completion)'
`

func completionFunctionName(name string) string {
	var b strings.Builder
	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 || (b.String()[0] >= '0' && b.String()[0] <= '9') {
		return "openstor_cli"
	}
	return b.String()
}

func completionScript(shell, appName string) (string, error) {
	fn := completionFunctionName(appName)
	switch shell {
	case "bash":
		return fmt.Sprintf(bashCompletionTemplate, appName), nil
	case "zsh":
		return fmt.Sprintf(zshCompletionTemplate, appName, fn), nil
	case "fish":
		return fmt.Sprintf(fishCompletionTemplate, appName, fn), nil
	default:
		return "", fmt.Errorf("unsupported shell %q", shell)
	}
}

func configureCompletionScripts(appName string) func(*cli.Command) {
	return func(command *cli.Command) {
		for _, shellCommand := range command.Commands {
			shellName := shellCommand.Name
			switch shellName {
			case "bash", "zsh", "fish":
				shellCommand.Action = func(_ context.Context, ctx *cli.Command) error {
					script, err := completionScript(shellName, appName)
					if err != nil {
						return err
					}
					_, err = ctx.Root().Writer.Write([]byte(script))
					return err
				}
			}
		}
	}
}
