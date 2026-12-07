package display

import (
	"math"
	"slices"
	"time"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	viewerMargin     = 24
	viewerMaxScale   = 8
	wheelSensitivity = 0.002
	zoomStep         = 1.5
	doubleClickHold  = 250 * time.Millisecond
)

var (
	openSpring = ui.Animation{Spring: ui.SpringOptions{Stiffness: 304.6, Damping: 29.67, Mass: 1}}
)

type viewerItem struct {
	src ui.ImageSource

	onDownload func(ui.ImageSource)
	thumb      ui.Element
}

type imageViewer struct {
	open        bool
	item        *viewerItem
	from        ui.Rect
	viewport    ui.Rect
	scale, x, y float32
	quarter     int
}

func (v *imageViewer) close() { v.open = false }

func (v *imageViewer) show(item *viewerItem) {
	v.item, v.scale, v.x, v.y, v.quarter = item, 1, 0, 0, 0
}

func (v *imageViewer) natural(src ui.ImageSource) (w, h float32) {
	w, h = ui.ImageSize(src)
	if v.quarter%2 != 0 {
		w, h = h, w
	}
	return w, h
}

func (v *imageViewer) fit(src ui.ImageSource) ui.Rect {
	nw, nh := v.natural(src)
	vw, vh := v.viewport.W, v.viewport.H
	if nw <= 0 || nh <= 0 || vw <= 0 || vh <= 0 {
		return v.from
	}
	s := max(min((vw-2*viewerMargin)/nw, (vh-2*viewerMargin)/nh, 1), 0)
	w, h := nw*s, nh*s
	return ui.Rect{X: (vw - w) / 2, Y: (vh - h) / 2, W: w, H: h}
}

func (v *imageViewer) zoomTo(fit ui.Rect, scale, ax, ay float32) {
	scale = min(max(scale, 1), viewerMaxScale)
	cx, cy := fit.X+fit.W/2, fit.Y+fit.H/2
	ratio := scale / v.scale
	v.x = ax - cx - ratio*(ax-cx-v.x)
	v.y = ay - cy - ratio*(ay-cy-v.y)
	v.scale = scale
	v.clampPan(fit)
}

func (v *imageViewer) clampPan(fit ui.Rect) {
	axis := func(at, center, size, view float32) float32 {
		scaled := size * v.scale
		if scaled <= view {
			return 0
		}
		return min(max(at, view-center-scaled/2), scaled/2-center)
	}
	v.x = axis(v.x, fit.X+fit.W/2, fit.W, v.viewport.W)
	v.y = axis(v.y, fit.Y+fit.H/2, fit.H, v.viewport.H)
}

func (v *imageViewer) reset() { v.scale, v.x, v.y = 1, 0, 0 }

func (v *imageViewer) rotate(by int) {
	v.quarter += by
	v.reset()
}

func lerpRect(a, b ui.Rect, t float32) ui.Rect {
	l := func(x, y float32) float32 { return x + (y-x)*t }
	return ui.Rect{X: l(a.X, b.X), Y: l(a.Y, b.Y), W: l(a.W, b.W), H: l(a.H, b.H)}
}

// buildViewer keeps the gesture surface mounted while scale, pan and rotation change.
func buildViewer(gallery *ImageGallery) {
	tk := theme.SurfaceTokens()
	c := ui.Current()
	state := gallery.viewer
	progress := ui.AnimateTo(func() float32 {
		if state.Get().open {
			return 1
		}
		return 0
	}, openSpring)
	ui.Show(func() bool { return state.Get().open || !progress.Settled() }, func() {
		ui.Overlay(func() {
			layer := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0), style.Background(func() style.Color { return tk.BgLayout.Alpha(0.9 * progress.Get()) }), style.Cursor(style.CursorDefault))
			current := func() imageViewer {
				v := state.Get()
				area := c.Size().Get()
				v.viewport = ui.Rect{W: area.Width, H: area.Height}
				return v
			}
			fit := func(v imageViewer) ui.Rect { return v.fit(v.item.src) }
			edit := func(fn func(*imageViewer)) {
				v := current()
				fn(&v)
				state.Set(v)
			}
			zoom := func(x, y, by float32) { edit(func(v *imageViewer) { v.zoomTo(fit(*v), v.scale*by, x, y) }) }
			layer.OnScroll(func(e ui.ScrollEvent) bool {
				zoom(e.X, e.Y, float32(math.Exp(float64(-e.DY*wheelSensitivity))))
				return true
			}).OnPinch(func(e ui.Pinch) { zoom(e.X, e.Y, e.Scale) })
			layer.OverlayShortcut(0, ui.KeyEscape, func() {
				edit(func(v *imageViewer) {
					if v.scale > 1.01 {
						v.reset()
					} else {
						v.close()
					}
				})
			})
			for _, k := range []struct {
				key  ui.Key
				step int
			}{{ui.KeyLeft, -1}, {ui.KeyRight, 1}} {
				layer.OverlayShortcut(0, k.key, func() {
					edit(func(v *imageViewer) {
						items := gallery.items.Peek()
						n := slices.Index(items, v.item) + k.step
						if n >= 0 && n < len(items) {
							v.show(items[n])
						}
					})
				})
			}
			var down, moved bool
			var start, last ui.Point
			var cancel func()
			ui.OnCleanup(func() {
				if cancel != nil {
					cancel()
				}
			})
			layer.OnPointer(func(e ui.PointerEvent) {
				switch e.Kind {
				case ui.PointerPress:
					down, moved = true, false
					start, last = e.Window, e.Window
				case ui.PointerMove:
					if !down {
						return
					}
					if viewerAbs(e.Window.X-start.X)+viewerAbs(e.Window.Y-start.Y) > 3 {
						moved = true
					}
					if moved {
						edit(func(v *imageViewer) {
							v.x += e.Window.X - last.X
							v.y += e.Window.Y - last.Y
							v.clampPan(fit(*v))
						})
					}
					last = e.Window
				case ui.PointerRelease:
					if !down {
						return
					}
					down = false
					if moved {
						return
					}
					v := current()
					r := fit(v)
					w, h := r.W*v.scale, r.H*v.scale
					x, y := (v.viewport.W-w)/2+v.x, (v.viewport.H-h)/2+v.y
					if e.X < x || e.X >= x+w || e.Y < y || e.Y >= y+h {
						v.close()
						state.Set(v)
						return
					}
					if cancel != nil {
						cancel()
						cancel = nil
						if v.scale > 1.01 {
							v.reset()
						} else {
							nw, _ := v.natural(v.item.src)
							v.zoomTo(r, max(2, nw/r.W), e.X, e.Y)
						}
						state.Set(v)
						return
					}
					cancel = c.After(doubleClickHold, func() {
						cancel = nil
						edit(func(v *imageViewer) {
							if v.scale <= 1.01 {
								v.close()
							}
						})
					})
				case ui.PointerCancel:
					down = false
				}
			})
			layer.Children(func() {
				ui.DynamicOn(func() *viewerItem { return state.Get().item }, func(item *viewerItem) {
					ui.Image(func() ui.ImageSource { return item.src }).Fit(ui.Cover).Label(l10n.Text("imagePreview")).PassThrough(true).Style(style.Dynamic(func() style.Attr {
						v := current()
						r := fit(v)
						w, h := r.W*v.scale, r.H*v.scale
						if v.quarter%2 != 0 {
							w, h = h, w
						}
						target := ui.Rect{X: (v.viewport.W-w)/2 + v.x, Y: (v.viewport.H-h)/2 + v.y, W: w, H: h}
						shown := lerpRect(item.thumb.Bounds(), target, progress.Get())
						return style.Of(style.Position(style.Absolute), style.Left(shown.X), style.Top(shown.Y), style.Width(shown.W), style.Height(shown.H), style.Rotate(float32(v.quarter*90)))
					}))
				})
				ui.Dynamic(func() {
					v := current()
					if v.open {
						v.chrome(tk, gallery.items.Get(), fit(v), edit)
					}
				})
			})
		})
	})
}

func viewerAbs(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}
