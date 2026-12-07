package action

import (
	"math"

	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ActionIconVariant int

const (
	ActionIconBorderless ActionIconVariant = iota
	ActionIconFilled
	ActionIconOutlined
)

type ActionIconProps struct {
	// Variant picks the surface: Borderless shows a fill only on hover, Filled keeps a neutral
	// fill, Outlined sits on the container with a border.
	Variant ActionIconVariant
	// Size sets the box (24, 36 or 44), corner radius and glyph size (14, 20 or 24).
	Size theme.Size
	// GlyphSize sets the glyph in DIPs, as Cogo's numeric size: the box is 1.8 times it, rounded
	// by a sixth of the box, unless BlockSize sets the box.
	GlyphSize float32
	// BlockSize sets the box in DIPs, rounded by 6, as Cogo's size object.
	BlockSize float32
	// Active keeps the hover fill, for a toggled or open state.
	Active bool
	// Danger colors the glyph with the error color.
	Danger bool
	// Title names the button for assistive technology and shows as its tooltip.
	Title string
}

func ActionIcon(svg *ui.SVG, p ActionIconProps) ui.Element {
	return StyleActionIcon(ui.ButtonBase(), svg, p)
}

// StyleActionIcon gives b, a button of any kind, as a menu's trigger (ui.MenuBase), the look of
// ActionIcon with svg.
func StyleActionIcon(b ui.Element, svg *ui.SVG, p ActionIconProps) ui.Element {
	box, radius, glyph := actionIconSize(p.Size)
	if p.GlyphSize > 0 {
		glyph = p.GlyphSize
		box = p.GlyphSize * 1.8
		radius = float32(math.Floor(float64(box / 6)))
	}
	if p.BlockSize > 0 {
		box, radius = p.BlockSize, 6
	}

	b.Style(style.Width(box), style.Height(box), style.Radius(radius), style.Cursor(style.CursorPointer), buttonTransition)
	if p.Title != "" {
		b.Label(p.Title)
		overlay.Tooltip(b, p.Title, overlay.TooltipProps{})
	}

	palette := ui.NewMemo(theme.TokensOf)
	paint := func(st buttonState) style.Attr {
		tk := palette.Get()
		bg, border, _ := buttonColors(tk, actionIconSurface(p.Variant), st)
		if p.Active {
			bg = actionIconActiveFill(tk, p.Variant, st)
		}
		return style.Of(style.Background(bg), style.BorderWidth(1), style.BorderColor(border), style.TextColor(actionIconGlyphColor(tk, p.Danger, st)))
	}
	b.Style(style.Dynamic(func() style.Attr {
		return style.Of(paint(buttonRest), style.Hover(paint(buttonHover)), style.Pressed(paint(buttonActive)))
	}))
	b.Children(func() {
		ui.Icon(svg).Style(style.FontSize(glyph))
	})
	return b
}

func actionIconSize(s theme.Size) (box, radius, glyph float32) {
	switch s {
	case theme.Small:
		return 24, 4, 14
	case theme.Large:
		return 44, 8, 24
	}
	return 36, 6, 20
}

func actionIconSurface(v ActionIconVariant) ButtonVariant {
	switch v {
	case ActionIconFilled:
		return Filled
	case ActionIconOutlined:
		return Default
	}
	return Text
}

func actionIconActiveFill(tk *theme.Tokens, v ActionIconVariant, s buttonState) style.Color {
	switch {
	case v == ActionIconFilled && s == buttonActive:
		return tk.Fill
	case v == ActionIconOutlined && s != buttonRest:
		return tk.Fill
	}
	return tk.FillSecondary
}

func actionIconGlyphColor(tk *theme.Tokens, danger bool, s buttonState) style.Color {
	if danger {
		switch s {
		case buttonActive:
			return tk.ErrorActive
		case buttonHover:
			return tk.Error
		}
		return tk.Error.Alpha(0.66)
	}
	switch s {
	case buttonActive:
		return tk.Text
	case buttonHover:
		return tk.TextSecondary
	}
	return tk.TextTertiary
}
