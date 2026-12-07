package tag

import (
	"fmt"

	"github.com/JerichoDing/cogo/pkg/display"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	closed := ui.NewSignal(0)
	ui.Row().Style(s.Gap(8)).Children(func() {
		display.Tag("Default", display.TagProps{})
		display.Tag("With icon", display.TagProps{Icon: lucide.Sparkles(), Color: display.TagPurple})
		display.Tag("Closable", display.TagProps{Closable: true, OnClose: func() { closed.Set(closed.Peek() + 1) }})
	})

	ui.Text(func() string { return fmt.Sprintf("Closed %d tags", closed.Get()) }).Style(s.TextColor(theme.TokensOf().TextSecondary))
}
