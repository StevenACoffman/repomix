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
