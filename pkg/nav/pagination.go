package nav

import (
	"strconv"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type PaginationAlign int

const (
	AlignNone PaginationAlign = iota
	AlignStart
	AlignCenter
	AlignEnd
)

type PaginationProps struct {
	// Total is the number of items paged through.
	Total int
	// PageSize is how many items a page holds: 10 when zero.
	PageSize int
	// ShowLessItems shows one page on each side of the current page instead of two, and the
	// ellipses jump 3 pages instead of 5.
	ShowLessItems bool
	// ShowTotal, if set, gives the text before the pages from the total and the 1-based range of
	// items on the current page.
	ShowTotal func(total, from, to int) string
	// HideOnSinglePage hides the pager when every item fits on one page.
	HideOnSinglePage bool
	// Disabled dims the pager and keeps its pages from being chosen.
	Disabled bool
	// Size is Middle (28 DIP items) or Small (24).
	Size theme.Size
	// Align stretches the pager across its parent and puts it at the start, center or end.
	Align PaginationAlign
}

type pageItem int

const (
	ellipsisPrev pageItem = -1
	ellipsisNext pageItem = -2
)

func pageItems(current, count, buffer int) []pageItem {
	if count <= 1 {
		return []pageItem{1}
	}
	items := []pageItem{1}
	start, end := max(2, current-buffer), min(count-1, current+buffer)
	if start > 2 {
		items = append(items, ellipsisPrev)
	}
	for p := start; p <= end; p++ {
		items = append(items, pageItem(p))
	}
	if end < count-1 {
		items = append(items, ellipsisNext)
	}
	return append(items, pageItem(count))
}

var pageTransition = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond, Ease: motion.EaseOut}, Colors: true})

// Pagination pages through p.Total items, of which current.Get() is the 1-based page shown: previous and
// next buttons, the first and last pages, the pages around the current one, and ellipses between
// that jump several pages and show a double chevron under the pointer.
func Pagination(current *ui.Signal[int], p PaginationProps) ui.Element {
	tk := theme.SurfaceTokens()
	size := p.PageSize
	if size <= 0 {
		size = 10
	}
	count := max(1, (p.Total+size-1)/size)
	ui.Watch(current.Get, func(page, _ int) {
		if bounded := min(max(page, 1), count); bounded != page {
			current.Set(bounded)
		}
	})
	buffer, jump := 2, 5
	if p.ShowLessItems {
		buffer, jump = 1, 3
	}
	side, fontSize := float32(28), float32(13)
	if p.Size == theme.Small {
		side, fontSize = 24, 12
	}

	root := ui.Row().Style(sty.Gap(4), sty.Align(sty.Center)).Label(l10n.Text("pagination"))
	if p.HideOnSinglePage && count == 1 {
		return root
	}
	switch p.Align {
	case AlignStart:
		root.Style(sty.AlignSelf(sty.Stretch), sty.Justify(sty.Start))
	case AlignCenter:
		root.Style(sty.AlignSelf(sty.Stretch), sty.Justify(sty.Center))
	case AlignEnd:
		root.Style(sty.AlignSelf(sty.Stretch), sty.Justify(sty.End))
	}
	goTo := func(page int) { current.Set(min(max(page, 1), count)) }

	button := func(label string, disabled, selected func() bool) ui.Element {
		return ui.ButtonBase().Label(label).Disabled(disabled).Style(
			sty.Height(side), sty.MinWidth(side), sty.Padding(0, 6), sty.Radius(tk.BorderRadius),
			sty.Justify(sty.Center), sty.Align(sty.Center), sty.FontSize(fontSize), sty.FontWeight(500),
			sty.TextColor(tk.TextSecondary), sty.Cursor(sty.CursorPointer), pageTransition,
			sty.Hover(sty.TextColor(tk.Text), sty.Background(tk.FillTertiary)),
			sty.When(selected, sty.Background(tk.FillSecondary), sty.TextColor(tk.Text), sty.FontWeight(600)),
			sty.Disabled(sty.TextColor(tk.TextQuaternary), sty.Cursor(sty.CursorDefault)),
		)
	}
	noSelection := func() bool { return false }
	root.Children(func() {
		if p.ShowTotal != nil {
			ui.Text(func() string {
				from, to := (current.Get()-1)*size+1, min(current.Get()*size, p.Total)
				if p.Total == 0 {
					from = 0
				}
				return p.ShowTotal(p.Total, from, to)
			}).Style(sty.FontSize(12), sty.TextColor(tk.TextTertiary), sty.Margin(0, 8, 0, 0))
		}
		prev := button(l10n.Text("paginationPrevious"), func() bool { return p.Disabled || current.Get() <= 1 }, noSelection)
		prev.Children(func() { ui.Icon(lucide.ChevronLeft()).Style(sty.FontSize(fontSize + 3)) })
		prev.OnClick(func() { goTo(current.Peek() - 1) })
		pages := func() []pageItem { return pageItems(current.Get(), count, buffer) }
		ui.For(pages, func(it pageItem) pageItem { return it }, func(it pageItem) {
			if it > 0 {
				page := int(it)
				label := strconv.Itoa(page)
				b := button(label, func() bool { return p.Disabled }, func() bool { return page == current.Get() })
				b.Children(func() { ui.Text(label).Style(sty.FontFeatures("tnum")) })
				b.OnClick(func() { goTo(page) })
				return
			}
			msg, icon, step := "paginationNextPages", lucide.ChevronsRight, jump
			if it == ellipsisPrev {
				msg, icon, step = "paginationPreviousPages", lucide.ChevronsLeft, -jump
			}
			label := l10n.Format(msg, map[string]any{"count": jump})
			e := ui.ButtonBase().Label(label).Disabled(p.Disabled).Style(
				sty.Width(side), sty.Height(side), sty.Radius(tk.BorderRadius), sty.Justify(sty.Center), sty.Align(sty.Center),
				sty.TextColor(tk.TextQuaternary), sty.Hover(sty.TextColor(tk.Text)), sty.Cursor(sty.CursorPointer),
				sty.Disabled(sty.Cursor(sty.CursorDefault)))
			hover := ui.NewSignal(false)
			e.OnHover(func(in bool) { hover.Set(in && !p.Disabled) })
			e.Children(func() {
				ui.Show(hover, func() { ui.Icon(icon()).Style(sty.FontSize(14)) }, func() {
					ui.Text("•••").Style(sty.FontSize(8), sty.LetterSpacing(2), sty.Margin(0, 0, 0, 2))
				})
			})
			e.OnClick(func() { goTo(current.Peek() + step) })
		})
		next := button(l10n.Text("paginationNext"), func() bool { return p.Disabled || current.Get() >= count }, noSelection)
		next.Children(func() { ui.Icon(lucide.ChevronRight()).Style(sty.FontSize(fontSize + 3)) })
		next.OnClick(func() { goTo(current.Peek() + 1) })
	})
	return root
}
