package togglegroup

import (
	"slices"

	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	items = []choice.ToggleItem{{Value: "list", Label: "List"}, {Value: "board", Label: "Board"}, {Value: "calendar", Label: "Calendar"}}
)

func Variants() {
	ui.Column().Style(s.Gap(16)).Children(func() {
		for _, v := range []struct {
			variant choice.ToggleGroupVariant
			size    theme.Size
		}{{choice.ToggleOutlined, theme.Middle}, {choice.ToggleBorderless, theme.Middle}, {choice.ToggleSegmented, theme.Middle}, {choice.ToggleOutlined, theme.Small}} {
			choice.ToggleGroup(ui.NewSignalFunc([]string{"list"}, slices.Equal), choice.ToggleGroupProps{Items: items, Variant: v.variant, Size: v.size})
		}
	})
}
