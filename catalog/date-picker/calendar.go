package datepicker

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/field"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func CalendarDemo() {
	picked := ui.NewSignal(time.Date(2026, time.November, 8, 0, 0, 0, 0, time.Local))
	ui.Column().Style(s.Gap(8)).Children(func() {
		field.Calendar(picked, field.CalendarProps{})
		ui.Text(func() string { return picked.Get().Format("Monday, January 2, 2006") }).Style(s.FontSize(12))
	})
}
