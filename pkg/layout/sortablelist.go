package layout

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/internal/gesture"
	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SortableVariant int

const (
	SortableBorderless SortableVariant = iota
	SortableFilled
	SortableOutlined
)

type SortableListProps struct {
	// Gap is the space between rows: 8 DIPs when zero.
	Gap float32
	// Variant gives each row a surface: Filled tints it and Outlined borders it, both padded.
	Variant SortableVariant
	// Overlay builds what follows the pointer for the row at index while it is dragged: the row
	// itself when nil.
	Overlay func(index int)
}

type sortState struct {
	active, over int
	keyboard     bool
	dy           float32
	bounds       []ui.Rect
}

var (
	sortShift = ui.Animation{Duration: 250 * time.Millisecond, Ease: motion.EaseOut}
)

// SortableList shows items as rows that drag into a new order by the handle each row builds: row
// gets an item and a func building its handle where it goes. key names an item for as long as it
// lives. The handle reorders from the keyboard too: Space picks the row up and drops it, the arrow
// keys move it, Escape puts it back.
func SortableList[T any](items *ui.Signal[[]T], key func(T) string, p SortableListProps, row func(item T, handle func())) ui.Element {
	tk := theme.SurfaceTokens()
	gap := p.Gap
	if gap <= 0 {
		gap = 8
	}

	list := ui.Column().Style(sty.Gap(gap), sty.AlignSelf(sty.Stretch))

	list.Children(func() {
		rows := map[string]ui.Element{}
		order := ui.NewMemoFunc(func() map[string]int {
			indices := make(map[string]int, len(items.Get()))
			for i, it := range items.Get() {
				indices[key(it)] = i
			}
			return indices
		}, nil)
		st := sortState{active: -1}
		version := ui.NewSignal(0)
		changed := func() { version.Set(version.Peek() + 1) }
		start := func(i int, keyboard bool) {
			values := items.Peek()
			st = sortState{active: i, over: i, keyboard: keyboard, bounds: make([]ui.Rect, len(values))}
			for j, it := range values {
				st.bounds[j] = rows[key(it)].LayoutBounds()
			}
			changed()
		}
		drop := func() {
			from, to := st.active, st.over
			if from < 0 {
				return
			}
			st.active = -1
			changed()
			if from == to {
				return
			}
			values := items.Peek()
			next := append([]T(nil), values...)
			if from < to {
				copy(next[from:to], next[from+1:to+1])
			} else {
				copy(next[to+1:from+1], next[to:from])
			}
			next[to] = values[from]
			items.Set(next)
		}
		ui.WatchFunc(items.Get, func(_, _ []T) {
			if st.active >= 0 {
				st.active = -1
				changed()
			}
		}, nil)
		ui.For(items, key, func(it T) {
			id := key(it)
			r := sortRow(tk, p.Variant)
			rows[id] = r
			ui.OnCleanup(func() { delete(rows, id) })
			shift := ui.AnimateTo(func() float32 { version.Get(); return sortShiftOf(&st, order.Get()[id], gap) }, sortShift)
			r.Style(sty.Y(func() float32 {
				version.Get()
				if st.active < 0 {
					return 0
				}
				return shift.Get()
			}), sty.When(func() bool { version.Get(); return st.active == order.Get()[id] }, sty.Opacity(.4)))
			r.Children(func() {
				row(it, func() {
					h := action.ActionIcon(lucide.GripVertical(), action.ActionIconProps{Size: theme.Small}).Label(l10n.Text("sortReorder")).Style(sty.Cursor(sty.CursorGrab), sty.Pressed(sty.Cursor(sty.CursorGrabbing)))
					gesture.OnDrag(h, func(dx, dy float32, on bool) {
						i := order.Peek()[id]
						if !on {
							if st.active == i && !st.keyboard {
								drop()
							}
							return
						}
						if st.active != i {
							start(i, false)
						}
						st.dy += dy
						st.over = sortOver(st.bounds, i, st.dy)
						changed()
					})
					h.OnKey(func(ev ui.KeyEvent) bool {
						i := order.Peek()[id]
						switch ev.Key {
						case ui.KeySpace, ui.KeyEnter:
							if st.active == i && st.keyboard {
								drop()
							} else if st.active < 0 {
								start(i, true)
							}
							return true
						case ui.KeyUp, ui.KeyDown, ui.KeyEscape:
							if st.active != i || !st.keyboard {
								return false
							}
							switch ev.Key {
							case ui.KeyUp:
								st.over = max(st.over-1, 0)
							case ui.KeyDown:
								st.over = min(st.over+1, len(items.Peek())-1)
							case ui.KeyEscape:
								st.active = -1
							}
							changed()
							return true
						}
						return false
					})
				})
			})
		})
		ui.Show(func() bool { version.Get(); return st.active >= 0 }, func() {
			i := st.active
			b := st.bounds[i]
			ui.Overlay(func() {
				r := sortRow(tk, p.Variant).PassThrough(true).Style(sty.Position(sty.Absolute), sty.Left(b.X), sty.Width(b.W), sty.Top(func() float32 {
					version.Get()
					if st.active < 0 {
						return b.Y
					}
					if st.keyboard {
						return sortSlotTop(&st)
					}
					return max(0, b.Y+st.dy)
				}))
				r.Children(func() {
					if p.Overlay != nil {
						p.Overlay(i)
					} else {
						row(items.Peek()[i], func() { action.ActionIcon(lucide.GripVertical(), action.ActionIconProps{Size: theme.Small}) })
					}
				})
			})
		})
	})
	return list
}

func sortRow(tk *theme.Tokens, v SortableVariant) ui.Element {
	r := ui.Row().Style(sty.Gap(4), sty.Align(sty.Center), sty.Radius(tk.BorderRadius), sty.Overflow(sty.Clip))
	switch v {
	case SortableFilled:
		r.Style(sty.Background(tk.FillTertiary), sty.Padding(4, 16, 4, 4))
	case SortableOutlined:
		r.Style(
			sty.BorderWidth(1), sty.BorderColor(tk.BorderSecondary), sty.Background(tk.BgContainer),
			sty.Padding(4, 16, 4, 4),
		)
	}
	return r
}

func sortOver(bounds []ui.Rect, active int, dy float32) int {
	center := bounds[active].Y + bounds[active].H/2 + dy
	best := active
	for i, b := range bounds {
		if abs(b.Y+b.H/2-center) < abs(bounds[best].Y+bounds[best].H/2-center) {
			best = i
		}
	}
	return best
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func sortSlotTop(st *sortState) float32 {
	a, o := st.bounds[st.active], st.bounds[st.over]
	if st.over > st.active {
		return o.Y + o.H - a.H
	}
	return o.Y
}

func sortShiftOf(st *sortState, i int, gap float32) float32 {
	if st.active < 0 || len(st.bounds) <= max(st.active, st.over, i) {
		return 0
	}
	room := st.bounds[st.active].H + gap
	switch {
	case i == st.active:
		return sortSlotTop(st) - st.bounds[st.active].Y
	case st.active < i && i <= st.over:
		return -room
	case st.over <= i && i < st.active:
		return room
	}
	return 0
}
