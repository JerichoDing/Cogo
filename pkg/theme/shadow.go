package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Elevation selects the shadow for a dialog, popover, menu or tooltip.
type Elevation int

const (
	BoxShadow Elevation = iota
	BoxShadowSecondary
	BoxShadowTertiary
)

type shadowLayer struct{ y, blur, spread, light, dark float32 }

var shadowLayers = map[Elevation][]shadowLayer{
	BoxShadow: {
		{40, 80, 0, 0.06, 0.09}, {20, 40, 0, 0.05, 0.08}, {10, 20, 0, 0.04, 0.06},
		{5, 10, 0, 0.03, 0.05}, {2, 4, 0, 0.02, 0.03},
	},
	BoxShadowSecondary: {
		{17.5, 23.4, 0, 0.04, 0.06}, {9.4, 12.5, 0, 0.03, 0.05}, {5.25, 7, 0, 0.02, 0.03},
		{2.8, 3.7, -2, 0.01, 0.02}, {1.2, 1.5, 0, 0.01, 0.02},
	},
	BoxShadowTertiary: {{1, 2, 0, 0.04, 0.06}, {2, 4, 0, 0.02, 0.03}},
}

// Elevate gives e the shadow of level and Cogo's one-pixel ring around it.
func (t *Tokens) Elevate(e ui.Element, level Elevation) ui.Element {
	color := func(light, dark s.Color) s.Color {
		if t.surface != nil {
			return s.LightDark(light, dark)
		}
		if t.Dark {
			return dark
		}
		return light
	}
	layers := make([]s.BoxShadow, 0, len(shadowLayers[level])+1)
	for _, l := range shadowLayers[level] {
		tint := color(s.RGBA(0, 0, 0, l.light), s.RGBA(0, 0, 0, l.dark))
		layers = append(layers, s.BoxShadow{Y: l.y, Blur: l.blur, Spread: l.spread, Color: tint})
	}
	ring := color(s.RGBA(0, 0, 0, .05), s.RGBA(255, 255, 255, .18))
	layers = append(layers, s.BoxShadow{Spread: 1, Color: ring})
	return e.Style(s.Shadow(layers[0], layers[1:]...))
}
