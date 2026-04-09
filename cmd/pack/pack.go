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
	fileCfg, err := loadFileConfig(absFirst)
	if err != nil {
		return err
	}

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

	headerText := cfg.headerText
	if headerText == "" {
		headerText = fileCfg.Output.HeaderText
	}

	instructionFilePath := cfg.instructionFilePath
	if instructionFilePath == "" {
		instructionFilePath = fileCfg.Output.InstructionFilePath
	}
	var instruction string
	if instructionFilePath != "" {
		data, err := os.ReadFile(instructionFilePath)
		if err != nil {
			return fmt.Errorf("read instruction file %q: %w", instructionFilePath, err)
		}
		instruction = strings.TrimSpace(string(data))
	}

	oCfg := outputCfg{
		style:            style,
		removeEmptyLines: cfg.removeEmptyLines || boolOr(fileCfg.Output.RemoveEmptyLines, false),
		showLineNumbers:  cfg.showLineNumbers || boolOr(fileCfg.Output.ShowLineNumbers, false),
		stdout:           cfg.stdout,
		directoryStructure: !cfg.noDirectoryStructure &&
			boolOr(fileCfg.Output.DirectoryStructure, true),
		fileSummary:    !cfg.noFileSummary && boolOr(fileCfg.Output.FileSummary, true),
		files:          !cfg.noFiles && boolOr(fileCfg.Output.Files, true),
		headerText:     headerText,
		maxFileSizeBytes: maxBytes,
		truncateBase64: cfg.truncateBase64 || boolOr(fileCfg.Output.TruncateBase64, false),
		parsableStyle:  cfg.parsableStyle || boolOr(fileCfg.Output.ParsableStyle, false),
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

	result, err := runPack(dirs, include, oCfg, iCfg, sCfg, gCfg, instruction)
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
	instruction string,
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

	totalChars := 0
	for _, f := range processed {
		totalChars += len(f.content)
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
