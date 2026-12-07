package nav

import (
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type BreadcrumbItem struct {
	// Title is the item's text.
	Title string
	// OnClick makes the item a button that runs it; the last item, the current page, never is.
	OnClick func()
}

type BreadcrumbProps struct {
	// Items are the path to the current page, which is the last.
	Items []BreadcrumbItem
	// Separator is the text between items, as "/"; SeparatorIcon shows when it is empty, and a
	// chevron when both are.
	Separator     string
	SeparatorIcon *ui.SVG
}

// Breadcrumb shows the path to the current page, in description color with the current page last
// in text color, each item a button when it has OnClick.
func Breadcrumb(p BreadcrumbProps) ui.Element {
	tk := theme.SurfaceTokens()
	root := ui.Row().Label(l10n.Text("breadcrumb")).Style(
		sty.Gap(4), sty.Align(sty.Center), sty.Wrap(true), sty.FontSize(14), sty.LineHeight(1.5),
	)
	root.Children(func() {
		for i, it := range p.Items {
			last := i == len(p.Items)-1
			item := ui.Row().Style(sty.Gap(4), sty.Align(sty.Center))
			item.Children(func() {
				switch {
				case last:
					ui.Text(it.Title).Style(sty.TextColor(tk.Text), sty.FontWeight(500))
				case it.OnClick != nil:
					b := ui.ButtonBase().Style(sty.Radius(4), sty.Cursor(sty.CursorPointer), pageTransition)

					b.Style(sty.TextColor(tk.TextDescription), sty.Hover(sty.TextColor(tk.Text)))
					b.Children(func() { ui.Text(it.Title) })
					b.OnClick(func() {
						it.OnClick()
					})
				default:
					ui.Text(it.Title).Style(sty.TextColor(tk.TextDescription))
				}
				if !last {
					breadcrumbSeparator(tk, p)
				}
			})
		}
	})
	return root
}

func breadcrumbSeparator(tk *theme.Tokens, p BreadcrumbProps) {
	if p.Separator != "" {
		ui.Text(p.Separator).Style(sty.TextColor(tk.TextQuaternary))
		return
	}
	icon := p.SeparatorIcon
	if icon == nil {
		icon = lucide.ChevronRight()
	}

	ui.Icon(icon).Style(sty.FontSize(14), sty.TextColor(tk.TextQuaternary))
}
