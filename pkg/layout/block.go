package layout

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type BlockVariant int

const (
	BlockFilled BlockVariant = iota
	BlockOutlined
	BlockBorderless
)

type BlockProps struct {
	// Variant picks the surface: Filled tints it, Outlined puts it on the container color inside a
	// border, Borderless has none.
	Variant BlockVariant
	// Clickable makes the block a button with a hover treatment. Register its
	// click handler on the returned element with OnClick.
	Clickable bool
	// Shadow lifts the block with a soft layered shadow in the border colors.
	Shadow bool
}

var blockTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})

// Block is a rounded column on a Cogo surface; give it its size and children.
func Block(p BlockProps) ui.Element {
	tk := theme.SurfaceTokens()
	var b ui.Element
	if p.Clickable {
		b = ui.ButtonBase().Style(
			sty.Direction(sty.Vertical), sty.Align(sty.Stretch), sty.Justify(sty.Start),
			sty.Cursor(sty.CursorPointer),
		)
	} else {
		b = ui.Box()
	}
	b.Style(sty.Radius(tk.BorderRadius), blockTransition)
	var hover sty.Attr
	switch p.Variant {
	case BlockOutlined:
		b.Style(sty.BorderWidth(1), sty.BorderColor(tk.BorderSecondary), sty.Background(tk.BgContainer))
		hover = sty.BorderColor(tk.Border)
	case BlockBorderless:
		hover = sty.Background(tk.FillTertiary)
	default:
		b.Style(sty.Background(tk.FillTertiary))
		hover = sty.Background(tk.FillSecondary)
	}
	if p.Clickable {
		b.Style(sty.Hover(hover))
	}
	if p.Shadow {
		b.Style(sty.Shadow(
			sty.BoxShadow{Y: 1, Spread: -1, Color: tk.Border},
			sty.BoxShadow{Y: 1, Blur: 2, Spread: -.5, Color: tk.Border},
			sty.BoxShadow{Y: 2, Blur: 2, Spread: -1, Color: tk.BorderSecondary},
			sty.BoxShadow{Y: 3, Blur: 6, Spread: -4, Color: tk.BorderSecondary},
		))
	}
	return b
}
