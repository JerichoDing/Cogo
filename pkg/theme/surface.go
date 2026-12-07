package theme

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SurfaceTokens returns a copy of the current configuration for a retained
// component. Surface backgrounds, fills, borders, text, and status colors in
// the returned tokens resolve at paint time. Use TokensOf for color arithmetic,
// the named color scales, and a concrete snapshot of the current appearance.
func SurfaceTokens() *Tokens {
	th := ui.Untrack(ui.Current().Theme)
	cfg := configOf(th)
	cfg.surfaceOnce.Do(func() {
		cfg.lightSurface, cfg.darkSurface = cfg.light, cfg.dark
		for _, t := range []*Tokens{&cfg.lightSurface, &cfg.darkSurface} {
			t.surface = cfg
			l, d := &cfg.light, &cfg.dark
			t.BgLayout = s.Palette.Background
			t.FillTertiary, t.FillSecondary, t.Fill = s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed
			t.Text, t.TextSecondary, t.TextQuaternary = s.Palette.Text, s.Palette.TextMuted, s.Palette.Scrollbar
			t.Primary, t.PrimaryHover, t.PrimaryActive = s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed
			t.PrimaryForeground, t.Success, t.Warning, t.Error = s.Palette.AccentText, s.Palette.Success, s.Palette.Warning, s.Palette.Danger

			t.BgContainer = s.LightDark(l.BgContainer, d.BgContainer)
			t.BgElevated = s.LightDark(l.BgElevated, d.BgElevated)
			t.BgMask = s.LightDark(l.BgMask, d.BgMask)
			t.BgTextActive = s.LightDark(l.BgTextActive, d.BgTextActive)
			t.BgTextHover = s.LightDark(l.BgTextHover, d.BgTextHover)
			t.Border = s.LightDark(l.Border, d.Border)
			t.BorderSecondary = s.LightDark(l.BorderSecondary, d.BorderSecondary)
			t.Split = s.LightDark(l.Split, d.Split)
			t.FillQuaternary = s.LightDark(l.FillQuaternary, d.FillQuaternary)
			t.TextTertiary = s.LightDark(l.TextTertiary, d.TextTertiary)
			t.TextDescription = s.LightDark(l.TextDescription, d.TextDescription)
			t.TextDisabled = s.LightDark(l.TextDisabled, d.TextDisabled)
			t.TextLabel = s.LightDark(l.TextLabel, d.TextLabel)
			t.TextPlaceholder = s.LightDark(l.TextPlaceholder, d.TextPlaceholder)
			t.Info = s.LightDark(l.Info, d.Info)
			t.ErrorBg = s.LightDark(l.ErrorBg, d.ErrorBg)
		}
	})
	t := cfg.lightSurface
	if th.Dark {
		t = cfg.darkSurface
	}
	return &t
}
