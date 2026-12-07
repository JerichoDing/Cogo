package field

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SearchBarProps struct {
	// Placeholder shows while the query is empty: "Type keywords..." when empty.
	Placeholder string
	// ShortKey, written as display.Hotkey takes it ("mod+k"), focuses the search from anywhere in
	// the window, and shows as a tag at the end while the search is empty and not focused.
	ShortKey string
	// Platform names the ShortKey's keys and picks what mod means, as display.HotkeyProps's.
	Platform display.HotkeyPlatform
	// Loading spins a loader in place of the search icon.
	Loading bool
	// LoadingWhen follows a changing search status.
	LoadingWhen func() bool
	// Variant picks the surface, as Input's.
	Variant InputVariant
	// Size sets the height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
	// OnSearch runs with the query when Enter is pressed.
	OnSearch func(query string)
}

// SearchBar is an Input for a search query: a search icon before it, a button clearing the query,
// and an optional window-wide shortcut that focuses it. It returns the text input.
func SearchBar(query *ui.Signal[string], p SearchBarProps) *ui.TextInputElement {
	tk := theme.SurfaceTokens()
	placeholder := p.Placeholder
	if placeholder == "" {
		placeholder = l10n.Text("searchPlaceholder")
	}
	root := fieldRow(tk, p.Size).Style(s.Gap(4))
	var input *ui.TextInputElement
	root.Children(func() {
		ui.Dynamic(func() {
			loading := p.Loading || p.LoadingWhen != nil && p.LoadingWhen()
			glyph := lucide.Search()
			if loading {
				glyph = lucide.LoaderCircle()
			}
			icon := ui.Icon(glyph).Style(s.TextColor(tk.TextPlaceholder), s.NoShrink(true), s.Margin(0, 4, 0, 0))
			if loading {
				phase := ui.Loop(time.Second, ui.Linear)
				icon.Style(s.Rotate(func() float32 { return phase.Get() * 360 }))
			}
		})
		input = ui.TextInputBase(query).Placeholder(placeholder)
		input.Style(s.Grow(1), s.MinWidth(0), s.PlaceholderColor(tk.TextPlaceholder)).FocusRing(false)
		if mods, key, ok := display.HotkeyBinding(p.ShortKey, p.Platform); ok {
			ui.Shortcut(mods, key, func() { input.Focus() })
			input.KeyShortcuts(mods, key)
		}
		if p.OnSearch != nil {
			input.OnSubmit(func() { p.OnSearch(query.Peek()) })
		}
		ui.Show(func() bool { return query.Get() != "" }, func() {
			clear := ui.ButtonBase().Label(l10n.Text("clear")).Style(s.Width(16), s.Height(16), s.Cursor(s.CursorPointer), s.TextColor(tk.TextTertiary), s.Hover(s.TextColor(tk.TextSecondary)))
			clear.OnClick(func() {
				query.Set("")
				input.Focus()
			}).Children(func() {
				ui.Icon(lucide.CircleX()).Style(s.FontSize(14))
			})
		}, func() {
			if p.ShortKey != "" {
				ui.Show(func() bool { return !input.Focused() }, func() {
					display.Hotkey(p.ShortKey, display.HotkeyProps{Compact: true, Size: p.Size, Platform: p.Platform})
				})
			}
		})
	})
	styleField(root, p.Variant, nil, nil)
	return input
}
