package field

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type DatePickerProps struct {
	// Placeholder shows while no day is chosen: "Select date" when empty.
	Placeholder string
	// Format writes the chosen day in the trigger, as time.Format takes it: "2006-01-02" when
	// empty.
	Format string
	// AllowClear adds a button that empties the value.
	AllowClear bool
	// DisabledDate reports the days that cannot be chosen, as the Calendar's.
	DisabledDate func(day time.Time) bool
	// WeekStart is the first day of each week: Sunday when zero.
	WeekStart time.Weekday
	// NoToday hides the calendar's Today button.
	NoToday bool
	// Variant picks the trigger's surface, as Input's.
	Variant InputVariant
	// Size sets the trigger's height (24, 32 or 40), padding and font size, as Input's.
	Size theme.Size
	// Disabled keeps the picker from opening.
	Disabled bool
}

// DatePicker chooses a day into value, the zero time while none is chosen, from a Calendar that
// opens below its trigger and closes once a day is chosen. It returns the trigger.
func DatePicker(value *ui.Signal[time.Time], p DatePickerProps) ui.Element {
	tk := theme.SurfaceTokens()
	format, placeholder := p.Format, p.Placeholder
	if format == "" {
		format = "2006-01-02"
	}
	if placeholder == "" {
		placeholder = l10n.Text("datePickerPlaceholder")
	}
	box := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center))
	open := ui.NewSignal(false)
	var trigger ui.Element
	box.Children(func() {
		trigger = styleFieldRow(ui.ButtonBase(), tk, p.Size).Style(s.Grow(1), s.Gap(8), s.Cursor(s.CursorPointer)).FocusRing(false)
		if p.Disabled {
			trigger.Disabled(true).Style(s.Cursor(s.CursorNotAllowed))
			box.Style(ui.LiveOpacity(0.5))
		}
		clearable := func() bool { return p.AllowClear && !value.Get().IsZero() && !p.Disabled }
		trigger.Children(func() {
			ui.Dynamic(func() {
				if value.Get().IsZero() {
					ui.Text(placeholder).Style(s.TextColor(tk.TextPlaceholder), s.Grow(1), s.SingleLine(true))
				} else {
					ui.Text(value.Get().Format(format)).Style(s.FontFeatures("tnum"), s.Grow(1), s.SingleLine(true))
				}
				icon := ui.Icon(lucide.Calendar()).Style(s.TextColor(tk.TextTertiary), s.NoShrink(true))
				if clearable() {
					icon.Style(s.Opacity(0))
				}
			})
		})
		styleField(trigger, p.Variant, nil, open.Get)
		ui.Show(clearable, func() {
			x := ui.ButtonBase().Label(l10n.Text("clear")).Style(s.Position(s.Absolute), s.Right(10), s.Top(0), s.Bottom(0), s.Width(16), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.TextColor(tk.TextTertiary))
			x.Style(s.Hover(s.TextColor(tk.TextSecondary))).OnClick(func() { value.Set(time.Time{}) })
			x.Children(func() { ui.Icon(lucide.CircleX()).Style(s.FontSize(14)) })
		})
		if p.Disabled {
			return
		}
		overlay.Popover(trigger, open, overlay.PopoverProps{Placement: overlay.Bottom}, func() {
			calendar(value, CalendarProps{DisabledDate: p.DisabledDate, WeekStart: p.WeekStart, NoToday: p.NoToday}, func() { open.Set(false) })
		})
	})
	return trigger
}
