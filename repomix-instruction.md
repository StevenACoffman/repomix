This file is a merged representation of a subset of the codebase, containing files not matching ignore patterns, combined into a single document by repomix.
The content has been processed where long base64 strings have been truncated.

# File Summary

## Purpose
This file contains a packed representation of a subset of the repository's contents that is considered the most important context.
It is designed to be easily consumable by AI systems for analysis, code review,
or other automated processes.

## File Format
The content is organized as follows:
1. This summary section
2. Repository information
3. Directory structure
4. Repository files (if enabled)
5. Multiple file entries, each consisting of:
  a. A header with the file path (## File: path/to/file)
  b. The full contents of the file in a code block

## Usage Guidelines
- This file should be treated as read-only. Any changes should be made to the
  original repository files, not this packed version.
- When processing this file, use the file path to distinguish
  between different files in the repository.
- Be aware that this file may contain sensitive information. Handle it with
  the same level of security as you would the original repository.
- Pay special attention to the Repository Description. These contain important context and guidelines specific to this project.

## Notes
- Some files may have been excluded based on .gitignore rules and repomix's configuration
- Binary files are not included in this packed representation. Please refer to the Repository Structure section for a complete list of file paths, including binary files
- Files matching these patterns are excluded: summary_rules.md
- Files matching patterns in .gitignore are excluded
- Files matching default ignore patterns are excluded
- Long base64 data strings (e.g., data:image/png;base64,...) have been truncated to reduce token count
- Files are sorted by Git change count (files with more changes are at the bottom)

# User Provided Header
This repository contains the source code for the Go port of repomix.
repomix packs repository contents into a single AI-friendly file.

Key components:
- cmd/pack/pack.go     — flag parsing and exec wiring
- cmd/pack/output.go   — XML / Markdown / JSON / plain rendering
- cmd/pack/search.go   — file discovery, include/ignore filtering
- cmd/pack/ignore.go   — built-in default ignore patterns
- cmd/pack/security.go — secret detection patterns
- cmd/pack/git.go      — git change-frequency sorting

Refer to README.md for usage and configuration details.


# Directory Structure

```
├── .github/
│   └── workflows/
│       └── ci.yml
├── cmd/
│   ├── pack/
│   │   ├── collect.go
│   │   ├── config.go
│   │   ├── git.go
│   │   ├── glob.go
│   │   ├── ignore.go
│   │   ├── pack.go
│   │   ├── process.go
│   │   ├── search.go
│   │   └── types.go
│   ├── root/
│   │   └── root.go
│   ├── version/
│   │   └── version.go
│   └── cmd.go
├── .gitignore
├── .golangci.yml
├── LICENSE
├── go.mod
├── llms-install.md
├── main.go
└── repomix.config.json
```

# Files

## File: .github/workflows/ci.yml
```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
# When a new revision is pushed to a PR, cancel all in-progress CI runs for that
# PR. See https://docs.github.com/en/actions/using-jobs/using-concurrency
concurrency:
  group: ${{ github.workflow }}-${{ github.event.pull_request.number || github.ref }}
  cancel-in-progress: true
env:
  GOPRIVATE: "github.com/StevenACoffman"
  GOFLAGS: "-trimpath"
  GOLANGCI_LINT_VERSION: latest
jobs:
  ci:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
        with:
          persist-credentials: false
      - uses: actions/setup-go@v6
        with:
          go-version: 'stable'
          check-latest: true
          cache-dependency-path: "**/*.sum"
      - name: Build
        run: go build ./...

      - name: Vet
        run: go vet ./...

      - name: Test
        run: go test -race ./...

      - name: Lint
        uses: golangci/golangci-lint-action@v9.2.0
        with:
          version: ${{ env.GOLANGCI_LINT_VERSION }}
          args: --timeout 5m --issues-exit-code=0
          verify: false

      - name: Check go.mod and go.sum are tidy
        run: |
          go mod tidy
          git diff --exit-code go.mod go.sum
```

## File: .gitignore
```text
git push -u origin main
```

## File: .golangci.yml
```yaml
# All settings can be found here https://github.com/golangci/golangci-lint/blob/HEAD/.golangci.reference.yml
version: "2"
run:
  concurrency: 8
  modules-download-mode: readonly
  issues-exit-code: 1
  tests: true
  allow-parallel-runners: false
issues:
  # Maximum count of issues with the same text.
  # Set to 0 to disable.
  # Default: 3
  max-issues-per-linter: 0
  max-same-issues: 0
  new: false
formatters:
  exclusions:
    paths:
        - codegen/testserver/f...[base64].go
        - codegen/testserver/singlefile/resolver.go
        - codegen/testserver/u...[base64].go
        - generated
  enable:
    - golines
    - gofumpt
    - gci
  settings:
    gci:
      sections:
        - standard
        - default
        - prefix(github.com/StevenACoffman)
    golines:
      # Target maximum line length.
      # Default: 100
      max-len: 100
linters:
  default: none
  enable:
    - asasalint
    - asciicheck
    - bidichk
    - bodyclose
    - copyloopvar
    - dupl
    - dupword
    - durationcheck
    - errcheck
    - gocritic
    - govet
    - ineffassign
    - misspell
    - modernize
    - nakedret
    - nolintlint
    - perfsprint
    - reassign
    - revive
    - staticcheck
    - testableexamples
    - testifylint
    - unconvert
    - unparam
    - unused
    - usestdlibvars
    - usetesting
    - wastedassign
#    - prealloc # disabled because it is a huge pain
  settings:
    errcheck:
      exclude-functions:
        - (io.Writer).Write
        - (http.ResponseWriter).Write
        - (*bytes.Buffer).WriteByte
        - (*strings.Builder).WriteByte
        - (*strings.Builder).WriteString
        - io.Copy
        - io.WriteString
        - fmt.Fprintln
    gocritic:
      enabled-checks:
        - emptyStringTest
        - equalFold
        - httpNoBody
        - nilValReturn
        - paramTypeCombine
        - preferFprint
        - yodaStyleExpr
    govet:
      disable:
        - fieldalignment
        - shadow
        - unusedwrite
      enable-all: true
    modernize:
      disable:
        - any
    perfsprint:
      int-conversion: false
      err-error: false
      errorf: true
      sprintf1: false
      strconcat: false
    revive:
      enable-all-rules: false
      rules:
        - name: empty-lines
        - name: use-any
        # https://github.com/mgechev/revive/blob/HEAD/RULES_DESCRIPTIONS.md#struct-tag
        - name: struct-tag
          exclude: ["**/*_go124_test.go"]
        - name: blank-imports
        - name: context-as-argument
        - name: context-keys-type
        - name: error-return
        - name: error-naming
        - name: exported
          disabled: true
        - name: if-return
        - name: increment-decrement
        - name: var-declaration
        - name: package-comments
          disabled: true
        - name: range
        - name: receiver-naming
        - name: time-naming
        - name: unexported-return
        - name: indent-error-flow
        - name: errorf
        - name: superfluous-else
        - name: unused-parameter
          disabled: true
        - name: unreachable-code
        - name: redefines-builtin-id
    testifylint:
      disable-all: true
      enable:
        - blank-import
        - bool-compare
        - compares
        - empty
        - encoded-compare
        - error-is-as
        - error-nil
        - expected-actual
        - float-compare
        - go-require
        - len
        - negative-positive
        - nil-compare
        - require-error
        - useless-assert
  exclusions:
    generated: lax
    presets:
      - comments
      - common-false-positives
      - legacy
      - std-error-handling
    rules:
      - linters:
          - dupl
          - errcheck
        path: _test\.go
      - linters:
          - gocritic
        path: codegen/testserver/.*/resolver\.go
      - linters:
          - gocritic
        path: _examples/federation/products/graph/entity.resolvers.go
      # revive.use-any causes problems in some generated files
      - path: graphql/map.go
        text: 'use-any'
      - path: codegen/testserver/f...[base64].go
        text: 'use-any'
      - path: codegen/testserver/singlefile/resolver.go
        text: 'use-any'
      - linters:
          - staticcheck
        path: codegen/testserver/generated_test.go
        text: SA1019
      - linters:
          - staticcheck
        path: plugin/modelgen/models_test.go
        text: SA1019
    paths:
      - bin
      - third_party$
      - builtin$
      - examples$
      - generated$
```

## File: LICENSE
```text
MIT License

Copyright (c) 2026 Steve Coffman

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## File: cmd/cmd.go
```go
// Package cmd is the dispatcher; it routes CLI arguments to the matching command.
package cmd

// climax:name repomix
// climax:root-pkg root

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/peterbourgon/ff/v4"
	"github.com/peterbourgon/ff/v4/ffhelp"

	// climax:imports
	"github.com/StevenACoffman/repomix/cmd/pack"
	"github.com/StevenACoffman/repomix/cmd/root"
	"github.com/StevenACoffman/repomix/cmd/version"
)

// Run parses args and dispatches to the matching command.
// args must not include the executable name (pass os.Args[1:]).
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	r := root.New(stdout, stderr)
	version.New(r)
	pack.New(r)
	// register new commands here

	if err := r.Command.Parse(args); err != nil {
		fmt.Fprintf(stderr, "\n%s\n", ffhelp.Command(r.Command))
		return fmt.Errorf("parse: %w", err)
	}

	if err := r.Command.Run(ctx); err != nil {
		if !errors.Is(err, ff.ErrNoExec) {
			fmt.Fprintf(stderr, "\n%s\n", ffhelp.Command(r.Command.GetSelected()))
		}
		return err
	}

	return nil
}
```

## File: cmd/pack/collect.go
```go
package pack

import (
	"os"
	"path/filepath"
)

// collectFiles reads all files in filePaths (relative to rootDir),
// skipping binary files, unreadable files, and files exceeding maxBytes
// (0 means no limit).
func collectFiles(filePaths []string, rootDir string, maxBytes int64) []rawFile {
	var files []rawFile
	for _, rel := range filePaths {
		full := filepath.Join(rootDir, rel)

		if maxBytes > 0 {
			info, err := os.Stat(full)
			if err != nil || info.Size() > maxBytes {
				continue
			}
		}

		data, err := os.ReadFile(full)
		if err != nil {
			continue
		}
		if isBinary(data) {
			continue
		}
		files = append(files, rawFile{path: rel, content: string(data)})
	}
	return files
}

// isBinary reports whether data appears to be binary content.
// It checks the first 1 KB for bytes that are not acceptable text characters.
func isBinary(data []byte) bool {
	if len(data) > 1024 {
		data = data[:1024]
	}
	for _, b := range data {
		switch {
		case b == 7, b == 8, b == 9, b == 10, b == 12, b == 13, b == 27:
			// Accepted control characters (BEL BS HT LF FF CR ESC)
		case b >= 0x20 && b != 0x7F:
			// Printable ASCII and extended ASCII
		default:
			return true
		}
	}
	return false
}
```

## File: cmd/pack/config.go
```go
package pack

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// fileConfig mirrors the repomix.config.json schema.
type fileConfig struct {
	Output   fileConfigOutput   `json:"output"`
	Include  []string           `json:"include"`
	Ignore   fileConfigIgnore   `json:"ignore"`
	Security fileConfigSecurity `json:"security"`
	Input    fileConfigInput    `json:"input"`
}

type fileConfigOutput struct {
	FilePath            string        `json:"filePath"`
	Style               string        `json:"style"`
	FileSummary         *bool         `json:"fileSummary"`
	DirectoryStructure  *bool         `json:"directoryStructure"`
	Files               *bool         `json:"files"`
	RemoveEmptyLines    *bool         `json:"removeEmptyLines"`
	ShowLineNumbers     *bool         `json:"showLineNumbers"`
	TopFilesLength      *int          `json:"topFilesLength"`
	TruncateBase64      *bool         `json:"truncateBase64"`
	HeaderText          string        `json:"headerText"`
	InstructionFilePath string        `json:"instructionFilePath"`
	ParsableStyle       *bool         `json:"parsableStyle"`
	Git                 fileConfigGit `json:"git"`
}

type fileConfigGit struct {
	SortByChanges           *bool `json:"sortByChanges"`
	SortByChangesMaxCommits *int  `json:"sortByChangesMaxCommits"`
}

type fileConfigIgnore struct {
	CustomPatterns     []string `json:"customPatterns"`
	UseGitignore       *bool    `json:"useGitignore"`
	UseDotIgnore       *bool    `json:"useDotIgnore"`
	UseDefaultPatterns *bool    `json:"useDefaultPatterns"`
}

type fileConfigSecurity struct {
	EnableSecurityCheck *bool `json:"enableSecurityCheck"`
}

type fileConfigInput struct {
	MaxFileSize *float64 `json:"maxFileSize"`
}

// loadFileConfig reads and parses repomix.config.json from dir.
// Returns a zero-value fileConfig if the file is absent or unparseable.
func loadFileConfig(dir string) fileConfig {
	data, err := os.ReadFile(filepath.Join(dir, "repomix.config.json"))
	if err != nil {
		return fileConfig{}
	}
	var cfg fileConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fileConfig{}
	}
	return cfg
}

// boolOr returns *b if non-nil, else def.
func boolOr(b *bool, def bool) bool {
	if b != nil {
		return *b
	}
	return def
}

// intOr returns *i if non-nil, else def.
func intOr(i *int, def int) int {
	if i != nil {
		return *i
	}
	return def
}
```

## File: cmd/pack/git.go
```go
package pack

import (
	"bufio"
	"bytes"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// gitChangeCounts returns a map of relative file path → number of commits that
// touched it, by running git log in rootDir over up to maxCommits commits.
// Returns nil if git is unavailable or the directory is not a git repository.
func gitChangeCounts(rootDir string, maxCommits int) map[string]int {
	absDir, err := filepath.Abs(rootDir)
	if err != nil {
		return nil
	}

	cmd := exec.Command("git", "log",
		"--diff-filter=d",
		"--name-only",
		"--pretty=format:",
		"-n", strconv.Itoa(maxCommits),
	)
	cmd.Dir = absDir

	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	counts := make(map[string]int)
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" {
			counts[filepath.ToSlash(line)]++
		}
	}
	return counts
}

// sortByGitChanges reorders files ascending by change count so the most
// frequently changed files appear at the bottom of the output — where LLMs
// attend most in the context window. Files absent from git history sort first.
func sortByGitChanges(files []processedFile, counts map[string]int) []processedFile {
	if len(counts) == 0 {
		return files
	}
	sorted := make([]processedFile, len(files))
	copy(sorted, files)
	slices.SortStableFunc(sorted, func(a, b processedFile) int {
		ca, cb := counts[a.path], counts[b.path]
		if ca != cb {
			return ca - cb // ascending: fewer changes first, more changes last
		}
		if a.path < b.path {
			return -1
		}
		if a.path > b.path {
			return 1
		}
		return 0
	})
	return sorted
}
```

## File: cmd/pack/glob.go
```go
package pack

import (
	"path"
	"strings"
)

// matchGlob matches name against a gitignore-style glob pattern that may
// contain ** to match zero or more path components.
func matchGlob(pattern, name string) bool {
	patParts := strings.Split(pattern, "/")
	nameParts := strings.Split(name, "/")
	return matchParts(patParts, nameParts)
}

// matchParts recursively matches pattern segments against name segments.
func matchParts(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			pat = pat[1:]
			// ** matches zero or more name segments; try each split point.
			for i := 0; i <= len(name); i++ {
				if matchParts(pat, name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		ok, _ := path.Match(pat[0], name[0])
		if !ok {
			return false
		}
		pat, name = pat[1:], name[1:]
	}
	return len(name) == 0
}
```

## File: cmd/pack/ignore.go
```go
package pack

// defaultIgnorePatterns mirrors the TypeScript repomix defaultIgnore list.
var defaultIgnorePatterns = []string{
	// Version control
	".git/**",
	".hg/**",
	".hgignore",
	".svn/**",

	// Dependency directories
	"**/node_modules/**",
	"**/bower_components/**",
	"**/jspm_packages/**",
	"vendor/**",
	"**/.bundle/**",
	"**/.gradle/**",
	"target/**",

	// Logs
	"logs/**",
	"**/*.log",
	"**/npm-debug.log*",
	"**/yarn-debug.log*",
	"**/yarn-error.log*",

	// Runtime data
	"pids/**",
	"*.pid",
	"*.seed",
	"*.pid.lock",

	// Coverage
	"lib-cov/**",
	"coverage/**",
	".nyc_output/**",

	// Grunt intermediate storage
	".grunt/**",

	// node-waf configuration
	".lock-wscript",

	// Compiled binary addons
	"build/Release/**",

	// TypeScript v1 declaration files
	"typings/**",

	// Optional npm cache
	"**/.npm/**",

	// Cache directories
	".eslintcache",
	".rollup.cache/**",
	".webpack.cache/**",
	".parcel-cache/**",
	".sass-cache/**",
	"*.cache",

	// Optional REPL history
	".node_repl_history",

	// Output of 'npm pack'
	"*.tgz",

	// Yarn files
	"**/.yarn/**",
	"**/.yarn-integrity",

	// dotenv
	".env",

	// Next.js build output
	".next/**",

	// Nuxt.js build output
	".nuxt/**",

	// Vuepress build output
	".vuepress/dist/**",

	// Serverless directories
	".serverless/**",

	// FuseBox cache
	".fusebox/**",

	// DynamoDB Local files
	".dynamodb/**",

	// TypeScript output
	"dist/**",

	// OS generated files
	"**/.DS_Store",
	"**/Thumbs.db",

	// Editor directories and files
	".idea/**",
	".vscode/**",
	"**/*.swp",
	"**/*.swo",
	"**/*.swn",
	"**/*.bak",

	// Build outputs
	"build/**",
	"out/**",

	// Temporary files
	"tmp/**",
	"temp/**",

	// repomix output
	"**/repomix-output.*",
	"**/repopack-output.*",

	// Essential Node.js-related entries
	"**/package-lock.json",
	"**/yarn-error.log",
	"**/yarn.lock",
	"**/pnpm-lock.yaml",
	"**/bun.lockb",
	"**/bun.lock",

	// Essential Python-related entries
	"**/__pycache__/**",
	"**/*.py[cod]",
	"**/venv/**",
	"**/.venv/**",
	"**/.pytest_cache/**",
	"**/.mypy_cache/**",
	"**/.ipynb_checkpoints/**",
	"**/Pipfile.lock",
	"**/poetry.lock",
	"**/uv.lock",

	// Essential Rust-related entries
	"**/Cargo.lock",
	"**/Cargo.toml.orig",
	"**/target/**",
	"**/*.rs.bk",

	// Essential PHP-related entries
	"**/composer.lock",

	// Essential Ruby-related entries
	"**/Gemfile.lock",

	// Essential Go-related entries
	"**/go.sum",

	// Essential Elixir-related entries
	"**/mix.lock",

	// Essential Haskell-related entries
	"**/stack.yaml.lock",
	"**/cabal.project.freeze",
}
```

## File: cmd/pack/pack.go
```go
// Package pack implements the "pack" CLI command.
package pack

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/StevenACoffman/repomix/cmd/root"
	"github.com/peterbourgon/ff/v4"
)

// Config holds the configuration for the pack command.
type Config struct {
	*root.Config

	// flag values
	output               string
	include              string
	ignore               string
	style                string
	stdout               bool
	removeEmptyLines     bool
	showLineNumbers      bool
	noSecurityCheck      bool
	noDefaultPatterns    bool
	noGitignore          bool
	noDotIgnore          bool
	noFileSummary        bool
	noDirectoryStructure bool
	noFiles              bool
	topFilesLen          int // -1 means "not set by flag; use config file default"
	headerText           string
	instructionFilePath  string
	maxFileSizeMB        float64
	truncateBase64       bool
	parsableStyle        bool
	noGitSort            bool
	gitSortMaxCommits    int // -1 means "not set by flag; use config file default"
}

// New creates and registers the pack command with the given parent config.
func New(parent *root.Config) *Config {
	cfg := &Config{Config: parent}
	fset := ff.NewFlagSet("pack").SetParent(parent.Flags)

	fset.StringVar(
		&cfg.output,
		'o',
		"output",
		"",
		"output file path (default: repomix-output.<style>)",
	)
	fset.StringVar(
		&cfg.include,
		0,
		"include",
		"",
		"comma-separated glob patterns of files to include (default: all)",
	)
	fset.StringVar(&cfg.ignore, 'i', "ignore", "", "comma-separated extra ignore patterns")
	fset.StringVar(
		&cfg.style,
		0,
		"style",
		"",
		"output style: xml | markdown | json | plain (default: xml)",
	)
	fset.BoolVar(&cfg.stdout, 0, "stdout", "write output to stdout instead of a file")
	fset.BoolVar(
		&cfg.removeEmptyLines,
		0,
		"remove-empty-lines",
		"remove empty lines from file contents",
	)
	fset.BoolVar(
		&cfg.showLineNumbers,
		0,
		"output-show-line-numbers",
		"add line numbers to file contents",
	)
	fset.BoolVar(&cfg.noSecurityCheck, 0, "no-security-check", "disable security checking")
	fset.BoolVar(
		&cfg.noDefaultPatterns,
		0,
		"no-default-patterns",
		"disable built-in ignore patterns",
	)
	fset.BoolVar(&cfg.noGitignore, 0, "no-gitignore", "do not read .gitignore files")
	fset.BoolVar(&cfg.noDotIgnore, 0, "no-dot-ignore", "do not read .ignore files")
	fset.BoolVar(&cfg.noFileSummary, 0, "no-file-summary", "omit the file summary section")
	fset.BoolVar(
		&cfg.noDirectoryStructure,
		0,
		"no-directory-structure",
		"omit the directory structure section",
	)
	fset.BoolVar(&cfg.noFiles, 0, "no-files", "omit file contents (structure and stats only)")
	fset.IntVar(
		&cfg.topFilesLen,
		0,
		"top-files-len",
		-1,
		"number of top files to show in statistics (default: 5, 0 to disable)",
	)
	fset.StringVar(
		&cfg.headerText,
		0,
		"header-text",
		"",
		"custom text to include in the output header",
	)
	fset.StringVar(
		&cfg.instructionFilePath,
		0,
		"instruction-file-path",
		"",
		"path to file containing custom instructions to append to output",
	)
	fset.Float64Var(
		&cfg.maxFileSizeMB,
		0,
		"max-file-size",
		0,
		"skip files larger than this size in MB (0 = no limit)",
	)
	fset.BoolVar(
		&cfg.truncateBase64,
		0,
		"truncate-base64",
		"truncate long base64-encoded strings to reduce output size",
	)
	fset.BoolVar(
		&cfg.parsableStyle,
		0,
		"parsable-style",
		"escape special XML/HTML characters for valid parseable output",
	)
	fset.BoolVar(
		&cfg.noGitSort,
		0,
		"no-git-sort-by-changes",
		"disable sorting files by git change frequency",
	)
	fset.IntVar(
		&cfg.gitSortMaxCommits,
		0,
		"git-sort-max-commits",
		-1,
		"maximum commits to consider for git change sorting (default: 100)",
	)

	cmd := &ff.Command{
		Name:      "pack",
		Usage:     "repomix pack [FLAGS] [directory ...]",
		ShortHelp: "pack a repository into a single AI-friendly file",
		LongHelp: `Pack the contents of one or more code repositories into a single file
suitable for use as context with large language models.

By default the current directory is packed and the result is written to
repomix-output.xml (or .json / .md / .txt depending on --style).
Settings in repomix.config.json in the target directory are applied first
and can be overridden by flags.`,
		Flags: fset,
		Exec:  cfg.exec,
	}
	parent.Command.Subcommands = append(parent.Command.Subcommands, cmd)
	return cfg
}

func (cfg *Config) exec(_ context.Context, args []string) error {
	dirs := args
	if len(dirs) == 0 {
		dirs = []string{"."}
	}

	// Load config file from first directory.
	absFirst, err := filepath.Abs(dirs[0])
	if err != nil {
		return fmt.Errorf("resolve directory %q: %w", dirs[0], err)
	}
	fileCfg := loadFileConfig(absFirst)

	// Resolve style: flag > config file > default "xml".
	styleStr := cfg.style
	if styleStr == "" {
		styleStr = fileCfg.Output.Style
	}
	if styleStr == "" {
		styleStr = "xml"
	}
	style := outputStyle(strings.ToLower(styleStr))
	switch style {
	case stylePlain, styleXML, styleMarkdown, styleJSON:
		// ok
	default:
		return fmt.Errorf("unknown style %q: must be xml, markdown, json, or plain", styleStr)
	}

	// Resolve output file path: flag > config file > default by style.
	outputFile := cfg.output
	if outputFile == "" {
		outputFile = fileCfg.Output.FilePath
	}
	if outputFile == "" && !cfg.stdout {
		switch style {
		case stylePlain:
			outputFile = "repomix-output.txt"
		case styleMarkdown:
			outputFile = "repomix-output.md"
		case styleJSON:
			outputFile = "repomix-output.json"
		default:
			outputFile = "repomix-output.xml"
		}
	}

	var maxBytes int64
	if cfg.maxFileSizeMB > 0 {
		maxBytes = int64(cfg.maxFileSizeMB * 1024 * 1024)
	} else if fileCfg.Input.MaxFileSize != nil {
		maxBytes = int64(*fileCfg.Input.MaxFileSize)
	}

	topFilesLen := cfg.topFilesLen
	if topFilesLen == -1 {
		topFilesLen = intOr(fileCfg.Output.TopFilesLength, 5)
	}

	headerText := cfg.headerText
	if headerText == "" {
		headerText = fileCfg.Output.HeaderText
	}

	instructionFilePath := cfg.instructionFilePath
	if instructionFilePath == "" {
		instructionFilePath = fileCfg.Output.InstructionFilePath
	}

	oCfg := outputCfg{
		filePath:         outputFile,
		style:            style,
		removeEmptyLines: cfg.removeEmptyLines || boolOr(fileCfg.Output.RemoveEmptyLines, false),
		showLineNumbers:  cfg.showLineNumbers || boolOr(fileCfg.Output.ShowLineNumbers, false),
		stdout:           cfg.stdout,
		directoryStructure: !cfg.noDirectoryStructure &&
			boolOr(fileCfg.Output.DirectoryStructure, true),
		fileSummary:         !cfg.noFileSummary && boolOr(fileCfg.Output.FileSummary, true),
		files:               !cfg.noFiles && boolOr(fileCfg.Output.Files, true),
		headerText:          headerText,
		instructionFilePath: instructionFilePath,
		topFilesLen:         topFilesLen,
		maxFileSizeBytes:    maxBytes,
		truncateBase64:      cfg.truncateBase64 || boolOr(fileCfg.Output.TruncateBase64, false),
		parsableStyle:       cfg.parsableStyle || boolOr(fileCfg.Output.ParsableStyle, false),
	}

	include := append(splitComma(cfg.include), fileCfg.Include...)

	iCfg := ignoreCfg{
		customPatterns:   append(splitComma(cfg.ignore), fileCfg.Ignore.CustomPatterns...),
		useGitignore:     !cfg.noGitignore && boolOr(fileCfg.Ignore.UseGitignore, true),
		useDotIgnore:     !cfg.noDotIgnore && boolOr(fileCfg.Ignore.UseDotIgnore, true),
		useDefaultIgnore: !cfg.noDefaultPatterns && boolOr(fileCfg.Ignore.UseDefaultPatterns, true),
	}

	sCfg := securityCfg{
		enabled: !cfg.noSecurityCheck && boolOr(fileCfg.Security.EnableSecurityCheck, true),
	}

	gitSortMaxCommits := cfg.gitSortMaxCommits
	if gitSortMaxCommits == -1 {
		gitSortMaxCommits = intOr(fileCfg.Output.Git.SortByChangesMaxCommits, 100)
	}
	gitSort := !cfg.noGitSort && boolOr(fileCfg.Output.Git.SortByChanges, true)
	gCfg := gitCfg{
		sortByChanges:    gitSort,
		sortByChangesMax: gitSortMaxCommits,
	}

	result, err := runPack(dirs, include, oCfg, iCfg, sCfg, gCfg)
	if err != nil {
		return err
	}

	if oCfg.stdout {
		_, _ = fmt.Fprint(cfg.Stdout, result.outputContent)
		return nil
	}

	outPath := outputFile
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(absFirst, outputFile)
	}

	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(outPath, []byte(result.outputContent), 0o644); err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	_, _ = fmt.Fprintf(cfg.Stderr, "packed %d files (%d chars) → %s\n",
		result.totalFiles, result.totalChars, outPath)

	if len(result.suspiciousFiles) > 0 {
		_, _ = fmt.Fprintf(
			cfg.Stderr,
			"\nwarning: %d file(s) flagged by security check and excluded:\n",
			len(result.suspiciousFiles),
		)
		for _, sf := range result.suspiciousFiles {
			_, _ = fmt.Fprintf(cfg.Stderr, "  %s\n", sf.path)
			for _, msg := range sf.messages {
				_, _ = fmt.Fprintf(cfg.Stderr, "    • %s\n", msg)
			}
		}
	}

	return nil
}

// runPack is the pure core of the pack operation.
func runPack(
	dirs, include []string,
	oCfg outputCfg,
	iCfg ignoreCfg,
	sCfg securityCfg,
	gCfg gitCfg,
) (packResult, error) {
	var allRaw []rawFile

	for _, dir := range dirs {
		absDir, err := filepath.Abs(dir)
		if err != nil {
			return packResult{}, fmt.Errorf("resolve directory %q: %w", dir, err)
		}

		paths := searchFiles(absDir, include, iCfg)
		raw := collectFiles(paths, absDir, oCfg.maxFileSizeBytes)

		// For multi-dir, prefix paths with the directory basename.
		if len(dirs) > 1 {
			base := filepath.Base(absDir)
			for i := range raw {
				raw[i].path = base + "/" + raw[i].path
			}
		}
		allRaw = append(allRaw, raw...)
	}

	if len(allRaw) == 0 {
		return packResult{}, fmt.Errorf("no files found in %s", strings.Join(dirs, ", "))
	}

	var suspicious []suspiciousFile
	if sCfg.enabled {
		suspicious = checkFiles(allRaw)
		if len(suspicious) > 0 {
			excluded := make(map[string]bool, len(suspicious))
			for _, sf := range suspicious {
				excluded[sf.path] = true
			}
			filtered := make([]rawFile, 0, len(allRaw)-len(suspicious))
			for _, f := range allRaw {
				if !excluded[f.path] {
					filtered = append(filtered, f)
				}
			}
			allRaw = filtered
		}
	}

	processed := processFiles(allRaw, oCfg)

	// Sort by git change frequency.
	if gCfg.sortByChanges && len(dirs) == 1 {
		if counts := gitChangeCounts(dirs[0], gCfg.sortByChangesMax); len(counts) > 0 {
			processed = sortByGitChanges(processed, counts)
		}
	}

	// Load instruction file if specified.
	instruction := ""
	if oCfg.instructionFilePath != "" {
		data, err := os.ReadFile(oCfg.instructionFilePath)
		if err != nil {
			return packResult{}, fmt.Errorf(
				"read instruction file %q: %w",
				oCfg.instructionFilePath,
				err,
			)
		}
		instruction = strings.TrimSpace(string(data))
	}

	charCounts := make(map[string]int, len(processed))
	totalChars := 0
	for _, f := range processed {
		n := len(f.content)
		charCounts[f.path] = n
		totalChars += n
	}

	info := contentInfo{
		isEntireCodebase:  len(include) == 0 && len(iCfg.customPatterns) == 0,
		includePatterns:   include,
		ignorePatterns:    iCfg.customPatterns,
		useGitignore:      iCfg.useGitignore,
		useDefaultIgnore:  iCfg.useDefaultIgnore,
		emptyLinesRemoved: oCfg.removeEmptyLines,
		showLineNumbers:   oCfg.showLineNumbers,
		parsableStyle:     oCfg.parsableStyle,
		truncatedBase64:   oCfg.truncateBase64,
		securityEnabled:   sCfg.enabled,
		gitSort:           gCfg.sortByChanges,
		outputStyle:       oCfg.style,
	}

	output := generateOutput(processed, oCfg, info, instruction)

	return packResult{
		totalFiles:      len(processed),
		totalChars:      totalChars,
		suspiciousFiles: suspicious,
		outputContent:   output,
	}, nil
}

// splitComma splits a comma-separated string into trimmed, non-empty parts.
func splitComma(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := parts[:0]
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
```

## File: cmd/pack/process.go
```go
package pack

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// base64Pattern matches long base64-encoded data strings (e.g. embedded images).
var base64Pattern = regexp.MustCompile(`([A-Za-z0-9+/]{40,}={0,2})`)

// processFiles applies content transformations to each raw file.
func processFiles(raw []rawFile, cfg outputCfg) []processedFile {
	out := make([]processedFile, 0, len(raw))
	for _, f := range raw {
		out = append(out, processedFile{
			path:    f.path,
			content: processContent(f.content, cfg),
		})
	}
	return out
}

// processContent applies all configured transformations to file content.
func processContent(content string, cfg outputCfg) string {
	if cfg.truncateBase64 {
		content = base64Pattern.ReplaceAllStringFunc(content, func(s string) string {
			decoded, err := base64.StdEncoding.DecodeString(s)
			if err != nil || len(decoded) < 20 {
				return s
			}
			return s[:20] + "...[base64]"
		})
	}

	lines := strings.Split(content, "\n")

	if cfg.removeEmptyLines {
		filtered := lines[:0]
		for _, line := range lines {
			if strings.TrimSpace(line) != "" {
				filtered = append(filtered, line)
			}
		}
		lines = filtered
	}

	// Strip leading/trailing whitespace from entire content.
	content = strings.TrimSpace(strings.Join(lines, "\n"))

	if cfg.showLineNumbers {
		numbered := strings.Split(content, "\n")
		width := len(strconv.Itoa(len(numbered)))
		for i, line := range numbered {
			numbered[i] = fmt.Sprintf("%*d: %s", width, i+1, line)
		}
		content = strings.Join(numbered, "\n")
	}

	return content
}
```

## File: cmd/pack/search.go
```go
package pack

import (
	"bufio"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// getIgnorePatterns assembles all ignore patterns from configured sources.
func getIgnorePatterns(rootDir string, cfg ignoreCfg) []string {
	var patterns []string

	if cfg.useDefaultIgnore {
		patterns = append(patterns, defaultIgnorePatterns...)
	}

	// .repomixignore
	if p := readPatternFile(filepath.Join(rootDir, ".repomixignore")); len(p) > 0 {
		patterns = append(patterns, p...)
	}

	// .ignore
	if cfg.useDotIgnore {
		if p := readPatternFile(filepath.Join(rootDir, ".ignore")); len(p) > 0 {
			patterns = append(patterns, p...)
		}
	}

	// .gitignore
	if cfg.useGitignore {
		if p := readPatternFile(filepath.Join(rootDir, ".gitignore")); len(p) > 0 {
			patterns = append(patterns, p...)
		}
	}

	patterns = append(patterns, cfg.customPatterns...)
	return patterns
}

// readPatternFile reads ignore patterns from a file, skipping blanks and comments.
func readPatternFile(name string) []string {
	f, err := os.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()

	var patterns []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			patterns = append(patterns, line)
		}
	}
	return patterns
}

// shouldIgnorePath reports whether relPath (slash-separated) should be ignored.
// Patterns without a slash match against individual path components (filename-only).
// Patterns with a slash (or ** wildcards) match against the full path using
// double-star glob semantics.
func shouldIgnorePath(relPath string, patterns []string) bool {
	relPath = filepath.ToSlash(strings.TrimPrefix(relPath, "./"))
	parts := strings.Split(relPath, "/")

	for _, pat := range patterns {
		pat = strings.TrimSpace(filepath.ToSlash(pat))
		if pat == "" {
			continue
		}

		trimmed := strings.TrimSuffix(pat, "/")
		hasSlash := strings.Contains(trimmed, "/")

		if !hasSlash {
			// Filename-only pattern: match against each path component.
			for _, part := range parts {
				if ok, _ := path.Match(trimmed, part); ok {
					return true
				}
			}
		} else {
			// Full-path pattern with double-star support.
			if matchGlob(trimmed, relPath) {
				return true
			}
			// Directory trailing-slash patterns also match path prefixes.
			if strings.HasSuffix(pat, "/") {
				for i := range parts {
					prefix := strings.Join(parts[:i+1], "/")
					if matchGlob(trimmed, prefix) {
						return true
					}
				}
			}
		}
	}
	return false
}

// searchFiles walks rootDir collecting files that match include patterns and
// are not excluded by ignore patterns. It also reads per-directory .gitignore
// files when cfg.useGitignore is true. The returned paths are sorted for
// deterministic output.
func searchFiles(rootDir string, include []string, cfg ignoreCfg) []string {
	rootPatterns := getIgnorePatterns(rootDir, cfg)
	rootAbs, _ := filepath.Abs(rootDir)

	var filePaths []string

	var walk func(dir string, patterns []string)
	walk = func(dir string, patterns []string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}

		// Load a local .gitignore inside this subdirectory (not the root one,
		// which was already read by getIgnorePatterns).
		localPatterns := patterns
		if cfg.useGitignore {
			absDir, _ := filepath.Abs(dir)
			if absDir != rootAbs {
				if extra := readPatternFile(filepath.Join(dir, ".gitignore")); len(extra) > 0 {
					localPatterns = append(append([]string{}, patterns...), extra...)
				}
			}
		}

		for _, e := range entries {
			fullPath := filepath.Join(dir, e.Name())
			abs, _ := filepath.Abs(fullPath)
			rel, _ := filepath.Rel(rootAbs, abs)
			rel = filepath.ToSlash(rel)

			if shouldIgnorePath(rel, localPatterns) {
				continue
			}

			if e.IsDir() {
				walk(fullPath, localPatterns)
			} else {
				filePaths = append(filePaths, rel)
			}
		}
	}

	walk(rootAbs, rootPatterns)

	// Apply include filters.
	var final []string
	seen := make(map[string]bool, len(filePaths))
	for _, p := range filePaths {
		if !seen[p] && matchesIncludes(p, include) {
			seen[p] = true
			final = append(final, p)
		}
	}

	slices.Sort(final)
	return final
}

// matchesIncludes returns true when include is empty (no filter) or when p
// matches at least one of the include glob patterns. Supports ** via matchGlob.
func matchesIncludes(p string, include []string) bool {
	if len(include) == 0 {
		return true
	}
	for _, pat := range include {
		pat = filepath.ToSlash(pat)
		if p == pat {
			return true
		}
		if matchGlob(pat, p) {
			return true
		}
		// Directory prefix match: "src/" or "src"
		dirPat := strings.TrimSuffix(pat, "/")
		if strings.HasPrefix(p, dirPat+"/") {
			return true
		}
	}
	return false
}
```

## File: cmd/pack/types.go
```go
package pack

// outputStyle is the output format for the packed repository.
type outputStyle string

const (
	stylePlain    outputStyle = "plain"
	styleXML      outputStyle = "xml"
	styleMarkdown outputStyle = "markdown"
	styleJSON     outputStyle = "json"
)

type outputCfg struct {
	filePath            string
	style               outputStyle
	removeEmptyLines    bool
	showLineNumbers     bool
	stdout              bool
	directoryStructure  bool
	fileSummary         bool
	files               bool
	headerText          string
	instructionFilePath string
	topFilesLen         int
	maxFileSizeBytes    int64
	truncateBase64      bool
	parsableStyle       bool
}

type securityCfg struct {
	enabled bool
}

type gitCfg struct {
	sortByChanges    bool
	sortByChangesMax int
}

type ignoreCfg struct {
	customPatterns   []string
	useGitignore     bool
	useDotIgnore     bool
	useDefaultIgnore bool
}

// rawFile is a file as read from disk.
type rawFile struct {
	path    string
	content string
}

// processedFile is a file after content processing.
type processedFile struct {
	path    string
	content string
}

// suspiciousFile records security findings for a file.
type suspiciousFile struct {
	path     string
	messages []string
}

// packResult holds the result of a pack operation.
type packResult struct {
	totalFiles      int
	totalChars      int
	suspiciousFiles []suspiciousFile
	outputContent   string
}

// dirTree represents a directory tree where nil values are file leaves.
type dirTree map[string]dirTree

// contentInfo captures the analysis of what was selected and how it was
// processed; used to generate dynamic header/summary text.
type contentInfo struct {
	isEntireCodebase  bool
	includePatterns   []string
	ignorePatterns    []string
	useGitignore      bool
	useDefaultIgnore  bool
	emptyLinesRemoved bool
	showLineNumbers   bool
	parsableStyle     bool
	truncatedBase64   bool
	securityEnabled   bool
	gitSort           bool
	outputStyle       outputStyle
}
```

## File: cmd/root/root.go
```go
// Package root defines the root configuration for the CLI.
package root

import (
	"io"

	"github.com/peterbourgon/ff/v4"
)

// Config holds shared I/O writers and the root ff.Command.
// All subcommand configs embed *Config to inherit these.
type Config struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Flags   *ff.FlagSet
	Command *ff.Command
}

// New returns a new root Config with the given I/O writers.
func New(stdout, stderr io.Writer) *Config {
	var cfg Config
	cfg.Stdout = stdout
	cfg.Stderr = stderr
	// No shared flags — cfg.Flags is nil; ff provides --help automatically.
	// To add shared flags, uncomment and bind before constructing the command:
	// cfg.Flags = ff.NewFlagSet("repomix")
	// cfg.Flags.BoolVar(&cfg.MyFlag, 0, "my-flag", "", "description")
	cfg.Command = &ff.Command{
		Name:      "repomix",
		Usage:     "repomix <SUBCOMMAND> ...",
		ShortHelp: "pack a code repository into a single AI-friendly file",
	}
	return &cfg
}
```

## File: cmd/version/version.go
```go
// Package version implements the "version" CLI command.
package version

import (
	"context"
	"fmt"

	"github.com/peterbourgon/ff/v4"

	"github.com/StevenACoffman/repomix/cmd/root"
)

// Version is the application version string.
// Override at build time: go build -ldflags "-X 'github.com/StevenACoffman/repomix/cmd/version.Version=1.2.3'"
var Version = "dev"

// Config holds the configuration for the version command.
type Config struct {
	*root.Config
}

// New creates and registers the version command with the given parent config.
func New(parent *root.Config) *Config {
	var cfg Config
	cfg.Config = parent
	fset := ff.NewFlagSet("version").SetParent(parent.Flags)
	cmd := &ff.Command{
		Name:      "version",
		Usage:     "repomix version",
		ShortHelp: "print version information",
		LongHelp:  "Prints version information for the application.",
		Flags:     fset,
		Exec:      cfg.exec,
	}
	parent.Command.Subcommands = append(parent.Command.Subcommands, cmd)
	return &cfg
}

func (cfg *Config) exec(_ context.Context, _ []string) error {
	_, _ = fmt.Fprintln(cfg.Stdout, "version "+Version)
	return nil
}
```

## File: go.mod
```text
module github.com/StevenACoffman/repomix

go 1.23.6

require github.com/peterbourgon/ff/v4 v4.0.0-beta.1
```

## File: llms-install.md
````markdown
# Repomix MCP Server Installation Guide

This guide is specifically designed for AI agents like Cline to install and configure the Repomix MCP server for use with LLM applications like Claude Desktop, Cursor, Roo Code, and Cline.

## Overview

Repomix MCP server is a powerful tool that packages local or remote codebases into AI-friendly formats. It allows AI assistants to analyze code efficiently without manual file preparation, optimizing token usage and providing consistent output.

## Prerequisites

Before installation, you need:

1. Node.js 20.0.0 or higher
2. npm (Node Package Manager)

## Installation and Configuration

### Configure MCP Settings

Add the Repomix MCP server configuration to your MCP settings file based on your LLM client:

#### Configuration File Locations

- Cline (VS Code Extension): `~/Library/Application Support/Code/User/globalStorage/saoudrizwan.claude-dev/settings/cline_mcp_settings.json`
- Roo Code (VS Code Extension): `~/Library/Application Support/Code/User/gl...[base64].roo-cline/settings/cline_mcp_settings.json`
- Claude Desktop: `~/Library/Application Support/Claude/claude_desktop_config.json`
- Cursor: `[project root]/.cursor/mcp.json`

Add this configuration to your chosen client's settings file:

```json
{
  "mcpServers": {
    "repomix": {
      "command": "npx",
      "args": [
        "-y",
        "repomix",
        "--mcp"
      ],
      "disabled": false,
      "autoApprove": []
    }
  }
}
```

This configuration uses `npx` to run Repomix directly without requiring a global installation.

## Available MCP Tools

Once configured, you'll have access to these Repomix tools:

### 1. pack_codebase

This tool packages a local code directory into a consolidated XML file for AI analysis. It analyzes the codebase structure, extracts relevant code content, and generates a comprehensive report including metrics, file tree, and formatted code content.

**Parameters:**
- `directory`: (Required) Absolute path to the directory to pack
- `compress`: (Optional, default: false) Enable Tree-sitter compression to extract essential code signatures and structure while removing implementation details. Reduces token usage by ~70% while preserving semantic meaning. Generally not needed since grep_repomix_output allows incremental content retrieval. Use only when you specifically need the entire codebase content for large repositories.
- `includePatterns`: (Optional) Specify files to include using fast-glob patterns. Multiple patterns can be comma-separated (e.g., "**/*.{js,ts}", "src/**,docs/**"). Only matching files will be processed.
- `ignorePatterns`: (Optional) Specify additional files to exclude using fast-glob patterns. Multiple patterns can be comma-separated (e.g., "test/**,*.spec.js", "node_modules/**,dist/**"). These patterns supplement .gitignore and built-in exclusions.
- `topFilesLength`: (Optional, default: 10) Number of largest files by size to display in the metrics summary for codebase analysis.

**Example:**
```json
{
  "directory": "/path/to/your/project",
  "compress": false,
  "includePatterns": "src/**/*.ts,**/*.md",
  "ignorePatterns": "**/*.log,tmp/",
  "topFilesLength": 10
}
```

### 2. attach_packed_output

This tool attaches an existing Repomix packed output file for AI analysis. It allows you to work with previously generated packed repositories without requiring re-processing.

**Parameters:**
- `path`: (Required) Path to a directory containing repomix-output.xml or direct path to a packed repository XML file
- `topFilesLength`: (Optional, default: 10) Number of largest files by size to display in the metrics summary

**Features:**
- Accepts either a directory containing a repomix-output.xml file or a direct path to an XML file
- Registers the file with the MCP server and returns the same structure as the pack_codebase tool
- Provides secure access to existing packed outputs without requiring re-processing
- Useful for working with previously generated packed repositories

**Example:**
```json
{
  "path": "/path/to/directory/with/repomix-output.xml",
  "topFilesLength": 10
}
```

### 3. pack_remote_repository

This tool fetches, clones, and packages a GitHub repository into a consolidated XML file for AI analysis. It automatically clones the remote repository, analyzes its structure, and generates a comprehensive report.

**Parameters:**
- `remote`: (Required) GitHub repository URL or user/repo format (e.g., "yamadashy/repomix", "https://github.com/user/repo", or "https://github.com/user/repo/tree/branch")
- `compress`: (Optional, default: false) Enable Tree-sitter compression to extract essential code signatures and structure while removing implementation details. Reduces token usage by ~70% while preserving semantic meaning. Generally not needed since grep_repomix_output allows incremental content retrieval. Use only when you specifically need the entire codebase content for large repositories.
- `includePatterns`: (Optional) Specify files to include using fast-glob patterns. Multiple patterns can be comma-separated (e.g., "**/*.{js,ts}", "src/**,docs/**"). Only matching files will be processed.
- `ignorePatterns`: (Optional) Specify additional files to exclude using fast-glob patterns. Multiple patterns can be comma-separated (e.g., "test/**,*.spec.js", "node_modules/**,dist/**"). These patterns supplement .gitignore and built-in exclusions.
- `topFilesLength`: (Optional, default: 10) Number of largest files by size to display in the metrics summary for codebase analysis.

**Example:**
```json
{
  "remote": "yamadashy/repomix",
  "compress": false,
  "includePatterns": "src/**/*.ts,**/*.md",
  "ignorePatterns": "**/*.log,tmp/",
  "topFilesLength": 10
}
```

### 4. read_repomix_output

This tool reads the contents of a Repomix-generated output file. Supports partial reading with line range specification for large files. This tool is designed for environments where direct file system access is limited.

**Parameters:**
- `outputId`: (Required) ID of the Repomix output file to read
- `startLine`: (Optional) Starting line number (1-based, inclusive). If not specified, reads from beginning.
- `endLine`: (Optional) Ending line number (1-based, inclusive). If not specified, reads to end.

**Features:**
- Specifically designed for web-based environments or sandboxed applications
- Retrieves the content of previously generated outputs using their ID
- Provides secure access to packed codebase without requiring file system access
- Supports partial reading for large files

**Example:**
```json
{
  "outputId": "8f7d3b1e2a9c6054",
  "startLine": 100,
  "endLine": 200
}
```

### 5. grep_repomix_output

This tool searches for patterns in a Repomix output file using grep-like functionality with JavaScript RegExp syntax. Returns matching lines with optional context lines around matches.

**Parameters:**
- `outputId`: (Required) ID of the Repomix output file to search
- `pattern`: (Required) Search pattern (JavaScript RegExp regular expression syntax)
- `contextLines`: (Optional, default: 0) Number of context lines to show before and after each match. Overridden by beforeLines/afterLines if specified.
- `beforeLines`: (Optional) Number of context lines to show before each match (like grep -B). Takes precedence over contextLines.
- `afterLines`: (Optional) Number of context lines to show after each match (like grep -A). Takes precedence over contextLines.
- `ignoreCase`: (Optional, default: false) Perform case-insensitive matching

**Features:**
- Uses JavaScript RegExp syntax for powerful pattern matching
- Supports context lines for better understanding of matches
- Allows separate control of before/after context lines
- Case-sensitive and case-insensitive search options

**Example:**
```json
{
  "outputId": "8f7d3b1e2a9c6054",
  "pattern": "function\\s+\\w+\\(",
  "contextLines": 3,
  "ignoreCase": false
}
```

### 6. file_system_read_file

This tool reads a file from the local file system using an absolute path. Includes built-in security validation to detect and prevent access to files containing sensitive information.

**Parameters:**
- `path`: (Required) Absolute path to the file to read

**Security features:**
- Implements security validation using [Secretlint](https://github.com/secretlint/secretlint)
- Prevents access to files containing sensitive information (API keys, passwords, secrets)
- Validates absolute paths to prevent directory traversal attacks

**Example:**
```json
{
  "path": "/absolute/path/to/file.txt"
}
```

### 7. file_system_read_directory

This tool lists the contents of a directory using an absolute path. Returns a formatted list showing files and subdirectories with clear indicators.

**Parameters:**
- `path`: (Required) Absolute path to the directory to list

**Features:**
- Shows files and directories with clear indicators (`[FILE]` or `[DIR]`)
- Provides safe directory traversal with proper error handling
- Validates paths and ensures they are absolute
- Useful for exploring project structure and understanding codebase organization

**Example:**
```json
{
  "path": "/absolute/path/to/directory"
}
```

## Verify Installation

To verify the installation is working:

1. Restart your LLM application (Cline, Claude Desktop, etc.)
2. Test the connection by running a simple command like:
  ```
  Please package the local directory /path/to/project for AI analysis using Repomix.
  ```
  or
  ```
  Please fetch and package the GitHub repository yamadashy/repomix for AI analysis.
  ```

## Usage Examples

Here are some examples of how to use Repomix MCP server with AI assistants:

### Local Codebase Analysis

```
Can you analyze the code in my project at /path/to/project? Please use Repomix to package it first.
```

### Remote Repository Analysis

```
I'd like you to review the code in the GitHub repository username/repo. Please use Repomix to package it first.
```

### Specific File Types Analysis

```
Please package my project at /path/to/project, but only include TypeScript files and markdown documentation.
```

## Troubleshooting

### Common Issues and Solutions

1. **MCP server connection issues**
  - Verify the syntax in your MCP settings file is correct
  - Ensure you have an active internet connection (needed for npx to fetch the package)
  - Check if any other MCP servers are causing conflicts

2. **Packaging failures**
  - Verify the specified directory or repository exists
  - Check if you have sufficient disk space
  - For remote repositories, ensure you have internet connectivity
  - Try with simpler parameters first, then add complexity

3. **JSON parsing errors in configuration**
  - Make sure your MCP settings file is properly formatted
  - Verify all paths use forward slashes, even on Windows
  - Check for any missing commas or brackets in the configuration

## Additional Information

For more detailed information, visit the [Repomix official documentation](https://repomix.com). You can also join the [Discord community](https://discord.gg/wNYzTwZFku) for support and questions.
````

## File: main.go
```go
// Package main is the entry point for the CLI.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/peterbourgon/ff/v4"

	"github.com/StevenACoffman/repomix/cmd"
)

const (
	exitFail    = 1
	exitSuccess = 0
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	run(ctx)
}

func run(ctx context.Context) {
	err := cmd.Run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	switch {
	case err == nil, errors.Is(err, ff.ErrHelp), errors.Is(err, ff.ErrNoExec):
		os.Exit(exitSuccess)
	default:
		_, _ = fmt.Fprintf(os.Stderr, "error: %+v\n", err)
		os.Exit(exitFail)
	}
}
```

## File: repomix.config.json
```json
{
  "input": {
    "maxFileSize": 50000000
  },
  "output": {
    "filePath": "repomix-output.xml",
    "style": "xml",
    "parsableStyle": false,
    "headerText": "This repository contains the source code for the Go port of repomix.\nrepomix packs repository contents into a single AI-friendly file.\n\nKey components:\n- cmd/pack/pack.go     — flag parsing and exec wiring\n- cmd/pack/output.go   — XML / Markdown / JSON / plain rendering\n- cmd/pack/search.go   — file discovery, include/ignore filtering\n- cmd/pack/ignore.go   — built-in default ignore patterns\n- cmd/pack/security.go — secret detection patterns\n- cmd/pack/git.go      — git change-frequency sorting\n\nRefer to README.md for usage and configuration details.\n",
    "fileSummary": true,
    "directoryStructure": true,
    "files": true,
    "removeEmptyLines": false,
    "showLineNumbers": false,
    "truncateBase64": true,
    "git": {
      "sortByChanges": true,
      "sortByChangesMaxCommits": 100
    }
  },
  "include": [],
  "ignore": {
    "useGitignore": true,
    "useDotIgnore": true,
    "useDefaultPatterns": true,
    "customPatterns": [
      "summary_rules.md"
    ]
  },
  "security": {
    "enableSecurityCheck": true
  }
}
```
