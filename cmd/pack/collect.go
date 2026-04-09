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
			if err != nil {
				continue
			}
			if info.Size() > maxBytes {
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
		case b == 0x09, b == 0x0A, b == 0x0C, b == 0x0D:
			// HT, LF, FF, CR — normal in text source files
		case b >= 0x20 && b != 0x7F:
			// Printable ASCII and extended ASCII
		default:
			return true
		}
	}
	return false
}
