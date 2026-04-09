# Repomix (Go) — Installation Guide for AI Agents

This guide is designed for AI agents (Cline, Roo Code, Claude Desktop, Cursor, etc.) to install and use the Go port of repomix to pack local codebases into AI-friendly files.

> **No MCP server.** This is a CLI-only tool. If you need MCP tools (`pack_codebase`, `grep_repomix_output`, `file_system_read_file`, etc.), use the TypeScript repomix instead: `npx -y repomix --mcp`.

## Overview

repomix is a single statically-linked binary. It packs a local directory into a single file (XML, Markdown, JSON, or plain text) suitable for use as context with large language models. It has no Node.js dependency and no runtime.

By default, files are sorted by git change frequency so the most actively modified files appear last — where LLMs attend most strongly in the context window.

## Prerequisites

- Go 1.21 or higher **or** a pre-built binary for your platform

## Installation

### Via go install (recommended)

```bash
go install github.com/StevenACoffman/repomix@latest
```

### Build from source

```bash
git clone https://github.com/StevenACoffman/repomix
cd repomix
go build -o repomix .
```

Place the resulting binary somewhere on your `$PATH`.

### Verify

```bash
repomix version
```

## Basic Usage

Pack the current directory to `repomix-output.xml`:

```bash
repomix pack
```

Pack a specific directory:

```bash
repomix pack /path/to/project
```

Pack multiple directories into one file:

```bash
repomix pack src lib tests
```

Write to stdout (pipe to another tool or capture in a variable):

```bash
repomix pack --stdout
```

## Flags Reference

### Output

| Flag | Default | Description |
|---|---|---|
| `-o`, `--output` | auto | Output file path |
| `--style xml` | `xml` | XML output — TypeScript repomix-compatible |
| `--style markdown` | | Markdown output — good for chat interfaces |
| `--style json` | | JSON output — deterministic key order |
| `--style plain` | | Plain text output |
| `--stdout` | false | Write to stdout instead of a file |
| `--parsable-style` | false | XML/HTML-escape file contents for strict XML parsers |

### Content selection

| Flag | Default | Description |
|---|---|---|
| `--include` | all files | Comma-separated glob patterns of files to include |
| `-i`, `--ignore` | | Comma-separated extra ignore patterns |
| `--max-file-size` | 0 (no limit) | Skip files larger than this size in **MB** |
| `--no-default-patterns` | false | Disable built-in ignore patterns |
| `--no-gitignore` | false | Do not read `.gitignore` files |
| `--no-dot-ignore` | false | Do not read `.ignore` files |

### Content processing

| Flag | Default | Description |
|---|---|---|
| `--remove-empty-lines` | false | Strip empty lines from file contents |
| `--output-show-line-numbers` | false | Prefix each line with its line number |
| `--truncate-base64` | false | Truncate embedded base64 blobs (reduces size for repos with images) |

### Structure

| Flag | Default | Description |
|---|---|---|
| `--no-file-summary` | false | Omit the file summary section |
| `--no-directory-structure` | false | Omit the directory tree |
| `--no-files` | false | Omit file contents (directory structure only) |
| `--header-text` | | Custom text to include in the output header |
| `--instruction-file-path` | | Path to a Markdown file whose contents are appended as instructions |

### Git sorting

| Flag | Default | Description |
|---|---|---|
| `--no-git-sort-by-changes` | false | Disable sorting files by git change frequency |
| `--git-sort-max-commits` | 100 | Maximum commits to scan for change frequency |

### Security

| Flag | Default | Description |
|---|---|---|
| `--no-security-check` | false | Disable secret detection |

## Output Format Guide

### XML (default) — best for programmatic consumption

TypeScript repomix-compatible schema. Use `--parsable-style` if downstream tooling requires strictly valid XML.

```bash
repomix pack
repomix pack --style xml -o context.xml --parsable-style
```

### Markdown — best for chat interfaces

Wraps each file in a fenced code block with language detection. Good for pasting directly into Claude, ChatGPT, etc.

```bash
repomix pack --style markdown -o context.md
```

### JSON — best for structured downstream processing

Typed schema with deterministic section order: `fileSummary`, `userProvidedHeader`, `directoryStructure`, `files`, `instruction`. Keys within `files` are alphabetically sorted.

```bash
repomix pack --style json -o context.json
```

### Plain text — most portable

No markup. Sections separated by `================================================================` dividers.

```bash
repomix pack --style plain -o context.txt
```

## Configuration File

Place `repomix.config.json` in the target directory to set persistent defaults. CLI flags always override config file settings. A malformed config file is an error — repomix will not silently fall back to defaults.

```json
{
  "output": {
    "filePath": "repomix-output.xml",
    "style": "xml",
    "fileSummary": true,
    "directoryStructure": true,
    "files": true,
    "truncateBase64": true,
    "git": {
      "sortByChanges": true,
      "sortByChangesMaxCommits": 100
    }
  },
  "ignore": {
    "useGitignore": true,
    "useDotIgnore": true,
    "useDefaultPatterns": true,
    "customPatterns": []
  },
  "security": {
    "enableSecurityCheck": true
  },
  "input": {
    "maxFileSize": 52428800
  }
}
```

> `input.maxFileSize` is in **bytes** (e.g. `52428800` = 50 MB). The CLI `--max-file-size` flag is in **MB**.

## Custom Ignore Patterns

Create `.repomixignore` in the target directory (same syntax as `.gitignore`) to exclude files from the packed output without modifying `.gitignore`:

```gitignore
# Packed output files
repomix-output.*

# Large generated files
dist/
*.pb.go
docs/vendor/
```

## Custom Instructions

Append a custom instruction block to the output by pointing to a Markdown file:

```bash
repomix pack --instruction-file-path repomix-instruction.md
```

Or in `repomix.config.json`:

```json
{ "output": { "instructionFilePath": "repomix-instruction.md" } }
```

The instruction content appears as an `<instruction>` block (XML), `# Instruction` section (Markdown/plain), or `"instruction"` key (JSON) at the end of the output.

## Security Checks

By default, repomix scans file contents for secrets (API keys, tokens, private keys, database URLs) and excludes flagged files. Excluded files and the patterns that triggered them are reported on stderr.

If the repository legitimately contains security patterns (e.g., it is itself a security tool), disable the check:

```bash
repomix pack --no-security-check
```

Or in `repomix.config.json`:

```json
{ "security": { "enableSecurityCheck": false } }
```

## Using the Output with AI Assistants

After running `repomix pack`, attach the output file to your AI assistant with a prompt such as:

```
This file contains all the files in my repository packed into one document by repomix.
Please review the code and suggest improvements.
```

For targeted analysis, narrow the scope first:

```bash
# Only Go source, no tests
repomix pack --include "**/*.go" --ignore "**/*_test.go" --style markdown -o src-only.md

# Single package
repomix pack --include "cmd/pack/**" --style markdown -o pack-cmd.md

# Structure only (no file contents) — useful for orientation
repomix pack --no-files --style plain
```

## Troubleshooting

1. **No files found** — the target directory may be entirely excluded by `.gitignore` or built-in default patterns. Add `--no-gitignore` or `--no-default-patterns` to diagnose which rule is excluding files.

2. **Output is very large** — use `--include` to select only relevant files, `--max-file-size` to skip large files, or `--truncate-base64` to shrink embedded binary content.

3. **Config file error** — `repomix.config.json` parse errors are reported and halt execution. Check JSON syntax with a linter. The file must be valid JSON; unknown fields from the TypeScript repomix schema are silently ignored.

4. **Files excluded by security check** — excluded files and the matched pattern are printed to stderr. Add `--no-security-check` if the matches are false positives, or add the files to `.repomixignore` to suppress them without disabling the check entirely.

5. **Binary files appearing in output** — repomix scans the first 1 KB of each file for non-text bytes (null bytes and most control characters) and skips files detected as binary. If a binary file is getting through, it likely has a text-compatible byte sequence in its header.
