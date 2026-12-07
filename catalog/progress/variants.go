package progress

import (
	"github.com/JerichoDing/cogo/pkg/feedback"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Variants() {
	ui.Column().Style(s.Gap(16), s.Width(360)).Children(func() {
		feedback.Progress(65, feedback.ProgressProps{Variant: feedback.ProgressSegments, ShowInfo: true})
		feedback.Progress(65, feedback.ProgressProps{Variant: feedback.ProgressSegments, Segments: 10, ShowInfo: true})
		feedback.Progress(65, feedback.ProgressProps{Variant: feedback.ProgressInset, ShowInfo: true})
	})
}
