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
