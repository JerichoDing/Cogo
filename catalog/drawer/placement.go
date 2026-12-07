package drawer

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Placement() {
	tk := theme.SurfaceTokens()
	sides := []struct {
		label     string
		placement feedback.Placement
	}{{"Left", feedback.Left}, {"Right", feedback.Right}, {"Top", feedback.Top}, {"Bottom", feedback.Bottom}}
	placementOpen := map[feedback.Placement]*ui.Signal[bool]{}
	for _, side := range sides {
		placementOpen[side.placement] = ui.NewSignal(false)
	}
	ui.Row().Style(style.Gap(12)).Children(func() {
		for _, s := range sides {

			action.Button(s.label, action.ButtonProps{}).OnClick(func() { placementOpen[s.placement].Set(true) })
		}
	})
	for _, s := range sides {
		feedback.Drawer(placementOpen[s.placement], feedback.DrawerProps{Title: s.label + " drawer", Placement: s.placement, Size: 260}, func() {

			ui.Text("Slides in from the " + s.label + " edge.").Style(style.TextColor(tk.TextSecondary))
		})
	}
}
