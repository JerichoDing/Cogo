package display

import (
	"math"
	"slices"
	"strconv"

	"github.com/JerichoDing/cogo/pkg/internal/l10n"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func viewerPill(tk *theme.Tokens) ui.Element {
	return ui.Row().Style(s.Padding(4), s.Radius(999), s.Background(tk.BgLayout.Alpha(0.6)), s.Align(s.Center))
}

func (v *imageViewer) chrome(tk *theme.Tokens, items []*viewerItem, fit ui.Rect, edit func(func(*imageViewer))) {
	item := v.item
	index := slices.Index(items, item)
	if index < 0 {
		return
	}
	nw, _ := v.natural(item.src)
	natural := float32(1)
	if fit.W > 0 {
		natural = nw / fit.W
	}
	cx, cy := v.viewport.W/2, v.viewport.H/2
	icon := func(svg *ui.SVG, title string, fn func(*imageViewer)) {
		ui.ButtonBase().Label(title).Style(s.Width(36), s.Height(36), s.Radius(999), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.TextColor(tk.TextSecondary), s.Hover(s.Background(tk.FillTertiary), s.TextColor(tk.Text))).OnClick(func() { edit(fn) }).Children(func() { ui.Icon(svg).Style(s.FontSize(20)) })
	}
	viewerPill(tk).Style(s.Position(s.Absolute), s.Top(16), s.Right(16)).Children(func() { icon(lucide.X(), l10n.Text("close"), (*imageViewer).close) })
	if n := len(items); n > 1 {
		ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(16), s.Justify(s.Center)).PassThrough(true).Children(func() {
			viewerPill(tk).Style(s.Padding(4, 12)).Children(func() { ui.Text(strconv.Itoa(index+1) + " / " + strconv.Itoa(n)).Style(s.FontSize(12)) })
		})
		for _, a := range []struct {
			step  int
			edge  s.Attr
			glyph *ui.SVG
			label string
		}{{-1, s.Left(16), lucide.ChevronLeft(), "imagePrevious"}, {1, s.Right(16), lucide.ChevronRight(), "imageNext"}} {
			next := index + a.step
			if next < 0 || next >= n {
				continue
			}
			ui.Column().Style(s.Position(s.Absolute), a.edge, s.Top(0), s.Bottom(0), s.Justify(s.Center)).Children(func() {
				viewerPill(tk).Children(func() { icon(a.glyph, l10n.Text(a.label), func(v *imageViewer) { v.show(items[next]) }) })
			})
		}
	}
	ui.Row().Style(s.Position(s.Absolute), s.Bottom(16), s.Left(0), s.Right(0), s.Justify(s.Center)).Children(func() {
		viewerPill(tk).Style(s.Padding(4, 6)).Children(func() {
			icon(lucide.RotateCcw(), l10n.Text("imageRotateLeft"), func(v *imageViewer) { v.rotate(-1) })
			icon(lucide.RotateCw(), l10n.Text("imageRotateRight"), func(v *imageViewer) { v.rotate(1) })
			icon(lucide.ZoomOut(), l10n.Text("imageZoomOut"), func(v *imageViewer) { v.zoomTo(fit, v.scale/zoomStep, cx, cy) })
			ui.Row().Style(s.Width(56), s.Height(36), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Text(strconv.Itoa(int(math.Round(float64(v.scale/natural*100))))+"%").Style(s.FontSize(12), s.FontFeatures("tnum"))
			})
			icon(lucide.ZoomIn(), l10n.Text("imageZoomIn"), func(v *imageViewer) { v.zoomTo(fit, v.scale*zoomStep, cx, cy) })
			if natural > 1.001 {
				if math.Abs(float64(v.scale-natural)) > 0.01 {
					icon(lucide.Expand(), l10n.Text("imageActualSize"), func(v *imageViewer) { v.zoomTo(fit, natural, cx, cy) })
				} else {
					icon(lucide.Shrink(), l10n.Text("imageFitToScreen"), (*imageViewer).reset)
				}
			}
			if item.onDownload != nil {
				icon(lucide.Download(), l10n.Text("download"), func(*imageViewer) { item.onDownload(item.src) })
			}
		})
	})
}
