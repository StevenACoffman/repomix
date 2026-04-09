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
	style              outputStyle
	removeEmptyLines   bool
	showLineNumbers    bool
	stdout             bool
	directoryStructure bool
	fileSummary        bool
	files              bool
	headerText         string
	maxFileSizeBytes   int64
	truncateBase64     bool
	parsableStyle      bool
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

// processedFile is a file after content processing (same underlying type as rawFile).
type processedFile = rawFile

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
