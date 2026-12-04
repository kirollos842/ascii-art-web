package asciiart

import "fmt"

func ValidateInput(text string) error {
	for _, c := range text {
		if c == '\n' || c == '\r' {
			continue
		}

		if c < 32 || c > 126 {
			return fmt.Errorf("unprintable character")
		}
	}

	return nil
}
