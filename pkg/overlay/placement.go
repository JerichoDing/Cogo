package overlay

import (
	"github.com/JerichoDing/cogo/pkg/motion"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Placement is the side of its anchor an overlay shows on. Where there is no room there, it shows
// on the opposite side.
type Placement int

const (
	Top Placement = iota
	Bottom
	Left
	Right
)

func (p Placement) side() motion.Side {
	switch p {
	case Bottom:
		return motion.Bottom
	case Left:
		return motion.Left
	case Right:
		return motion.Right
	}
	return motion.Top
}

func (p Placement) at(gap float32) ui.Placement {
	side := ui.SideTop
	switch p {
	case Bottom:
		side = ui.SideBottom
	case Right:
		side = ui.SideRight
	case Left:
		side = ui.SideLeft
	}
	return ui.Placement{Side: side, Align: sty.Center, Offset: gap}
}
