package searchbar

import (
	"github.com/JerichoDing/cogo/pkg/field"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	query := ui.NewSignal("")
	filter := ui.NewSignal("")
	last := ui.NewSignal("nothing yet")
	ui.Column().Style(s.Gap(12), s.Width(360)).Children(func() {
		field.SearchBar(query, field.SearchBarProps{
			ShortKey:    "mod+k",
			Placeholder: "Search agents...",
			OnSearch:    last.Set,
		}).Label("Search agents")
		field.SearchBar(filter, field.SearchBarProps{Variant: field.InputFilled, LoadingWhen: func() bool { return filter.Get() != "" }}).Label("Filter")
		ui.Text(func() string { return "Searched: " + last.Get() }).Style(s.FontSize(12))
	})
}
