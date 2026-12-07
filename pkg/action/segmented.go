package action

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/motion"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type SegmentedVariant int

const (
	SegmentedFilled SegmentedVariant = iota
	SegmentedOutlined
)

type SegmentedProps struct {
	// Variant picks the track: Filled sits on the layout color with a faint border, Outlined
	// has only a border.
	Variant SegmentedVariant
	// Size sets the item height (26, 32 or 36), padding and font size.
	Size theme.Size
	// Block stretches the track across its parent and shares the width between the items.
	Block bool
}

type segmentedMatch struct{ selected *ui.Signal[int] }

var segmentPress = ui.Animation{Duration: 120 * time.Millisecond, Ease: motion.EaseOut}

func Segmented(selected *ui.Signal[int], options []string, p SegmentedProps) ui.Element {
	tk := theme.SurfaceTokens()
	height, padding, fontSize := float32(32), float32(12), float32(13)
	switch p.Size {
	case theme.Small:
		height, padding, fontSize = 26, 10, 12
	case theme.Large:
		height, padding, fontSize = 36, 16, 14
	}

	match := &segmentedMatch{selected}
	indicator := tk.BgElevated
	parts := ui.SegmentedBase(selected)
	track := parts.Group.Style(s.Padding(3), s.Gap(4), s.Radius(tk.BorderRadiusLG))
	if p.Variant == SegmentedOutlined {
		track.Style(s.BorderWidth(1), s.BorderColor(tk.BorderSecondary))
		indicator = tk.FillSecondary
	} else {
		track.Style(s.Background(tk.BgLayout), s.BorderWidth(1), s.BorderColor(tk.FillQuaternary))
	}
	if p.Block {
		track.Style(s.AlignSelf(s.Stretch))
	}

	track.Children(func() {
		for i, option := range options {
			seg := parts.Segment().Style(s.Height(height), s.PaddingX(padding), s.Radius(tk.BorderRadius), s.FontSize(fontSize), s.FontWeight(500), s.Cursor(s.CursorPointer))
			if p.Block {
				seg.Style(s.Grow(1), s.Width(0))
			}
			chosen := func() bool { return selected.Get() == i }
			seg.Style(s.TextColor(tk.TextSecondary), s.Hover(s.TextColor(tk.Text)), s.Checked(s.TextColor(tk.Text)), s.Pressed(s.Scale(0.98)), ui.Animate(&ui.Transition{Animation: segmentPress, Pose: true}))
			seg.Children(func() {
				ui.Show(chosen, func() {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Radius(tk.BorderRadius), s.Background(indicator), s.ZIndex(-1), ui.Animate(&ui.Transition{Animation: motion.SwitchThumb, Match: match}))
				})
				ui.Text(option).Style(s.SingleLine(true))
			})
		}
	})
	return track
}
