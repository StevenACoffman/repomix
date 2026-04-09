package pack

import (
	"encoding/json"
	"encoding/xml"
	"path/filepath"
	"slices"
	"strings"
)

// generateOutput produces the final output string according to cfg.
func generateOutput(
	files []processedFile,
	cfg outputCfg,
	info contentInfo,
	instruction string,
) string {
	tree := buildTree(files)
	switch cfg.style {
	case styleXML:
		return renderXML(files, tree, cfg, info, instruction)
	case styleMarkdown:
		return renderMarkdown(files, tree, cfg, info, instruction)
	case styleJSON:
		return renderJSON(files, cfg, info, instruction)
	default:
		return renderPlain(files, tree, cfg, info, instruction)
	}
}

// ── Summary text generation ───────────────────────────────────────────────────

// summaryHeader generates the top-of-file header line that describes what was
// selected and what processing was applied — mirrors TypeScript generateHeader().
func summaryHeader(info contentInfo, cfg outputCfg) string {
	var description string
	if info.isEntireCodebase {
		description = "This file is a merged representation of the entire codebase"
	} else {
		var parts []string
		if len(info.includePatterns) > 0 {
			parts = append(parts, "specifically included files")
		}
		if len(info.ignorePatterns) > 0 {
			parts = append(parts, "files not matching ignore patterns")
		}
		if len(parts) == 0 {
			parts = append(parts, "selected files")
		}
		description = "This file is a merged representation of a subset of the codebase, containing " + strings.Join(
			parts,
			" and ",
		)
	}

	var processingNotes []string
	if info.emptyLinesRemoved {
		processingNotes = append(processingNotes, "empty lines have been removed")
	}
	if info.showLineNumbers {
		processingNotes = append(processingNotes, "line numbers have been added")
	}
	if info.parsableStyle {
		processingNotes = append(
			processingNotes,
			"content has been formatted for parsing in "+string(cfg.style)+" style",
		)
	}
	if info.truncatedBase64 {
		processingNotes = append(processingNotes, "long base64 strings have been truncated")
	}
	if !info.securityEnabled {
		processingNotes = append(processingNotes, "security check has been disabled")
	}

	result := description + ", combined into a single document by repomix."
	if len(processingNotes) > 0 {
		result += "\nThe content has been processed where " + strings.Join(
			processingNotes,
			", ",
		) + "."
	}
	return result
}

// summaryPurpose mirrors TypeScript generateSummaryPurpose().
func summaryPurpose(info contentInfo) string {
	var what string
	if info.isEntireCodebase {
		what = "the entire repository's contents"
	} else {
		what = "a subset of the repository's contents that is considered the most important context"
	}
	return "This file contains a packed representation of " + what + ".\n" +
		"It is designed to be easily consumable by AI systems for analysis, code review,\n" +
		"or other automated processes."
}

// summaryFileFormat mirrors TypeScript generateSummaryFileFormat() — items 1–4.
// The caller appends the style-specific item 5.
func summaryFileFormat() string {
	return "The content is organized as follows:\n" +
		"1. This summary section\n" +
		"2. Repository information\n" +
		"3. Directory structure\n" +
		"4. Repository files (if enabled)"
}

// summaryUsageGuidelines mirrors TypeScript generateSummaryUsageGuidelines().
func summaryUsageGuidelines(cfg outputCfg, instruction string) string {
	lines := []string{
		"- This file should be treated as read-only. Any changes should be made to the\n  original repository files, not this packed version.",
		"- When processing this file, use the file path to distinguish\n  between different files in the repository.",
		"- Be aware that this file may contain sensitive information. Handle it with\n  the same level of security as you would the original repository.",
	}
	if cfg.headerText != "" {
		lines = append(
			lines,
			"- Pay special attention to the Repository Description. These contain important context and guidelines specific to this project.",
		)
	}
	if instruction != "" {
		lines = append(
			lines,
			"- Pay special attention to the Repository Instruction. These contain important context and guidelines specific to this project.",
		)
	}
	return strings.Join(lines, "\n")
}

// summaryNotes mirrors TypeScript generateSummaryNotes().
func summaryNotes(info contentInfo, cfg outputCfg) string {
	notes := []string{
		"- Some files may have been excluded based on .gitignore rules and repomix's configuration",
		"- Binary files are not included in this packed representation. Please refer to the Repository Structure section for a complete list of file paths, including binary files",
	}
	if len(info.includePatterns) > 0 {
		notes = append(
			notes,
			"- Only files matching these patterns are included: "+strings.Join(
				info.includePatterns,
				", ",
			),
		)
	}
	if len(info.ignorePatterns) > 0 {
		notes = append(
			notes,
			"- Files matching these patterns are excluded: "+strings.Join(
				info.ignorePatterns,
				", ",
			),
		)
	}
	if info.useGitignore {
		notes = append(notes, "- Files matching patterns in .gitignore are excluded")
	}
	if info.useDefaultIgnore {
		notes = append(notes, "- Files matching default ignore patterns are excluded")
	}
	if info.emptyLinesRemoved {
		notes = append(notes, "- Empty lines have been removed from all files")
	}
	if info.showLineNumbers {
		notes = append(notes, "- Line numbers have been added to the beginning of each line")
	}
	if info.parsableStyle {
		notes = append(
			notes,
			"- Content has been formatted for parsing in "+string(cfg.style)+" style",
		)
	}
	if info.truncatedBase64 {
		notes = append(
			notes,
			"- Long base64 data strings (e.g., data:image/png;base64,...) have been truncated to reduce token count",
		)
	}
	if !info.securityEnabled {
		notes = append(
			notes,
			"- Security check has been disabled - content may contain sensitive information",
		)
	}
	if info.gitSort {
		notes = append(
			notes,
			"- Files are sorted by Git change count (files with more changes are at the bottom)",
		)
	}
	return strings.Join(notes, "\n")
}

// ── Directory tree ────────────────────────────────────────────────────────────

// buildTree constructs a dirTree from a list of slash-separated file paths.
func buildTree(paths []processedFile) dirTree {
	root := make(dirTree)
	for _, f := range paths {
		parts := strings.Split(f.path, "/")
		node := root
		for i, part := range parts {
			if i == len(parts)-1 {
				node[part] = nil // file leaf
			} else {
				if node[part] == nil {
					node[part] = make(dirTree)
				}
				node = node[part]
			}
		}
	}
	return root
}

// renderTree produces an ASCII directory-tree string.
func renderTree(tree dirTree, prefix string, sb *strings.Builder) {
	keys := sortedTreeKeys(tree)
	for i, key := range keys {
		isLast := i == len(keys)-1
		connector := "├── "
		childPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			childPrefix = prefix + "    "
		}
		if tree[key] != nil {
			sb.WriteString(prefix + connector + key + "/\n")
			renderTree(tree[key], childPrefix, sb)
		} else {
			sb.WriteString(prefix + connector + key + "\n")
		}
	}
}

// sortedTreeKeys returns tree keys sorted: directories first, then alphabetically.
func sortedTreeKeys(tree dirTree) []string {
	keys := make([]string, 0, len(tree))
	for k := range tree {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		aDir := tree[a] != nil
		bDir := tree[b] != nil
		if aDir != bDir {
			if aDir {
				return -1
			}
			return 1
		}
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	return keys
}

// ── XML style (TypeScript-compatible) ─────────────────────────────────────────

func renderXML(
	files []processedFile,
	tree dirTree,
	cfg outputCfg,
	info contentInfo,
	instruction string,
) string {
	var sb strings.Builder

	// Generation header (plain text before any XML elements — mirrors TypeScript template)
	sb.WriteString(summaryHeader(info, cfg))
	sb.WriteString("\n")

	if cfg.fileSummary {
		sb.WriteString("\n<file_summary>\n")
		sb.WriteString("This section contains a summary of this file.\n\n")

		sb.WriteString("<purpose>\n")
		sb.WriteString(summaryPurpose(info))
		sb.WriteString("\n</purpose>\n\n")

		sb.WriteString("<file_format>\n")
		sb.WriteString(summaryFileFormat())
		sb.WriteString("\n5. Multiple file entries, each consisting of:\n")
		sb.WriteString("  - File path as an attribute\n")
		sb.WriteString("  - Full contents of the file\n")
		sb.WriteString("</file_format>\n\n")

		sb.WriteString("<usage_guidelines>\n")
		sb.WriteString(summaryUsageGuidelines(cfg, instruction))
		sb.WriteString("\n</usage_guidelines>\n\n")

		sb.WriteString("<notes>\n")
		sb.WriteString(summaryNotes(info, cfg))
		sb.WriteString("\n</notes>\n\n")

		sb.WriteString("</file_summary>\n")
	}

	if cfg.headerText != "" {
		sb.WriteString("\n<user_provided_header>\n")
		sb.WriteString(cfg.headerText)
		sb.WriteString("\n</user_provided_header>\n")
	}

	if cfg.directoryStructure {
		sb.WriteString("\n<directory_structure>\n")
		renderTree(tree, "", &sb)
		sb.WriteString("</directory_structure>\n")
	}

	if cfg.files {
		sb.WriteString("\n<files>\n")
		sb.WriteString("This section contains the contents of the repository's files.\n\n")
		for _, f := range files {
			if cfg.parsableStyle {
				sb.WriteString(`<file path="`)
				_ = xml.EscapeText(&sb, []byte(f.path))
				sb.WriteString("\">\n")
				_ = xml.EscapeText(&sb, []byte(f.content))
			} else {
				sb.WriteString("<file path=\"" + f.path + "\">\n")
				sb.WriteString(f.content)
			}
			sb.WriteString("\n</file>\n\n")
		}
		sb.WriteString("</files>\n")
	}

	if instruction != "" {
		sb.WriteString("\n<instruction>\n")
		sb.WriteString(instruction)
		sb.WriteString("\n</instruction>\n")
	}

	return sb.String()
}

// ── Markdown style ────────────────────────────────────────────────────────────

func renderMarkdown(
	files []processedFile,
	tree dirTree,
	cfg outputCfg,
	info contentInfo,
	instruction string,
) string {
	var sb strings.Builder

	if cfg.fileSummary {
		sb.WriteString(summaryHeader(info, cfg))
		sb.WriteString("\n\n")
		sb.WriteString("# File Summary\n\n")

		sb.WriteString("## Purpose\n")
		sb.WriteString(summaryPurpose(info))
		sb.WriteString("\n\n")

		sb.WriteString("## File Format\n")
		sb.WriteString(summaryFileFormat())
		sb.WriteString("\n5. Multiple file entries, each consisting of:\n")
		sb.WriteString("  a. A header with the file path (## File: path/to/file)\n")
		sb.WriteString("  b. The full contents of the file in a code block\n\n")

		sb.WriteString("## Usage Guidelines\n")
		sb.WriteString(summaryUsageGuidelines(cfg, instruction))
		sb.WriteString("\n\n")

		sb.WriteString("## Notes\n")
		sb.WriteString(summaryNotes(info, cfg))
		sb.WriteString("\n\n")
	}

	if cfg.headerText != "" {
		sb.WriteString("# User Provided Header\n")
		sb.WriteString(cfg.headerText)
		sb.WriteString("\n\n")
	}

	if cfg.directoryStructure {
		sb.WriteString("# Directory Structure\n\n```\n")
		renderTree(tree, "", &sb)
		sb.WriteString("```\n\n")
	}

	if cfg.files {
		sb.WriteString("# Files\n\n")
		for _, f := range files {
			sb.WriteString("## File: " + f.path + "\n")
			lang := langByExt(filepath.Ext(f.path))
			fence := longestFence(f.content)
			sb.WriteString(fence + lang + "\n")
			sb.WriteString(f.content + "\n")
			sb.WriteString(fence + "\n\n")
		}
	}

	if instruction != "" {
		sb.WriteString("# Instruction\n")
		sb.WriteString(instruction)
		sb.WriteString("\n\n")
	}

	return strings.TrimRight(sb.String(), "\n") + "\n"
}

// longestFence returns the shortest backtick fence that won't clash with the content.
func longestFence(content string) string {
	n := 3
	count := 0
	for _, ch := range content {
		if ch == '`' {
			count++
			if count >= n {
				n = count + 1
			}
		} else {
			count = 0
		}
	}
	return strings.Repeat("`", n)
}

// langByExt maps a file extension to a markdown code fence language identifier.
func langByExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".go":
		return "go"
	case ".py":
		return "python"
	case ".js":
		return "javascript"
	case ".ts", ".tsx":
		return "typescript"
	case ".html", ".htm":
		return "html"
	case ".css":
		return "css"
	case ".java":
		return "java"
	case ".cpp", ".cc", ".cxx":
		return "cpp"
	case ".c":
		return "c"
	case ".rs":
		return "rust"
	case ".rb":
		return "ruby"
	case ".php":
		return "php"
	case ".sh", ".bash":
		return "bash"
	case ".yaml", ".yml":
		return "yaml"
	case ".json":
		return "json"
	case ".xml":
		return "xml"
	case ".md":
		return "markdown"
	case ".sql":
		return "sql"
	case ".toml":
		return "toml"
	case ".swift":
		return "swift"
	case ".kt", ".kts":
		return "kotlin"
	case ".cs":
		return "csharp"
	default:
		return "text"
	}
}

// ── JSON style ────────────────────────────────────────────────────────────────

type jsonFileSummary struct {
	GenerationHeader string `json:"generationHeader"`
	Purpose          string `json:"purpose"`
	FileFormat       string `json:"fileFormat"`
	UsageGuidelines  string `json:"usageGuidelines"`
	Notes            string `json:"notes"`
}

type jsonOutput struct {
	FileSummary        *jsonFileSummary  `json:"fileSummary,omitempty"`
	UserProvidedHeader string            `json:"userProvidedHeader,omitempty"`
	DirectoryStructure string            `json:"directoryStructure,omitempty"`
	Files              map[string]string `json:"files,omitempty"`
	Instruction        string            `json:"instruction,omitempty"`
}

func renderJSON(files []processedFile, cfg outputCfg, info contentInfo, instruction string) string {
	var doc jsonOutput

	if cfg.fileSummary {
		doc.FileSummary = &jsonFileSummary{
			GenerationHeader: summaryHeader(info, cfg),
			Purpose:          summaryPurpose(info),
			FileFormat: summaryFileFormat() + "\n5. Repository files, each consisting of:\n" +
				"   - File path as a key\n" +
				"   - Full contents of the file as the value",
			UsageGuidelines: summaryUsageGuidelines(cfg, instruction),
			Notes:           summaryNotes(info, cfg),
		}
	}

	if cfg.headerText != "" {
		doc.UserProvidedHeader = cfg.headerText
	}

	if cfg.directoryStructure {
		doc.DirectoryStructure = treeString(buildTree(files))
	}

	if cfg.files {
		filesMap := make(map[string]string, len(files))
		for _, f := range files {
			filesMap[f.path] = f.content
		}
		doc.Files = filesMap
	}

	if instruction != "" {
		doc.Instruction = instruction
	}

	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "{}\n"
	}
	return string(b) + "\n"
}

// treeString renders the directory tree to a string.
func treeString(tree dirTree) string {
	var sb strings.Builder
	renderTree(tree, "", &sb)
	return sb.String()
}

// ── Plain style ───────────────────────────────────────────────────────────────

const (
	plainLong  = "================================================================" // 64 chars
	plainShort = "================"                                                 // 16 chars
)

func renderPlain(
	files []processedFile,
	tree dirTree,
	cfg outputCfg,
	info contentInfo,
	instruction string,
) string {
	var sb strings.Builder

	if cfg.fileSummary {
		sb.WriteString(summaryHeader(info, cfg))
		sb.WriteString("\n\n")
		sb.WriteString(plainLong + "\n")
		sb.WriteString("File Summary\n")
		sb.WriteString(plainLong + "\n\n")

		sb.WriteString("Purpose:\n")
		sb.WriteString("--------\n")
		sb.WriteString(summaryPurpose(info))
		sb.WriteString("\n\n")

		sb.WriteString("File Format:\n")
		sb.WriteString("------------\n")
		sb.WriteString(summaryFileFormat())
		sb.WriteString("\n5. Multiple file entries, each consisting of:\n")
		sb.WriteString("  a. A separator line (================)\n")
		sb.WriteString("  b. The file path (File: path/to/file)\n")
		sb.WriteString("  c. Another separator line\n")
		sb.WriteString("  d. The full contents of the file\n")
		sb.WriteString("  e. A blank line\n\n")

		sb.WriteString("Usage Guidelines:\n")
		sb.WriteString("-----------------\n")
		sb.WriteString(summaryUsageGuidelines(cfg, instruction))
		sb.WriteString("\n\n")

		sb.WriteString("Notes:\n")
		sb.WriteString("------\n")
		sb.WriteString(summaryNotes(info, cfg))
		sb.WriteString("\n\n")
	}

	if cfg.headerText != "" {
		sb.WriteString(plainLong + "\n")
		sb.WriteString("User Provided Header\n")
		sb.WriteString(plainLong + "\n")
		sb.WriteString(cfg.headerText)
		sb.WriteString("\n\n")
	}

	if cfg.directoryStructure {
		sb.WriteString(plainLong + "\n")
		sb.WriteString("Directory Structure\n")
		sb.WriteString(plainLong + "\n")
		renderTree(tree, "", &sb)
		sb.WriteString("\n")
	}

	if cfg.files {
		sb.WriteString(plainLong + "\n")
		sb.WriteString("Files\n")
		sb.WriteString(plainLong + "\n\n")

		for _, f := range files {
			sb.WriteString(plainShort + "\n")
			sb.WriteString("File: " + f.path + "\n")
			sb.WriteString(plainShort + "\n")
			sb.WriteString(f.content)
			sb.WriteString("\n\n")
		}
	}

	if instruction != "" {
		sb.WriteString(plainLong + "\n")
		sb.WriteString("Instruction\n")
		sb.WriteString(plainLong + "\n")
		sb.WriteString(instruction)
		sb.WriteString("\n\n")
	}

	sb.WriteString(plainLong + "\n")
	sb.WriteString("End of Codebase\n")
	sb.WriteString(plainLong + "\n")

	return sb.String()
}
