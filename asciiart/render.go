package asciiart

import "strings"

func GetCharLines(lines []string, c rune) ([]string, error) {
	startLine := (int(c)-32)*9 + 1
	return lines[startLine : startLine+8], nil
}

func RenderLine(banner []string, text string) (string, error) {
	var builder strings.Builder

	for row := 0; row < 8; row++ {
		for _, c := range text {
			charLines, err := GetCharLines(banner, c)
			if err != nil {
				return "", err
			}

			builder.WriteString(charLines[row])
		}

		builder.WriteString("\n")
	}

	return builder.String(), nil
}

func Render(banner []string, input string) (string, error) {
	if input == "" {
		return "", nil
	}

	input = strings.ReplaceAll(input, "\r\n", "\n")
	input = strings.ReplaceAll(input, "\r", "\n")
	input = strings.ReplaceAll(input, `\n`, "\n")

	parts := strings.Split(input, "\n")
	var builder strings.Builder

	for _, part := range parts {
		if part == "" {
			builder.WriteString("\n")
			continue
		}

		line, err := RenderLine(banner, part)
		if err != nil {
			return "", err
		}
		builder.WriteString(line)
	}

	return builder.String(), nil
}
