package field

import (
	"strconv"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type CalendarProps struct {
	// DisabledDate reports the days that cannot be chosen.
	DisabledDate func(day time.Time) bool
	// WeekStart is the first day of each week: Sunday when zero.
	WeekStart time.Weekday
	// NoToday hides the footer's Today button.
	NoToday bool
}

type calendarMode int

const (
	modeDate calendarMode = iota
	modeMonth
	modeYear
)

type calendarState struct {
	view, cursor, last time.Time
	mode               calendarMode
	init, moved        bool
	refresh            func()
}

const (
	calendarWidth = 288
	calendarBody  = calendarWidth - 24
)

// Calendar chooses a day into value from a month of days, with buttons that turn the months and
// years and views to choose a month and a year. The arrows, Page Up and Page Down move between
// days while a day has the focus, and Enter chooses one.
func Calendar(value *ui.Signal[time.Time], p CalendarProps) ui.Element {
	return calendar(value, p, nil)
}

func calendar(value *ui.Signal[time.Time], p CalendarProps, onPick func()) ui.Element {
	c := ui.Current()
	tk := theme.SurfaceTokens()
	root := ui.Column().Style(s.Width(calendarWidth), s.TextColor(tk.Text), s.NoShrink(true))
	revision := ui.NewSignal(0)
	st := &calendarState{refresh: func() { revision.Set(revision.Peek() + 1) }}
	root.Children(func() {
		ui.Dynamic(func() {
			_ = revision.Get()
			current := value.Get()
			today := dateOf(c.Now())
			if !st.init || !current.Equal(st.last) {
				at := today
				if !current.IsZero() {
					at = dateOf(current)
				}
				st.view, st.cursor, st.last, st.init = monthOf(at), at, current, true
			}
			disabled := func(d time.Time) bool { return p.DisabledDate != nil && p.DisabledDate(d) }
			choose := func(d time.Time) {
				value.Set(d)
				if onPick != nil {
					onPick()
				}
				st.last, st.cursor, st.view = d, d, monthOf(d)
			}

			calendarHeader(tk, st)
			body := ui.Column().Style(s.Padding(4, 12, 12, 12))
			body.Children(func() {
				switch st.mode {
				case modeMonth:
					pickGrid(tk, 3, 12, func(i int) (string, string, bool, bool) {
						m := time.Month(i + 1)
						name := monthName(m)
						return name, name, true, st.view.Month() == m
					}, func(i int) {
						st.view = time.Date(st.view.Year(), time.Month(i+1), 1, 0, 0, 0, 0, time.Local)
						st.mode = modeDate
						st.refresh()
					})
				case modeYear:
					start := st.view.Year()/10*10 - 1
					pickGrid(tk, 3, 12, func(i int) (string, string, bool, bool) {
						y := strconv.Itoa(start + i)
						return y, y, i > 0 && i < 11, st.view.Year() == start+i
					}, func(i int) {
						st.view = time.Date(start+i, st.view.Month(), 1, 0, 0, 0, 0, time.Local)
						st.mode = modeDate
						st.refresh()
					})
				default:
					dayGrid(tk, &current, st, p, today, disabled, choose)
				}
			})
			if !p.NoToday && st.mode == modeDate {
				ui.Row().Style(s.Justify(s.Center), s.Padding(8, 12), s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(1), s.Background(tk.FillSecondary))
					b := ui.ButtonBase().Style(s.Padding(2, 8), s.Radius(6), s.FontSize(13), s.Cursor(s.CursorPointer), optionTransition)
					if disabled(today) {
						b.Disabled(true).Style(ui.LiveOpacity(0.3), s.Cursor(s.CursorNotAllowed))
					} else {
						b.Style(s.Hover(s.Background(tk.FillTertiary)))
					}
					b.OnClick(func() {
						choose(today)
					})
					b.Children(func() { ui.Text(l10n.Text("calendarToday")) })
				})
			}
		})
	})
	return root
}

func calendarHeader(tk *theme.Tokens, st *calendarState) {
	shift := func(years, months int) {
		st.view = st.view.AddDate(years, months, 0)
		st.refresh()
	}
	ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Padding(12, 12, 4, 12)).Children(func() {
		switch st.mode {
		case modeYear:
			headerButton(tk, lucide.ChevronsLeft(), l10n.Text("calendarPreviousDecade"), func() { shift(-10, 0) })
		default:
			headerButton(tk, lucide.ChevronsLeft(), l10n.Text("calendarPreviousYear"), func() { shift(-1, 0) })
		}
		if st.mode == modeDate {
			headerButton(tk, lucide.ChevronLeft(), l10n.Text("calendarPreviousMonth"), func() { shift(0, -1) })
		}
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(4), s.Justify(s.Center), s.FontWeight(600), s.FontSize(14)).Children(func() {
			switch st.mode {
			case modeDate:
				month := func() {
					viewButton(tk, monthName(st.view.Month()), func() {
						st.mode = modeMonth
						st.refresh()
					})
				}
				monthFirst := l10n.Text("calendarMonthFirst") == "true"
				if monthFirst {
					month()
				}
				viewButton(tk, yearName(st.view.Year()), func() {
					st.mode = modeYear
					st.refresh()
				})
				if !monthFirst {
					month()
				}
			case modeMonth:
				viewButton(tk, yearName(st.view.Year()), func() {
					st.mode = modeYear
					st.refresh()
				})
			case modeYear:
				start := st.view.Year() / 10 * 10
				ui.Text(strconv.Itoa(start) + "-" + strconv.Itoa(start+9)).Style(s.Padding(2, 4))
			}
		})
		if st.mode == modeDate {
			headerButton(tk, lucide.ChevronRight(), l10n.Text("calendarNextMonth"), func() { shift(0, 1) })
		}
		switch st.mode {
		case modeYear:
			headerButton(tk, lucide.ChevronsRight(), l10n.Text("calendarNextDecade"), func() { shift(10, 0) })
		default:
			headerButton(tk, lucide.ChevronsRight(), l10n.Text("calendarNextYear"), func() { shift(1, 0) })
		}
	})
}

func monthName(m time.Month) string {
	return l10n.Format("calendarMonth", map[string]any{"month": strconv.Itoa(int(m))})
}

func yearName(y int) string {
	return l10n.Format("calendarYear", map[string]any{"year": strconv.Itoa(y)})
}

func headerButton(tk *theme.Tokens, glyph *ui.SVG, label string, do func()) {
	b := ui.ButtonBase().Key(label).Label(label).Style(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Cursor(s.CursorPointer), s.TextColor(tk.TextSecondary), optionTransition)
	b.Style(s.Hover(s.Background(tk.FillTertiary), s.TextColor(tk.Text)))
	b.OnClick(func() {
		do()
	})
	b.Children(func() { ui.Icon(glyph).Style(s.FontSize(16)) })
}

func viewButton(tk *theme.Tokens, text string, do func()) {
	b := ui.ButtonBase().Key(text).Style(s.Padding(2, 4), s.Radius(6), s.Cursor(s.CursorPointer), optionTransition)
	b.Style(s.Hover(s.TextColor(tk.Primary)))
	b.OnClick(func() {
		do()
	})
	b.Children(func() { ui.Text(text) })
}

func dayGrid(tk *theme.Tokens, value *time.Time, st *calendarState, p CalendarProps, today time.Time, disabled func(time.Time) bool, choose func(time.Time)) {
	cell := float32(calendarBody) / 7
	start := st.view.AddDate(0, 0, -int((st.view.Weekday()-p.WeekStart+7)%7))
	grid := ui.Column()
	for _, k := range []struct {
		key  ui.Key
		days int
	}{{ui.KeyLeft, -1}, {ui.KeyRight, 1}, {ui.KeyUp, -7}, {ui.KeyDown, 7}} {
		grid.OnShortcut(0, k.key, func() {
			st.cursor = st.cursor.AddDate(0, 0, k.days)
			st.view, st.moved = monthOf(st.cursor), true
			st.refresh()
		})
	}
	for _, k := range []struct {
		key    ui.Key
		months int
	}{{ui.KeyPageUp, -1}, {ui.KeyPageDown, 1}} {
		grid.OnShortcut(0, k.key, func() {
			st.cursor = st.cursor.AddDate(0, k.months, 0)
			st.view, st.moved = monthOf(st.cursor), true
			st.refresh()
		})
	}
	grid.Children(func() {
		ui.Row().Children(func() {
			for i := range 7 {
				name := l10n.Format("calendarWeekday", map[string]any{"day": strconv.Itoa((int(p.WeekStart) + i) % 7)})
				ui.Text(name).Key(i).Style(s.Width(cell), s.Height(28), s.TextAlign(s.Center), s.FontSize(12), s.TextColor(tk.TextTertiary), s.LineHeight(28.0/12))
			}
		})
		for w := range 6 {
			ui.Row().Key(w).Children(func() {
				for i := range 7 {
					d := start.AddDate(0, 0, w*7+i)
					dayCell(tk, d, cell, st, value, today, disabled(d), choose)
				}
			})
		}
	})
	st.moved = false
}

func dayCell(tk *theme.Tokens, d time.Time, width float32, st *calendarState, value *time.Time, today time.Time, off bool, choose func(time.Time)) {
	b := ui.ButtonBase().Label(d.Format("2006-01-02")).Style(s.Width(width), s.Height(36), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).FocusRing(false)
	inView := d.Month() == st.view.Month()
	chosen := !value.IsZero() && sameDay(d, *value)
	if off {
		b.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
	}
	if st.moved && sameDay(d, st.cursor) {
		b.Focus()
	}
	b.OnClick(func() {
		choose(d)
	})
	fg, bg := tk.TextQuaternary, s.Transparent
	weight := 400
	switch {
	case off:
	case chosen && inView:
		fg, bg, weight = tk.BgContainer, tk.Text, 600
	case inView:
		fg = tk.Text
	}
	if inView && sameDay(d, today) && weight < 600 {
		weight = 600
	}
	hovered := ui.NewSignal(false)
	b.OnHover(hovered.Set)
	b.Children(func() {
		inner := ui.Row().Style(s.Width(32), s.Height(32), s.Radius(16), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.TextColor(fg), s.FontSize(13), s.FontWeight(s.Weight(
			weight)), s.FontFeatures("tnum"), optionTransition)
		inner.Style(s.Dynamic(func() s.Attr {
			if b.Focused() && !chosen {
				return s.Shadow(s.BoxShadow{Inset: true, Spread: 1, Color: tk.Text})
			}
			if hovered.Get() && !off && !chosen {
				return s.Background(tk.FillTertiary)
			}
			return s.Of()
		}))
		inner.Children(func() { ui.Text(strconv.Itoa(d.Day())) })
	})
}

func pickGrid(tk *theme.Tokens, cols, n int, cellOf func(i int) (label, text string, inView, chosen bool), pick func(i int)) {
	width := float32(calendarBody) / float32(cols)
	for r := range (n + cols - 1) / cols {
		ui.Row().Key(r).Children(func() {
			for k := range cols {
				i := r*cols + k
				label, text, inView, chosen := cellOf(i)
				b := ui.ButtonBase().Key(i).Label(label).Style(s.Width(width), s.Height(52), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
				b.OnClick(func() {
					pick(i)
				})
				fg, bg := tk.Text, s.Transparent
				if !inView {
					fg = tk.TextQuaternary
				}
				switch {
				case chosen:
					fg, bg = tk.BgContainer, tk.Text

				}
				b.Style(s.Hover(s.Background(tk.FillTertiary)))
				b.Children(func() {
					ui.Row().Style(s.MinWidth(64), s.Height(36), s.Padding(0, 8, 0, 8), s.Radius(18), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.TextColor(fg), s.FontSize(14), s.FontWeight(s.Weight(
						map[bool]int{true: 600, false: 400}[chosen])), optionTransition).
						Children(func() { ui.Text(text) })
				})
			}
		})
	}
}

func dateOf(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}

func monthOf(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local) }

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}
