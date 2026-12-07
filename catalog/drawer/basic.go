package drawer

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	settingsOpen := ui.NewSignal(false)
	mentions, digest := ui.NewSignal(true), ui.NewSignal(false)
	tk := theme.SurfaceTokens()
	action.Button("Open drawer", action.ButtonProps{Variant: action.Primary}).OnClick(func() { settingsOpen.Set(true) })
	feedback.Drawer(settingsOpen, feedback.DrawerProps{
		Title: "Notification settings",
		Footer: func() {
			action.Button("Cancel", action.ButtonProps{}).OnClick(func() { settingsOpen.Set(false) })
			action.Button("Save", action.ButtonProps{Variant: action.Primary}).OnClick(func() { settingsOpen.Set(false) })
		},
	}, func() {
		ui.Column().Style(s.Gap(16)).Children(func() {

			for _, row := range []struct {
				label string
				on    *ui.Signal[bool]
			}{{"Mentions and replies", mentions}, {"Daily digest", digest}} {
				ui.Row().Key(row.label).Children(func() {

					ui.Text(row.label).Style(s.Grow(1), s.TextColor(tk.TextSecondary))
					choice.Switch(row.on, choice.SwitchProps{}).Label(row.label)
				})
			}
		})
	})
}
