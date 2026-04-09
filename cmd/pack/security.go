package pack

import (
	"path/filepath"
	"regexp"
)

// suspiciousFilePatterns matches file names that may contain sensitive data.
var suspiciousFilePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\.env($|\..*$)`),
	regexp.MustCompile(`(?i).*_rsa$`),
	regexp.MustCompile(`(?i).*\.pem$`),
	regexp.MustCompile(`(?i).*\.key$`),
	regexp.MustCompile(`(?i).*\.pfx$`),
	regexp.MustCompile(`(?i).*\.p12$`),
	regexp.MustCompile(`(?i).*\.pkcs12$`),
	regexp.MustCompile(`(?i).*\.keystore$`),
	regexp.MustCompile(`(?i).*\.jks$`),
	regexp.MustCompile(`(?i).*\.kdbx$`),
	regexp.MustCompile(`(?i).*\.psafe3$`),
}

// suspiciousContentPatterns matches content that may contain secrets.
var suspiciousContentPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)api[_-]?key.*['"][^'"]{10,}['"]`),
	regexp.MustCompile(`(?i)api[_-]?secret.*['"][^'"]{10,}['"]`),
	regexp.MustCompile(`(?i)access[_-]?token.*['"][^'"]{10,}['"]`),
	regexp.MustCompile(`(?i)auth[_-]?token.*['"][^'"]{10,}['"]`),
	regexp.MustCompile(`['"]sk[-_][0-9a-zA-Z_-]*[0-9a-zA-Z]['"]`),
	regexp.MustCompile(`['"]pk[-_][0-9a-zA-Z_-]*[0-9a-zA-Z]['"]`),
	regexp.MustCompile(`['"]ghp_[0-9a-zA-Z]{30,}['"]`),
	regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
	regexp.MustCompile(`(?i)aws[_-]?secret.*['"][0-9a-zA-Z/+=]{32,}['"]`),
	regexp.MustCompile(`jdbc:.*:@.*:\d+:.*`),
	regexp.MustCompile(`mongodb(\+srv)?://[^/\s]+:[^/\s]+@[^/\s]+`),
	regexp.MustCompile(`postgres://[^/\s]+:[^/\s]+@[^/\s]+`),
	regexp.MustCompile(`-----BEGIN (?:RSA )?PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)password.*['"][^'"\s]{6,}['"]`),
	regexp.MustCompile(`(?i)passwd.*['"][^'"\s]{6,}['"]`),
	regexp.MustCompile(`(?i)pwd.*['"][^'"\s]{6,}['"]`),
	regexp.MustCompile(`(?i)secret.*['"][^'"]{8,}['"]`),
	regexp.MustCompile(`(?i)token.*['"][^'"]{15,}['"]`),
}

// checkFiles runs security checks on all files and returns those with findings.
func checkFiles(files []rawFile) []suspiciousFile {
	var results []suspiciousFile
	for _, f := range files {
		msgs := checkFile(f)
		if len(msgs) > 0 {
			results = append(results, suspiciousFile{path: f.path, messages: msgs})
		}
	}
	return results
}

// checkFile checks a single file's name and content for suspicious patterns.
func checkFile(f rawFile) []string {
	var msgs []string
	name := filepath.Base(f.path)

	for _, re := range suspiciousFilePatterns {
		if re.MatchString(name) {
			msgs = append(msgs, "suspicious file name pattern: "+name)
			break
		}
	}

	for _, re := range suspiciousContentPatterns {
		m := re.FindString(f.content)
		if m == "" {
			continue
		}
		if len(m) > 20 {
			m = m[:20] + "..."
		}
		msgs = append(msgs, "suspicious content pattern: "+m)
	}

	return msgs
}
