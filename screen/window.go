package screen

import (
	gaba "github.com/BrandonKowalski/gabagool/v2/pkg/gabagool"
	"github.com/veandco/go-sdl2/sdl"
)

// gabWindow is a local alias for the opaque *internal.Window returned by
// gaba.GetWindow(). We only ever hold and pass it — we access its exported
// Renderer field and exported methods directly without importing internal.
type gabWindow = interface {
	GetWidth() int32
	GetHeight() int32
	Present()
}

// renderer returns the *sdl.Renderer from the window returned by gaba.GetWindow().
// internal.Window.Renderer is an exported field so direct access compiles fine
// even though we cannot import the internal package by path.
func renderer() *sdl.Renderer {
	return gaba.GetWindow().Renderer
}
