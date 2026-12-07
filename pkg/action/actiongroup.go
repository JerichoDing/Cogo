package action

import (
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ActionGroupItem struct {
	// Key identifies the icon in the OnSelect callback.
	Key string
	// Icon is the button's glyph; Label names it and shows as its tooltip.
	Icon  *ui.SVG
	Label string
	// Danger colors the glyph with the error color.
	Danger bool
	// Disabled keeps the icon from being clicked.
	Disabled bool
}

type ActionIconGroupVariant int

const (
	GroupFilled ActionIconGroupVariant = iota
	GroupOutlined
	GroupBorderless
)

type ActionIconGroupProps struct {
	// OnSelect receives the key of the chosen icon or menu item.
	OnSelect func(key string)
	// Items are the icons, in order.
	Items []ActionGroupItem
	// Menu, if set, adds a More icon at the end that opens a menu of these items.
	Menu []overlay.MenuItem
	// Variant picks the group's surface: Filled tints it, Outlined borders it on the container
	// color, Borderless shows a fill only under the pointer.
	Variant ActionIconGroupVariant
	// Size sets the icons' size, as ActionIcon's.
	Size theme.Size
	// Vertical stacks the icons in a column.
	Vertical bool
	// Disabled dims the group and keeps its icons and menu from being used.
	Disabled bool
	// Shadow lifts the group with a soft layered shadow in the border colors.
	Shadow bool
}

// ActionIconGroup shows icon buttons and an optional More menu on a shared surface.
func ActionIconGroup(p ActionIconGroupProps) ui.Element {
	tk := theme.SurfaceTokens()
	root := ui.Row().Style(s.Padding(2), s.Radius(tk.BorderRadius), s.Align(s.Center), s.AlignSelf(s.Start)).
		Style(buttonTransition)
	if p.Vertical {
		root.Style(s.Direction(s.Vertical))
	}
	switch p.Variant {
	case GroupOutlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Background(tk.BgContainer))
	case GroupBorderless:
		root.Style(s.Hover(s.Background(tk.FillTertiary)))
	default:
		root.Style(s.Background(tk.FillTertiary))
	}
	if p.Disabled {
		root.Style(ui.LiveOpacity(0.5), s.Cursor(s.CursorNotAllowed))
	}
	if p.Shadow {
		root.Style(s.Shadow(s.BoxShadow{Y: 1, Spread: -1, Color: tk.Border}, s.BoxShadow{Y: 1, Blur: 2, Spread: -0.5, Color: tk.Border}, s.BoxShadow{Y: 2, Blur: 2, Spread: -1, Color: tk.BorderSecondary}, s.BoxShadow{Y: 3, Blur: 6, Spread: -4, Color: tk.BorderSecondary}))
	}
	icon := ActionIconProps{Size: p.Size}
	choose := func(key string) {
		if p.OnSelect != nil {
			p.OnSelect(key)
		}
	}
	root.Children(func() {
		for _, it := range p.Items {
			ip := icon
			ip.Danger, ip.Title = it.Danger, it.Label
			ActionIcon(it.Icon, ip).Disabled(p.Disabled || it.Disabled).OnClick(func() { choose(it.Key) })
		}
		if len(p.Menu) > 0 {
			overlay.DropdownMenu(ui.NewSignal(false), overlay.DropdownMenuProps{Items: p.Menu, OnSelect: choose}, func(trigger ui.Element) {
				mp := icon
				mp.Title = l10n.Text("more")
				StyleActionIcon(trigger.Disabled(p.Disabled), lucide.Ellipsis(), mp)
			})
		}
	})
	return root
}
