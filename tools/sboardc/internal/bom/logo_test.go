package bom

import (
	"bytes"
	"image"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestLogoEmbed(t *testing.T) {
	if len(logoPNG) < 8 {
		t.Fatalf("logo embed empty or too small: %d bytes", len(logoPNG))
	}
	if string(logoPNG[:8]) != "\x89PNG\r\n\x1a\n" {
		t.Fatalf("logo embed is not PNG: %q", logoPNG[:8])
	}
	if _, _, err := image.DecodeConfig(bytes.NewReader(logoPNG)); err != nil {
		t.Fatalf("image.DecodeConfig: %v", err)
	}
	f := excelize.NewFile()
	if err := f.AddPictureFromBytes("Sheet1", "A1", &excelize.Picture{
		Extension: ".png",
		File:      logoPNG,
		Format: &excelize.GraphicOptions{
			ScaleX:          0.12,
			ScaleY:          0.12,
			Positioning:     "oneCell",
			OffsetX:         8,
			OffsetY:         4,
			LockAspectRatio: true,
		},
	}); err != nil {
		t.Fatalf("AddPictureFromBytes with options: %v", err)
	}
}
