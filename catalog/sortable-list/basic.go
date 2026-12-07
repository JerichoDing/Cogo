package sortablelist

import (
	"slices"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/layout"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type task struct {
	id, name string
}

func Basic() {
	tk := theme.SurfaceTokens()
	root := ui.Column().Style(s.Width(360), s.Gap(16))

	variant := ui.NewSignal(0)
	tasks := ui.NewSignalFunc([]task{
		{"1", "Write the release notes"},
		{"2", "Review the open pull requests"},
		{"3", "Update the design tokens"},
		{"4", "Record the demo video"},
	}, slices.Equal)
	root.Children(func() {
		ui.Row().Children(func() {
			action.Segmented(variant, []string{"Borderless", "Filled", "Outlined"}, action.SegmentedProps{})
		})
		ui.DynamicOn(variant.Get, func(value int) {
			layout.SortableList(tasks, func(t task) string { return t.id },
				layout.SortableListProps{Gap: 4, Variant: layout.SortableVariant(value)},
				func(t task, handle func()) {
					handle()
					ui.Text(t.name).Style(s.Grow(1), s.SingleLine(true))
				})
		})
		ui.Text(func() string {
			order := ""
			for i, t := range tasks.Get() {
				if i > 0 {
					order += " · "
				}
				order += t.id
			}

			return "Order: " + order
		}).Style(s.FontSize(12), s.TextColor(tk.TextTertiary))
	})
}
