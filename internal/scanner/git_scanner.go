package scanner

import (
	"bufio"
	"bytes"
	"os/exec"
	"strings"

	"gscan/internal/model"
)

func ScanGitHistory(detector *Detector) ([]model.Secret, error) {
	cmd := exec.Command("git", "log", "-p", "--all")

	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var results []model.Secret
	scanner := bufio.NewScanner(bytes.NewReader(out))

	var currentFile string
	lineNum := 0

	for scanner.Scan() {
		line := scanner.Text()

		// Detect file changes: diff --git a/... b/...
		if strings.HasPrefix(line, "diff --git") {
			parts := strings.Split(line, " ")
			if len(parts) >= 3 {
				currentFile = strings.TrimPrefix(parts[2], "a/")
			}
			lineNum = 0
			continue
		}

		lineNum++

		if matches := detector.Detect(line); len(matches) > 0 {
			results = append(results, model.Secret{
				File:    currentFile + " (history)",
				Line:    lineNum,
				Types:   matches,
				Content: line,
			})
		}
	}

	return results, nil
}
