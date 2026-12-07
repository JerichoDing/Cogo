package choice

import (
	"math"
	"strconv"
	"strings"

	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	panelWidth = 240
	thumbSize  = 14
)

type pickerState struct {
	hsv        *ui.Signal[hsva]
	hue, alpha *ui.Signal[float64]
	value      *ui.Signal[style.Color]
	original   style.Color
}

var rainbow = []ui.GradientStop{
	{Color: style.RGB(255, 0, 0), At: 0}, {Color: style.RGB(255, 255, 0), At: 1.0 / 6}, {Color: style.RGB(0, 255, 0), At: 2.0 / 6},
	{Color: style.RGB(0, 255, 255), At: 3.0 / 6}, {Color: style.RGB(0, 0, 255), At: 4.0 / 6}, {Color: style.RGB(255, 0, 255), At: 5.0 / 6},
	{Color: style.RGB(255, 0, 0), At: 1},
}

func (st *pickerState) set(h hsva) {
	st.hsv.Set(h)
	st.value.Set(h.color())
	st.hue.Set(float64(h.h))
	st.alpha.Set(float64(h.a))
}

func colorPanel(tk *theme.Tokens, value *ui.Signal[style.Color], p ColorPickerProps) {
	h := toHSV(value.Peek())
	st := &pickerState{hsv: ui.NewSignal(h), value: value, original: value.Peek(), hue: ui.NewSignal(float64(h.h)), alpha: ui.NewSignal(float64(h.a))}
	ui.Watch(value.Get, func(col, prev style.Color) {
		h := st.hsv.Peek()
		if h.color() == col {
			return
		}
		next := toHSV(col)
		if next.s == 0 || next.v == 0 {
			next.h = h.h
		}
		st.hsv.Set(next)
		st.hue.Set(float64(next.h))
		st.alpha.Set(float64(next.a))
	})
	ui.Watch(st.hue.Get, func(v, prev float64) {
		h := st.hsv.Peek()
		if h.h != float32(v) {
			h.h = float32(v)
			st.set(h)
		}
	})
	ui.Watch(st.alpha.Get, func(v, prev float64) {
		h := st.hsv.Peek()
		if h.a != float32(v) {
			h.a = float32(v)
			st.set(h)
		}
	})
	ui.Column().Style(style.Width(panelWidth), style.Gap(12)).Children(func() {
		saturationArea(st)
		ui.Row().Style(style.Gap(10), style.Align(style.Center)).Children(func() {
			ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(10)).Children(func() {
				pickerSlider(tk, l10n.Text("colorHue"), st.hue, 0, 360, func() style.Color { return hsva{st.hsv.Get().h, 1, 1, 1}.color() }, func(track ui.Element) { track.Style(ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: rainbow})) })
				if p.Alpha {
					pickerSlider(tk, l10n.Text("colorAlpha"), st.alpha, 0, 1, value.Get, func(track ui.Element) {
						track.Children(func() {
							checkerboard(tk, 4)
							ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Dynamic(func() style.Attr {
								opaque := st.hsv.Get()
								opaque.a = 1
								return ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
									{Color: opaque.color().Alpha(0), At: 0}, {Color: opaque.color(), At: 1},
								}})
							}))
						})
					})
				}
			})
			compare(tk, value, st, p.Alpha)
		})
		colorInputs(tk, value, st, p.Alpha)
		if len(p.Presets) > 0 {
			presets(tk, value, st, p.Presets)
		}
	})
}

func saturationArea(st *pickerState) {
	area := ui.ButtonBase().Label(l10n.Text("colorSaturation")).Role(ui.RoleSlider).Style(style.Width(panelWidth), style.Height(150)).
		Style(style.Radius(10), style.Cursor(style.CursorCrosshair)).FocusRing(false)
	held := false
	area.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			held = ev.Button == 0
		case ui.PointerRelease, ui.PointerCancel:
			held = false
		}
		if held {
			h := st.hsv.Peek()
			h.s, h.v = clamp01(ev.X/panelWidth), 1-clamp01(ev.Y/150)
			st.set(h)
		}
	})
	for _, k := range []struct {
		key    ui.Key
		ds, dv float32
	}{{ui.KeyLeft, -.01, 0}, {ui.KeyRight, .01, 0}, {ui.KeyUp, 0, .01}, {ui.KeyDown, 0, -.01}} {
		area.OnShortcut(0, k.key, func() {
			h := st.hsv.Peek()
			h.s, h.v = clamp01(h.s+k.ds), clamp01(h.v+k.dv)
			st.set(h)
		})
	}
	area.Style(style.Dynamic(func() style.Attr { return style.Background(hsva{st.hsv.Get().h, 1, 1, 1}.color()) }), style.Shadow(style.BoxShadow{Inset: true, Spread: 1, Color: theme.SurfaceTokens().FillSecondary}))
	area.Children(func() {
		ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Radius(10), ui.GradientFill(ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
			{Color: style.RGB(255, 255, 255), At: 0}, {Color: style.RGBA(255, 255, 255, 0), At: 1},
		}})).IgnoreInput(true)

		ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Radius(10), ui.GradientFill(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: style.RGBA(0, 0, 0, 0), At: 0}, {Color: style.RGB(0, 0, 0), At: 1},
		}})).IgnoreInput(true)

		thumb().Style(style.Dynamic(func() style.Attr {
			h := st.hsv.Get()
			h.a = 1
			return style.Of(style.Background(h.color()), style.Left(h.s*panelWidth-thumbSize/2), style.Top((1-h.v)*150-thumbSize/2))
		}))
	})
}

func thumb() ui.Element {
	t := ui.Box().Style(style.Position(style.Absolute), style.Radius(thumbSize/2), style.BorderWidth(2), style.BorderColor(style.RGB(255, 255, 255)), style.Width(thumbSize), style.Height(thumbSize)).
		IgnoreInput(true)
	t.Style(style.Shadow(style.BoxShadow{Spread: 1, Color: style.RGBA(0, 0, 0, .18)}, style.BoxShadow{Y: 1, Blur: 4, Color: style.RGBA(0, 0, 0, .3)}))
	return t
}

func pickerSlider(tk *theme.Tokens, label string, v *ui.Signal[float64], lo, hi float64, fill func() style.Color, track func(ui.Element)) {
	s := ui.SliderBase(v, lo, hi).Key(label).Label(label).Style(style.Height(thumbSize), style.Width(style.Fill), style.Padding(0, thumbSize/2, 0, thumbSize/2), style.Cursor(style.CursorPointer)).FocusRing(false)
	size := s.Size()
	s.Children(func() {
		t := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(2), style.Height(10), style.Radius(5), style.Overflow(style.Clip), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true})).IgnoreInput(true)

		track(t)
		thumb().Style(style.Top(0), style.Dynamic(func() style.Attr {
			return style.Of(style.Background(fill()), style.Left(float32((v.Get()-lo)/(hi-lo))*(size.Get().Width-thumbSize)))
		}))
	})
}

func checkerboard(tk *theme.Tokens, cell float32) {
	ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill)).IgnoreInput(true).Draw(func(pt *ui.Painter, r ui.Rect) {
		for y := float32(0); y < r.H; y += cell {
			for x := float32(0); x < r.W; x += cell {
				if int(x/cell+y/cell)%2 == 0 {
					pt.Fill(ui.Rect{X: r.X + x, Y: r.Y + y, W: min(cell, r.W-x), H: min(cell, r.H-y)}, tk.FillSecondary, 0)
				}
			}
		}
	})
}

func compare(tk *theme.Tokens, value *ui.Signal[style.Color], st *pickerState, alpha bool) {
	h := float32(28)
	if alpha {
		h = 30
	}
	ui.Column().Style(style.Width(28), style.Height(h), style.Radius(8), style.Overflow(style.Clip), style.NoShrink(true), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true})).Children(func() {
		checkerboard(tk, 4)
		ui.Column().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			restore := ui.ButtonBase().Label(l10n.Text("colorRestore")).Style(style.Grow(1), style.Width(style.Fill), style.Background(st.original), style.Cursor(style.CursorPointer))
			restore.OnClick(func() {
				value.Set(st.original)
			})
			ui.Box().Style(style.Grow(1), style.Width(style.Fill), style.Dynamic(func() style.Attr { return style.Background(value.Get()) }))
		})
	})
}

func colorInputs(tk *theme.Tokens, value *ui.Signal[style.Color], st *pickerState, alpha bool) {
	ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
			text := ui.NewSignal(formatHex(value.Peek()))
			el := field.Input(text, field.InputProps{Size: theme.Small})
			el.Label("Hex").Style(style.FontFeatures("tnum"))
			commit := func() {
				v := text.Peek()
				if col, ok := parseHex(v); ok {
					if alpha && len(strings.TrimPrefix(strings.TrimSpace(v), "#")) <= 6 {
						col.A = value.Peek().A
					}
					value.Set(col)
				}
				text.Set(formatHex(value.Peek()))
			}
			el.OnSubmit(commit)
			el.OnFocus(func(focused bool) {
				if !focused {
					commit()
				}
			})
			ui.Watch(value.Get, func(col, prev style.Color) { text.Set(formatHex(col)) })
		})
		if alpha {
			ui.Box().Style(style.Width(52), style.NoShrink(true)).Children(func() {
				asText := func(col style.Color) string { return strconv.Itoa(int(float32(col.A)/255*100 + .5)) }
				text := ui.NewSignal(asText(value.Peek()))
				el := field.Input(text, field.InputProps{Size: theme.Small})
				el.Label(l10n.Text("colorAlphaPercent")).Style(style.FontFeatures("tnum"))
				commit := func() {
					if n, err := strconv.Atoi(strings.TrimSuffix(strings.TrimSpace(text.Peek()), "%")); err == nil {
						h := st.hsv.Peek()
						h.a = clamp01(float32(n) / 100)
						st.set(h)
					}
					text.Set(asText(value.Peek()))
				}
				el.OnSubmit(commit)
				el.OnFocus(func(focused bool) {
					if !focused {
						commit()
					}
				})
				ui.Watch(value.Get, func(col, prev style.Color) { text.Set(asText(col)) })
			})
		}
	})
}

func presets(tk *theme.Tokens, value *ui.Signal[style.Color], st *pickerState, colors []style.Color) {
	ui.Column().Style(style.Gap(8)).Children(func() {
		ui.Box().Style(style.Height(1), style.Width(style.Fill), style.Background(tk.BorderSecondary), style.Margin(0, 0, 4, 0))
		ui.Text(l10n.Text("colorPresets")).Style(style.FontSize(11), style.FontWeight(500), style.TextColor(tk.TextTertiary), style.Padding(0, 2))
		cell := float32(math.Floor((panelWidth-8*5)/9*100)) / 100
		ui.Row().Style(style.Wrap(true), style.Gap(5)).Children(func() {
			for i, col := range colors {
				b := ui.ButtonBase().Key(i).Label(formatHex(col)).Style(style.Width(cell), style.Height(cell), style.Radius(6), style.Overflow(style.Clip), style.Background(col), style.Cursor(style.CursorPointer), style.Shadow(style.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true}))
				b.Style(style.Dynamic(func() style.Attr {
					if value.Get() == col {
						return style.Shadow(style.BoxShadow{Spread: 2, Color: tk.BgElevated}, style.BoxShadow{Spread: 3.5, Color: tk.Text})
					}
					return style.Of()
				}))
				b.OnClick(func() { value.Set(col) })
			}
		})
	})
}

func clamp01(v float32) float32 { return min(max(v, 0), 1) }
