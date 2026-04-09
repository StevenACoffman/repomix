package pack

import (
	"encoding/json"
	"errors"
	"fmt"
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
// Returns a zero-value fileConfig if the file is absent.
func loadFileConfig(dir string) (fileConfig, error) {
	data, err := os.ReadFile(filepath.Join(dir, "repomix.config.json"))
	if errors.Is(err, os.ErrNotExist) {
		return fileConfig{}, nil
	}
	if err != nil {
		return fileConfig{}, fmt.Errorf("read config: %w", err)
	}
	var cfg fileConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fileConfig{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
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
