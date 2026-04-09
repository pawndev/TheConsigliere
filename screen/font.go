package screen

import (
	"fmt"
	"os"

	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"

	_ "embed"
)

//go:embed embedded_fonts/HackGenConsoleNF-Bold.ttf
var defaultFont []byte

// macFontPaths lists candidate monospace TTF paths on macOS.
var macFontPaths = []string{
	"/System/Library/Fonts/Supplemental/Courier New.ttf",
	"/System/Library/Fonts/Courier.ttc",
	"/Library/Fonts/Courier New.ttf",
}

// openSystemFont tries in order:
//  1. FALLBACK_FONT env var (same variable gabagool uses)
//  2. Known macOS system font paths
//  3. Gabagool's embedded default font
func openSystemFont(size int) (*ttf.Font, error) {
	if path := os.Getenv("FALLBACK_FONT"); path != "" {
		if font, err := ttf.OpenFont(path, size); err == nil {
			return font, nil
		}
	}

	for _, path := range macFontPaths {
		if font, err := ttf.OpenFont(path, size); err == nil {
			return font, nil
		}
	}

	if len(defaultFont) > 0 {
		return openFontFromBytes(defaultFont, size)
	}

	return nil, fmt.Errorf("no usable font found; set FALLBACK_FONT to a TTF path")
}

func openFontFromBytes(b []byte, size int) (*ttf.Font, error) {
	rw, err := sdl.RWFromMem(b)
	if err != nil {
		return nil, fmt.Errorf("RWFromMem: %w", err)
	}
	// freesrc=1: SDL_ttf takes ownership of rw and frees it when the font closes.
	// On error we must free it ourselves.
	font, err := ttf.OpenFontRW(rw, 1, size)
	if err != nil {
		rw.Close()
		return nil, fmt.Errorf("OpenFontRW: %w", err)
	}
	return font, nil
}
