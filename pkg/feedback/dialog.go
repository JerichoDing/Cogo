package feedback

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// present delegates focus, dismissal and layer lifetime to MyGo.
func present(open *ui.Signal[bool], transition sty.Attr, mask sty.Color, build func(backdrop, panel ui.Element)) {
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		// Animate the mask color so the child panel keeps its own opacity.
		clear := sty.Of(sty.Background(mask.Alpha(0)), sty.Opacity(1))
		backdrop.Style(
			sty.Background(mask), sty.Enter(clear), sty.Exit(clear),
			ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: motion.SoftEase}, Colors: true}),
		)
		panel.Style(transition)
		build(backdrop, panel)
	})
}
