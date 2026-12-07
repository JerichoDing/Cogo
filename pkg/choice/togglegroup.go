package choice

import (
	"slices"
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ToggleGroupVariant int

const (
	ToggleOutlined ToggleGroupVariant = iota
	ToggleBorderless
	ToggleSegmented
)

type ToggleItem struct {
	// Value is what the item puts in the selection.
	Value string
	// Label is the item's text, and its name to assistive technology.
	Label string
	// Icon shows before the label; an item may have either or both.
	Icon *ui.SVG
	// Disabled keeps the item from toggling.
	Disabled bool
}

type ToggleGroupProps struct {
	// Items are the toggles, in order.
	Items []ToggleItem
	// Variant picks the look: Outlined joins the items in a border with dividers, Borderless
	// spaces them apart, Segmented puts them on a track as Segmented does.
	Variant ToggleGroupVariant
	// Size sets the item height: 24 or 28 (26 or 32 Segmented).
	Size theme.Size
	// Multiple lets any number of items be pressed; one or none is otherwise.
	Multiple bool
}

var toggleFade = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})

// ToggleGroup shows toggle buttons whose pressed values selected holds, in the order of the items.
func ToggleGroup(selected *ui.Signal[[]string], p ToggleGroupProps) ui.Element {
	tk := theme.SurfaceTokens()
	root := ui.Row().Style(s.Align(s.Center), s.AlignSelf(s.Start), s.NoShrink(true))
	switch p.Variant {
	case ToggleOutlined:
		root.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary), s.Radius(tk.BorderRadius), s.Overflow(s.Clip))
	case ToggleBorderless:
		root.Style(s.Gap(2))
	case ToggleSegmented:
		root.Style(s.Padding(3), s.Gap(4), s.Radius(tk.BorderRadiusLG), s.BorderWidth(1), s.BorderColor(tk.FillQuaternary), s.Background(tk.BgLayout))
	}

	root.Children(func() {
		for i, it := range p.Items {
			if p.Variant == ToggleOutlined && i > 0 {
				ui.Box().Key("div"+it.Value).Style(s.Width(1), s.AlignSelf(s.Stretch), s.Background(tk.BorderSecondary))
			}
			toggleItem(tk, selected, it, p)
		}
	})
	return root
}

func toggleItem(tk *theme.Tokens, selected *ui.Signal[[]string], it ToggleItem, p ToggleGroupProps) {
	isOn := func() bool { return slices.Contains(selected.Get(), it.Value) }
	b := ui.ButtonBase().Role(ui.RoleToggleButton).Checked(isOn).OnClick(func() {
		on := !isOn()
		next := []string{}
		for _, item := range p.Items {
			if (item.Value == it.Value && on) || (item.Value != it.Value && (p.Multiple || !on) && slices.Contains(selected.Peek(), item.Value)) {
				next = append(next, item.Value)
			}
		}
		selected.Set(next)
	}).Style(s.Gap(4), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer)).Unselectable().Style(toggleFade)
	if it.Disabled {
		b.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
	}
	if it.Label != "" {
		b.Label(it.Label)
	}
	if p.Variant == ToggleSegmented {
		height, padding, font := float32(32), float32(12), float32(13)
		if p.Size == theme.Small {
			height, padding, font = 26, 10, 12
		}
		b.Style(s.Height(height), s.PaddingX(padding), s.FontSize(font), s.FontWeight(500), s.Radius(tk.BorderRadius), s.TextColor(tk.TextSecondary), s.Hover(s.TextColor(tk.Text)), s.Checked(s.Background(tk.BgElevated), s.TextColor(tk.Text), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: tk.FillSecondary})))
	} else {
		height, padding := float32(28), float32(8)
		if p.Size == theme.Small {
			height, padding = 24, 6
		}
		b.Style(s.Height(height), s.PaddingX(padding), s.FontSize(12), s.TextColor(tk.TextTertiary), s.Hover(s.Background(tk.FillSecondary), s.TextColor(tk.TextSecondary)), s.Checked(s.Background(tk.FillSecondary), s.TextColor(tk.Text)))
		if p.Variant == ToggleBorderless {
			b.Style(s.Radius(tk.BorderRadius))
		}
	}
	if it.Disabled {
		b.Style(s.TextColor(tk.TextDisabled))
	}
	b.Children(func() {
		if it.Icon != nil {
			ui.Icon(it.Icon).Style(s.FontSize(16))
		}
		if it.Label != "" {
			ui.Text(it.Label).Style(s.SingleLine(true))
		}
	})
}
