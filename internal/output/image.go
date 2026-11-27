package output

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// RenderASCII converts an ASCII art string into an *image.RGBA graphic.
func RenderASCII(asciiArt string) (*image.RGBA, error) {
	asciiArt = strings.TrimRight(asciiArt, "\r\n")

	if strings.TrimSpace(asciiArt) == "" {
		return nil, fmt.Errorf("ASCII art is empty")
	}

	lines := strings.Split(strings.ReplaceAll(asciiArt, "\r\n", "\n"), "\n")

	face := basicfont.Face7x13
	metrics := face.Metrics()

	advance, ok := face.GlyphAdvance('M')
	if !ok {
		return nil, fmt.Errorf("failed to determine character width")
	}

	charWidth := advance.Round()
	lineHeight := metrics.Height.Round()

	const padding = 10

	// Find the longest line.
	maxWidth := 0
	for _, line := range lines {
		width := len([]rune(line))
		if width > maxWidth {
			maxWidth = width
		}
	}

	if maxWidth == 0 {
		maxWidth = 1
	}

	imageWidth := maxWidth*charWidth + padding*2
	imageHeight := len(lines)*lineHeight + padding*2

	img := image.NewRGBA(image.Rect(0, 0, imageWidth, imageHeight))

	// Fill background with black.
	for y := 0; y < imageHeight; y++ {
		for x := 0; x < imageWidth; x++ {
			img.Set(x, y, color.Black)
		}
	}

	// Configure font drawer.
	drawer := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.White),
		Face: face,
	}

	// Draw every line.
	for row, line := range lines {
		x := padding
		y := padding + row*lineHeight + metrics.Ascent.Round()

		drawer.Dot = fixed.P(x, y)
		drawer.DrawString(line)
	}

	return img, nil
}

// EncodeImage writes the given image to an io.Writer in the specified format ("png" or "jpeg"/"jpg").
func EncodeImage(w io.Writer, img image.Image, format string) error {
	format = strings.TrimPrefix(strings.ToLower(format), ".")
	switch format {
	case "png":
		return png.Encode(w, img)
	case "jpg", "jpeg":
		return jpeg.Encode(w, img, &jpeg.Options{Quality: 95})
	default:
		return fmt.Errorf("unsupported image format %q; use png or jpeg", format)
	}
}

// SaveASCIIAsImage renders ASCII text and saves it as an image to outputPath.
func SaveASCIIAsImage(asciiArt, outputPath string) error {
	img, err := RenderASCII(asciiArt)
	if err != nil {
		return err
	}

	extension := strings.ToLower(filepath.Ext(outputPath))
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	if err := EncodeImage(file, img, extension); err != nil {
		return err
	}

	return nil
}
