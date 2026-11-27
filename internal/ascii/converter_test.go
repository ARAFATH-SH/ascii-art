package ascii

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestConvert(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 10, 5))
	for y := 0; y < 5; y++ {
		for x := 0; x < 10; x++ {
			gray.Set(x, y, color.Gray{Y: uint8(x * 25)})
		}
	}

	res := Convert(gray, "@#8&WM$B%*o!;:,. ")
	lines := strings.Split(strings.TrimRight(res, "\n"), "\n")

	if len(lines) != 5 {
		t.Errorf("expected 5 lines, got %d", len(lines))
	}

	if len(lines[0]) != 10 {
		t.Errorf("expected line width 10, got %d", len(lines[0]))
	}
}

func TestConvertWithPatterns(t *testing.T) {
	gray := image.NewGray(image.Rect(0, 0, 9, 6))
	for y := 0; y < 6; y++ {
		for x := 0; x < 9; x++ {
			gray.Set(x, y, color.Gray{Y: 128})
		}
	}

	res := ConvertWithPatterns(gray)
	lines := strings.Split(strings.TrimRight(res, "\n"), "\n")

	// 9 / 3 = 3 chars wide, 6 / 3 = 2 chars tall
	if len(lines) != 2 {
		t.Errorf("expected 2 lines, got %d", len(lines))
	}
	if len(lines[0]) != 3 {
		t.Errorf("expected line width 3, got %d", len(lines[0]))
	}
}
