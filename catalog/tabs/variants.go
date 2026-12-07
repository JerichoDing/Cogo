package tabs

import (
	"github.com/JerichoDing/cogo/pkg/nav"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Variants() {
	plain := []nav.TabItem{{Label: "Overview"}, {Label: "Activity"}, {Label: "Members"}}
	ui.Column().Style(s.Gap(20), s.Width(420)).Children(func() {

		nav.Tabs(ui.NewSignal(0), nav.TabsProps{Items: plain, Size: theme.Small}, nil)
		nav.Tabs(ui.NewSignal(0), nav.TabsProps{Items: plain, Size: theme.Large}, nil)
		nav.Tabs(ui.NewSignal(0), nav.TabsProps{Items: plain, Variant: nav.TabsSquare}, nil)
		nav.Tabs(ui.NewSignal(0), nav.TabsProps{Items: plain, Variant: nav.TabsPoint}, nil)
	})
}
