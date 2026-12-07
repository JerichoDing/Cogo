package feedback

import (
	"slices"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ToastType int

const (
	ToastDefault ToastType = iota
	ToastInfo
	ToastSuccess
	ToastWarning
	ToastError
	ToastLoading
)

var toastTypeNames = []string{"", "info", "success", "warning", "error", "loading"}

type ToastProps struct {
	// ID names the toast: showing one with the ID of a toast on screen changes it. ShowToast makes
	// one up when it is empty.
	ID string
	// Title and Description are what the toast says; a toast with only a Description shows it in
	// primary text.
	Title, Description string
	// Type picks the icon and its color.
	Type ToastType
	// Timeout is how long the toast shows: 5 seconds when zero, until it is closed when negative.
	// The time stops while the pointer rests on the toasts.
	Timeout time.Duration
	// Action labels a button that runs OnAction and closes the toast, as Undo.
	Action   string
	OnAction func()
}

// ShowToast shows a toast in the ToastHost and returns its ID.
func ShowToast(o ToastProps) string {
	c := ui.Current()
	timeout := o.Timeout
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	return c.AddToast(ui.Toast{
		ID: o.ID, Title: o.Title, Description: o.Description, Type: toastTypeNames[o.Type],
		Timeout: timeout, Action: o.Action, OnAction: o.OnAction,
	})
}

type ToastPlacement int

const (
	ToastBottomRight ToastPlacement = iota
	ToastBottomLeft
	ToastBottom
	ToastTopRight
	ToastTopLeft
	ToastTop
)

type ToastHostProps struct {
	// Placement is the corner, or the middle of the edge, the toasts stack in.
	Placement ToastPlacement
}

const (
	toastWidth = 360
	toastGap   = 12
	toastPeek  = 12
)

var (
	toastStack = ui.Animation{Duration: 400 * time.Millisecond, Ease: motion.ToastEase}
	toastFade  = ui.Animation{Duration: 200 * time.Millisecond, Ease: motion.EaseOut}
)

// ToastHost shows the toasts ShowToast adds; call it once in the view. The newest shows in front
// with the older ones peeking behind it, and the pointer resting on them spreads them out.
func ToastHost(p ToastHostProps) {
	tk := theme.SurfaceTokens()
	top := p.Placement >= ToastTopRight
	type metric struct {
		height *ui.Signal[float32]
		hover  *ui.Signal[bool]
	}
	entries := ui.NewSignalFunc([]*metric{}, nil)
	expanded := func() bool {
		for _, m := range entries.Get() {
			if m.hover.Get() {
				return true
			}
		}
		return false
	}
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(sty.Position(sty.Absolute), sty.Width(toastWidth), sty.MaxWidth(sty.Percent(100)), sty.Height(func() float32 {
			list := entries.Get()
			if len(list) == 0 {
				return 0
			}
			if !expanded() {
				return list[len(list)-1].height.Get() + float32(len(list)-1)*toastPeek
			}
			var h float32
			for _, m := range list {
				h += m.height.Get()
			}
			return h + toastGap*float32(len(list)-1)
		}))
		if top {
			v.Style(sty.Top(16))
		} else {
			v.Style(sty.Bottom(16))
		}
		switch p.Placement {
		case ToastBottomLeft, ToastTopLeft:
			v.Style(sty.Left(16))
		case ToastBottom, ToastTop:
			v.Style(sty.Left(sty.Percent(50)), sty.TranslatePercent(-50, 0))
		default:
			v.Style(sty.Right(16))
		}
	}, func(parts ui.ToastParts) {
		t := parts.Toast
		root := parts.Root
		m := &metric{ui.NewSignal(float32(0)), ui.NewSignal(false)}
		registered := false
		ui.OnCleanup(func() {
			list := slices.Clone(entries.Peek())
			entries.Set(slices.DeleteFunc(list, func(v *metric) bool { return v == m }))
		})
		root.OnHover(m.hover.Set)
		rest := func() []*metric {
			list := entries.Get()
			i := slices.Index(list, m)
			if i < 0 {
				return nil
			}
			return list[i+1:]
		}
		scale := ui.AnimateTo(func() float32 {
			if expanded() {
				return 1
			}
			return 1 - .05*float32(len(rest()))
		}, toastStack)
		offset := ui.AnimateTo(func() float32 {
			tail := rest()
			if len(tail) == 0 {
				return 0
			}
			var y float32
			if expanded() {
				for _, v := range tail {
					y += v.height.Get() + toastGap
				}
			} else {
				depth := float32(len(tail))
				y = depth * (toastPeek + .05*tail[len(tail)-1].height.Get())
			}
			if top {
				return y
			}
			return -y
		}, toastStack)
		height := func() float32 {
			tail := rest()
			if len(tail) > 0 && !expanded() {
				return tail[len(tail)-1].height.Get()
			}
			return m.height.Get()
		}
		opacity := ui.AnimateTo(func() float32 {
			if len(rest()) > 0 && !expanded() {
				return 0
			}
			return 1
		}, toastFade)
		root.Style(sty.Position(sty.Absolute), sty.Left(0), sty.Right(0), sty.Radius(tk.BorderRadiusLG), sty.Overflow(sty.Clip), sty.Background(tk.BgElevated), sty.TextColor(tk.Text), sty.FontSize(14), sty.Height(func() sty.Length {
			if h := height(); h > 0 {
				return sty.Px(h)
			}
			return sty.Auto
		}), sty.Y(offset.Get), sty.Scale(scale.Get))
		if top {
			root.Style(sty.Top(0), sty.Origin(.5, 0), motion.Toast(motion.Top))
		} else {
			root.Style(sty.Bottom(0), sty.Origin(.5, 1), motion.Toast(motion.Bottom))
		}
		tk.Elevate(root, theme.BoxShadowSecondary)
		body := ui.Row().Style(
			sty.Gap(12), sty.Padding(12, 16), sty.Align(sty.Start), sty.NoShrink(true),
			sty.Opacity(opacity.Get),
		)
		body.Children(func() {
			icon, color := toastIcon(tk, t.Type)
			ui.Row().Style(sty.Height(21), sty.Align(sty.Center), sty.NoShrink(true)).Children(func() {
				ui.Icon(icon()).Style(sty.FontSize(18), sty.TextColor(color))
			})
			ui.Column().Style(sty.Grow(1), sty.MinWidth(0)).Children(func() {
				ui.Row().Style(sty.Gap(8), sty.Align(sty.Start)).Children(func() {
					switch {
					case t.Title != "":
						ui.Text(t.Title).Style(sty.FontWeight(500), sty.LineHeight(1.5), sty.Grow(1))
					default:
						ui.Text(t.Description).Style(sty.LineHeight(1.5), sty.Grow(1))
					}
					toastClose(tk, parts.CloseButton())
				})
				if t.Title != "" && t.Description != "" {
					ui.Text(t.Description).Style(
						sty.FontSize(13), sty.LineHeight(1.5), sty.TextColor(tk.TextSecondary), sty.Margin(4, 0, 0, 0),
					)
				}
				if t.Action != "" {
					ui.Row().Style(sty.Justify(sty.End), sty.Margin(8, 0, 0, 0)).Children(func() {
						toastAction(tk, parts.ActionButton(), t.Action)
					})
				}
			})
		})
		bodySize := body.Size()
		ui.Watch(func() float32 { return bodySize.Get().Height }, func(h, _ float32) {
			m.height.Set(h)
			if !registered {
				registered = true
				entries.Set(append(slices.Clone(entries.Peek()), m))
			}
		})
	})
}

func toastIcon(tk *theme.Tokens, typ string) (func() *ui.SVG, sty.Color) {
	switch typ {
	case "info":
		return lucide.Info, tk.Info
	case "success":
		return lucide.CircleCheck, tk.Success
	case "warning":
		return lucide.TriangleAlert, tk.Warning
	case "error":
		return lucide.CircleX, tk.Error
	case "loading":
		return lucide.LoaderCircle, tk.TextSecondary
	}
	return lucide.Info, tk.Text
}

func toastClose(tk *theme.Tokens, b ui.Element) {
	b.Label(l10n.Text("close")).Style(
		sty.Width(20), sty.Height(20), sty.Radius(tk.BorderRadiusSM), sty.NoShrink(true),
		sty.Margin(1, 0, 0, 0), sty.Cursor(sty.CursorPointer), dialogCloseTransition,
	)
	b.Style(sty.TextColor(tk.TextSecondary), sty.Hover(sty.Background(tk.FillSecondary), sty.TextColor(tk.Text)))
	b.Children(func() { ui.Icon(lucide.X()).Style(sty.FontSize(14)) })
}

func toastAction(tk *theme.Tokens, b ui.Element, label string) {
	b.Style(
		sty.Height(28), sty.Padding(0, 12), sty.Radius(tk.BorderRadiusSM), sty.Background(tk.Primary),
		sty.Hover(sty.Background(tk.PrimaryHover)), sty.Pressed(sty.Background(tk.PrimaryActive)),
		sty.TextColor(tk.PrimaryForeground), sty.FontSize(12), sty.FontWeight(500),
		sty.Cursor(sty.CursorPointer), dialogCloseTransition,
	)
	b.Children(func() { ui.Text(label).Style(sty.SingleLine(true)) })
}
