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
	// rootDir is already absolute; callers resolve it with filepath.Abs before calling here.
	rootPatterns := getIgnorePatterns(rootDir, cfg)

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
		if cfg.useGitignore && dir != rootDir {
			if extra := readPatternFile(filepath.Join(dir, ".gitignore")); len(extra) > 0 {
				localPatterns = append(append([]string{}, patterns...), extra...)
			}
		}

		for _, e := range entries {
			fullPath := filepath.Join(dir, e.Name())
			rel, err := filepath.Rel(rootDir, fullPath)
			if err != nil {
				continue
			}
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

	walk(rootDir, rootPatterns)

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
