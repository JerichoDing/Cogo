package motion

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Side int

const (
	Bottom Side = iota
	Top
	Left
	Right
)

func preset(animation ui.Animation, exit time.Duration, ease ui.Easing, enter, leave s.Attr, flip bool) s.Attr {
	return s.Of(s.Enter(enter), s.Exit(leave), ui.Animate(&ui.Transition{
		Animation: animation, ExitDuration: exit, ExitEase: ease, Flip: flip, Opacity: true, Pose: true,
	}))
}

func offset(side []Side, value float32) s.Attr {
	if len(side) > 0 {
		switch side[0] {
		case Top:
			return s.Y(-value)
		case Left:
			return s.X(-value)
		case Right:
			return s.X(value)
		}
	}
	return s.Y(value)
}

func Popup(side ...Side) s.Attr {
	pose := s.Of(s.Opacity(0), s.Scale(0.96), offset(side, -6))
	return preset(ui.Animation{Duration: 150 * time.Millisecond, Ease: EaseOut}, 75*time.Millisecond, CSSEaseIn, pose, pose, true)
}
func Tooltip(side ...Side) s.Attr {
	pose := s.Of(s.Opacity(0), s.Scale(0.97), offset(side, -3))
	return preset(Bouncy(280*time.Millisecond), 100*time.Millisecond, ExitEase, pose, pose, true)
}
func Modal() s.Attr {
	return preset(ui.Animation{Duration: 220 * time.Millisecond, Ease: SoftEase}, 120*time.Millisecond, ExitEase, s.Of(s.Opacity(0), s.Scale(0.97)), s.Of(s.Opacity(0), s.Scale(0.98)), false)
}
func Backdrop() s.Attr {
	return preset(ui.Animation{Duration: 180 * time.Millisecond, Ease: SoftEase}, 0, nil, s.Opacity(0), s.Opacity(0), false)
}
func Drawer(from Side) s.Attr {
	var x, y float32
	switch from {
	case Top:
		y = -100
	case Left:
		x = -100
	case Right:
		x = 100
	default:
		y = 100
	}
	pose := s.TranslatePercent(x, y)
	return preset(ui.Animation{Duration: 300 * time.Millisecond, Ease: SoftEase}, 220*time.Millisecond, ExitEase, pose, pose, false)
}
func Toast(from Side) s.Attr {
	y := float32(150)
	if from == Top {
		y = -150
	}
	pose := s.Of(s.Opacity(0), s.TranslatePercent(0, y))
	return preset(ui.Animation{Duration: 400 * time.Millisecond, Ease: ToastEase}, 0, nil, pose, pose, false)
}
func Collapse() s.Attr {
	return s.Of(s.Enter(s.Height(0), s.Y(6), s.Opacity(0)), s.Exit(s.Height(0), s.Y(-6), s.Opacity(0)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: EaseOut}, Height: true, Pose: true, Opacity: true}))
}
