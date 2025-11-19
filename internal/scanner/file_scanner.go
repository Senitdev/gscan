package scanner

import (
	"bufio"
	"os"
	"path/filepath"

	"gscan/internal/model"
)

func ScanFiles(root string, detector *Detector) ([]model.Secret, error) {
	var secrets []model.Secret

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Ignorer le dossier .git
		if info.IsDir() && info.Name() == ".git" {
			return filepath.SkipDir
		}

		if info.IsDir() {
			return nil
		}

		fileSecrets, err := ScanFile(path, detector)
		if err != nil {
			return nil // ignore file errors
		}
		secrets = append(secrets, fileSecrets...)
		return nil
	})

	return secrets, err
}

func ScanFile(path string, detector *Detector) ([]model.Secret, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var results []model.Secret
	scanner := bufio.NewScanner(file)
	lineNum := 1

	for scanner.Scan() {
		line := scanner.Text()

		if matches := detector.Detect(line); len(matches) > 0 {
			results = append(results, model.Secret{
				File:    path,
				Line:    lineNum,
				Types:   matches,
				Content: line,
			})
		}
		lineNum++
	}

	return results, nil
}
