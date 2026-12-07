package button

import (
	"fmt"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	saved := ui.NewSignal(0)
	ui.Row().Style(s.Gap(8)).Children(func() {
		action.Button("Reset", action.ButtonProps{}).OnClick(func() { saved.Set(0) })
		action.Button("Save", action.ButtonProps{Variant: action.Primary}).OnClick(func() { saved.Set(saved.Peek() + 1) })
	})

	ui.Text(func() string { return fmt.Sprintf("Saved %d times", saved.Get()) }).Style(s.TextColor(theme.TokensOf().TextSecondary))
}
