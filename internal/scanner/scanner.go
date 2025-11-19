package scanner

import (
	"encoding/json"
	"fmt"
	"strings"

	"gscan/internal/model"
)

func ScanRepo(root string, includeHistory bool) ([]model.Secret, error) {
	detector := NewDetector()

	var all []model.Secret

	// Scan current files
	files, err := ScanFiles(root, detector)
	if err == nil {
		all = append(all, files...)
	}

	// Scan Git history
	if includeHistory {
		history, err := ScanGitHistory(detector)
		if err == nil {
			all = append(all, history...)
		}
	}

	return all, nil
}

func PrintResults(results []model.Secret) {
	if len(results) == 0 {
		fmt.Println("✅ No secrets found.")
		return
	}

	fmt.Println("🔍 Secrets detected:")
	for _, s := range results {
		fmt.Printf("- [%s] %s:%d → %s\n",
			strings.Join(s.Types, ", "), s.File, s.Line, s.Content)
	}
}

func PrintJSON(results []model.Secret) error {
	b, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(b))
	return nil
}
