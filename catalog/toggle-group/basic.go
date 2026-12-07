package togglegroup

import (
	"slices"
	"strings"

	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	align := ui.NewSignalFunc([]string{"left"}, slices.Equal)
	format := ui.NewSignalFunc([]string{"bold"}, slices.Equal)
	ui.Column().Style(s.Gap(16)).Children(func() {
		choice.ToggleGroup(align, choice.ToggleGroupProps{Items: []choice.ToggleItem{
			{Value: "left", Icon: lucide.AlignLeft()},
			{Value: "center", Icon: lucide.AlignCenter()},
			{Value: "right", Icon: lucide.AlignRight()},
		}})
		choice.ToggleGroup(format, choice.ToggleGroupProps{Multiple: true, Items: []choice.ToggleItem{
			{Value: "bold", Icon: lucide.Bold(), Label: "Bold"},
			{Value: "italic", Icon: lucide.Italic(), Label: "Italic"},
			{Value: "underline", Icon: lucide.Underline(), Label: "Underline"},
		}})
		ui.Text(func() string {
			return "Align: " + strings.Join(align.Get(), ", ") + " · Format: " + strings.Join(format.Get(), ", ")
		}).Style(s.FontSize(12))
	})
}
