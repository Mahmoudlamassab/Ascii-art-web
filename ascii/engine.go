package ascii

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrInvalidBanner = errors.New("invalid banner style")
	ErrInvalidInput  = errors.New("invalid input")
)

var allowedBanners = map[string]bool{
	"standard": true, "shadow": true, "thinkertoy": true,
}

const (
	charHeight = 8
	charStride = 9 // 8 rows + 1 separator line
)

func GenerateASCIIArt(input, banner string) (string, error) {
	if !allowedBanners[banner] {
		return "", ErrInvalidBanner
	}

	content, err := os.ReadFile(filepath.Join("banners", banner+".txt"))
	if err != nil {
		return "", fmt.Errorf("reading banner file: %w", err)
	}

	fontLines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")

	// 95 printable chars (32..126) * 9 lines + leading blank line
	if len(fontLines) < 95*charStride+1 {
		return "", fmt.Errorf("banner file %q is incomplete", banner)
	}

	return renderLines(input, fontLines)
}

func renderLines(input string, fontLines []string) (string, error) {
	input = strings.ReplaceAll(input, "\r\n", "\n")

	var b strings.Builder
	for _, line := range strings.Split(input, "\n") {
		if line == "" {
			b.WriteString("\n")
			continue
		}
		for _, ch := range line {
			if ch < 32 || ch > 126 {
				return "", fmt.Errorf("%w: unsupported character %q", ErrInvalidInput, ch)
			}
		}
		for row := 0; row < charHeight; row++ {
			for _, ch := range line {
				b.WriteString(fontLines[int(ch-32)*charStride+1+row])
			}
			b.WriteString("\n")
		}
	}
	return b.String(), nil
}