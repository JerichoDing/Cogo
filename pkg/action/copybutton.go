package action

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CopyButtonProps struct {
	// Variant picks the surface, as ActionIcon's.
	Variant ActionIconVariant
	// Size sets the button and icon size, as ActionIcon's.
	Size theme.Size
	// Icon replaces the copy icon.
	Icon *ui.SVG
}

const copiedFor = 2 * time.Second

// CopyButton copies content to the clipboard when clicked, and shows a check and says "Copied"
// for two seconds after.
func CopyButton(content string, p CopyButtonProps) ui.Element {
	c := ui.Current()
	b := ui.ButtonBase()
	copied := ui.NewSignal(false)
	var cancel func()
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	b.OnClick(func() {
		c.WriteClipboard(content)
		copied.Set(true)
		if cancel != nil {
			cancel()
		}
		cancel = c.After(copiedFor, func() { copied.Set(false) })
	})
	copyTitle, copiedTitle := l10n.Text("copy"), l10n.Text("copied")
	title := func() string {
		if copied.Get() {
			return copiedTitle
		}
		return copyTitle
	}
	b.Label(title).Tooltip(title)
	palette := ui.NewMemo(theme.TokensOf)
	box, radius, glyph := actionIconSize(p.Size)
	b.Style(s.Width(box), s.Height(box), s.Radius(radius), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
		tk := palette.Get()
		bg, border, fg := buttonColors(tk, actionIconSurface(p.Variant), buttonRest)
		if copied.Get() {
			bg = tk.FillSecondary
		}
		return s.Of(s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.TextColor(fg), s.Hover(s.Background(tk.FillSecondary)))
	}))
	b.Children(func() {
		ui.Dynamic(func() {
			icon := p.Icon
			if copied.Get() {
				icon = lucide.Check()
			} else if icon == nil {
				icon = lucide.Copy()
			}
			ui.Icon(icon).Style(s.FontSize(glyph))
		})
	})
	return b
}
