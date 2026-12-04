package asciiart

import (
	"fmt"
	"os"
	"strings"
)

func LoadBanner(filename string) ([]string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) < 855 {
		return nil, fmt.Errorf("invalid banner file: not enough lines")
	}

	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}

	return lines, nil
}
