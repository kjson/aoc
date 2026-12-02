package common

import (
	"os"
	"strings"
)

// ReadLines reads a file and splits it into lines, trimming trailing newlines
func ReadLines(filepath string) ([]string, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	// Convert to string and split by newlines
	text := string(content)
	// Remove trailing newline if present
	text = strings.TrimRight(text, "\n")

	// Split by newlines
	lines := strings.Split(text, "\n")

	return lines, nil
}

// ReadLinesNonEmpty reads a file and returns only non-empty lines
func ReadLinesNonEmpty(filepath string) ([]string, error) {
	lines, err := ReadLines(filepath)
	if err != nil {
		return nil, err
	}

	var nonEmpty []string
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			nonEmpty = append(nonEmpty, line)
		}
	}

	return nonEmpty, nil
}

// ReadRaw reads a file and returns its content as a string
func ReadRaw(filepath string) (string, error) {
	content, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// ReadLineGroups reads a file and splits it into groups separated by blank lines
func ReadLineGroups(filepath string) ([][]string, error) {
	lines, err := ReadLines(filepath)
	if err != nil {
		return nil, err
	}

	var groups [][]string
	var currentGroup []string

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			if len(currentGroup) > 0 {
				groups = append(groups, currentGroup)
				currentGroup = []string{}
			}
		} else {
			currentGroup = append(currentGroup, line)
		}
	}

	// Add the last group if it's not empty
	if len(currentGroup) > 0 {
		groups = append(groups, currentGroup)
	}

	return groups, nil
}
