package output

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderASCII(t *testing.T) {
	asciiText := "###\n###\n###"
	img, err := RenderASCII(asciiText)
	if err != nil {
		t.Fatalf("unexpected error rendering ascii: %v", err)
	}

	if img == nil {
		t.Fatalf("expected non-nil image")
	}

	bounds := img.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		t.Errorf("invalid image bounds: %v", bounds)
	}
}

func TestRenderASCIIEmpty(t *testing.T) {
	_, err := RenderASCII("   \n\n  ")
	if err == nil {
		t.Errorf("expected error for empty ASCII, got nil")
	}
}

func TestSaveASCIIAsImage(t *testing.T) {
	tmpDir := t.TempDir()
	outPNG := filepath.Join(tmpDir, "test.png")
	outJPG := filepath.Join(tmpDir, "test.jpg")

	asciiText := "@@@@\n####\n++++"

	if err := SaveASCIIAsImage(asciiText, outPNG); err != nil {
		t.Fatalf("failed to save as PNG: %v", err)
	}

	if stat, err := os.Stat(outPNG); err != nil || stat.Size() == 0 {
		t.Errorf("PNG file was not created or empty")
	}

	if err := SaveASCIIAsImage(asciiText, outJPG); err != nil {
		t.Fatalf("failed to save as JPG: %v", err)
	}

	if stat, err := os.Stat(outJPG); err != nil || stat.Size() == 0 {
		t.Errorf("JPG file was not created or empty")
	}
}
