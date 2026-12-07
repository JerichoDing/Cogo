package choice

import (
	"strconv"

	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ColorPickerTrigger int

const (
	ColorTriggerSwatch ColorPickerTrigger = iota
	ColorTriggerField
	ColorTriggerChip
)

type ColorPickerProps struct {
	// Alpha adds an opacity slider and field.
	Alpha bool
	// Presets show as a grid of swatches under the inputs.
	Presets []s.Color
	// Trigger is what opens the picker: a color tile, an Input-like field with the hex value, or a
	// round chip for toolbars.
	Trigger ColorPickerTrigger
	// Size sets the trigger's size (24, 28 or 32 for the tile; Input's heights otherwise).
	Size theme.Size
	// Disabled keeps the picker from opening.
	Disabled bool
}

// ColorPicker chooses value in a panel that opens below its trigger: a saturation and brightness
// area, a hue slider, an optional alpha slider, a hex field and presets. Its value changes as the
// controls move, and the half of the compare tile showing the color it opened with brings it back.
// It returns the trigger.
func ColorPicker(value *ui.Signal[s.Color], p ColorPickerProps) ui.Element {
	tk := theme.SurfaceTokens()
	b := ui.ButtonBase().Style(s.Cursor(s.CursorPointer), s.NoShrink(true), s.AlignSelf(s.Start))
	if p.Disabled {
		b.Disabled(true).Style(s.Cursor(s.CursorNotAllowed), ui.LiveOpacity(0.5))
	}
	switch p.Trigger {
	case ColorTriggerField:
		fieldTrigger(tk, b, value, p)
	case ColorTriggerChip:
		chipTrigger(tk, b, value, p.Size)
	default:
		side := float32(28)
		switch p.Size {
		case theme.Small:
			side = 24
		case theme.Large:
			side = 32
		}
		b.Style(s.Width(side), s.Height(side), s.Radius(8), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tk.FillSecondary})).Children(func() {
			ui.Dynamic(func() { colorTile(tk, value.Get()) })
		})
	}
	ColorPopover(b, value, p)
	return b
}

// ColorPopover opens the ColorPicker panel by anchor, a button, when it is clicked, choosing
// value; ColorPicker and ColorSwatches open theirs with it.
func ColorPopover(anchor ui.Element, value *ui.Signal[s.Color], p ColorPickerProps) {
	tk := theme.SurfaceTokens()
	if p.Disabled {
		return
	}
	overlay.Popover(anchor, ui.NewSignal(false), overlay.PopoverProps{Placement: overlay.Bottom}, func() { colorPanel(tk, value, p) })
}

func colorTile(tk *theme.Tokens, col s.Color) {
	if col.A < 255 {
		checkerboard(tk, 4)
	}
	ui.Box().Style(s.Position(s.Absolute), s.Width(s.Fill), s.Height(s.Fill), s.Background(col)).IgnoreInput(true)
}

func fieldTrigger(tk *theme.Tokens, b ui.Element, value *ui.Signal[s.Color], p ColorPickerProps) {
	height, font, padL, padR, minW := float32(32), float32(14), float32(8), float32(10), float32(140)
	switch p.Size {
	case theme.Small:
		height, font, padL, padR, minW = 24, 12, 5, 8, 112
	case theme.Large:
		height, font, padL, padR, minW = 40, 16, 10, 12, 168
	}
	b.Style(s.Height(height), s.MinWidth(minW), s.Padding(0, padR, 0, padL), s.Gap(8), s.Align(s.Center), s.Radius(tk.BorderRadius), s.FontSize(font), s.TextColor(tk.Text), s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
	b.Style(s.Hover(s.BorderColor(tk.Border)))
	b.Children(func() {
		ui.Dynamic(func() {
			col := value.Get()
			ui.Box().Style(s.Width(height-12), s.Height(height-12), s.Radius(4), s.Overflow(s.Clip), s.NoShrink(true), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true})).
				Children(func() { colorTile(tk, col) })
			ui.Text(formatHex(col)).Style(s.FontFeatures("tnum"), s.SingleLine(true))
			if p.Alpha {
				ui.Text(strconv.Itoa(int(float32(col.A)/255*100+0.5))+"%").Style(s.FontFeatures("tnum"), s.TextColor(tk.TextTertiary), s.SingleLine(true))
			}
			ui.Box().Style(s.Grow(1))
			ui.Icon(lucide.ChevronDown()).Style(s.FontSize(14), s.TextColor(tk.TextTertiary))
		})
	})
}

func chipTrigger(tk *theme.Tokens, b ui.Element, value *ui.Signal[s.Color], size theme.Size) {
	height, font, padL, padR := float32(32), float32(13), float32(6), float32(11)
	switch size {
	case theme.Small:
		height, font, padL, padR = 24, 12, 4, 8
	case theme.Large:
		height, font, padL, padR = 40, 14, 8, 14
	}
	bg := tk.FillTertiary
	b.Style(s.Hover(s.Background(tk.FillSecondary)))
	b.Style(s.Height(height), s.Padding(0, padR, 0, padL), s.Gap(6), s.Align(s.Center), s.Radius(height/2), s.FontSize(font), s.TextColor(tk.Text), s.Background(bg))
	b.Children(func() {
		ui.Dynamic(func() {
			col := value.Get()
			dot := height - 2*padL - 4
			ui.Box().Style(s.Width(dot), s.Height(dot), s.Radius(dot/2), s.Overflow(s.Clip), s.NoShrink(true), s.Shadow(s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: tk.FillSecondary, Inset: true})).
				Children(func() { colorTile(tk, col) })
			ui.Text(formatHex(col)).Style(s.FontFeatures("tnum"), s.SingleLine(true))
		})
	})
}
