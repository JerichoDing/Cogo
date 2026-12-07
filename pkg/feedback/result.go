package feedback

import (
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ResultStatus int

const (
	ResultInfo ResultStatus = iota
	ResultSuccess
	ResultWarning
	ResultError
)

type ResultProps struct {
	// Status picks the icon and its color.
	Status ResultStatus
	// Title and SubTitle say what happened.
	Title, SubTitle string
	// Icon replaces the status's icon, without its circle.
	Icon *ui.SVG
	// Extra builds the actions below, as buttons.
	Extra func()
}

// Result shows the outcome of an operation: an icon in a tinted circle, a title, a subtitle and
// actions, centered.
func Result(p ResultProps) ui.Element {
	tk := theme.SurfaceTokens()
	glyph, fg, bg := lucide.Info(), tk.TextSecondary, tk.FillTertiary
	switch p.Status {
	case ResultSuccess:
		glyph, fg, bg = lucide.Check(), tk.Success, tk.Success.Alpha(0.12)
	case ResultWarning:
		glyph, fg, bg = lucide.TriangleAlert(), tk.Warning, tk.Warning.Alpha(0.12)
	case ResultError:
		glyph, fg, bg = lucide.X(), tk.Error, tk.Error.Alpha(0.12)
	}
	root := ui.Column().Style(sty.Gap(6), sty.Padding(16, 8), sty.Align(sty.Center), sty.Width(sty.Fill))
	root.Children(func() {
		if p.Icon != nil {
			ui.Icon(p.Icon).Style(sty.FontSize(72), sty.TextColor(fg), sty.Margin(0, 0, 12, 0))
		} else {
			ui.Row().Style(
				sty.Width(72), sty.Height(72), sty.Radius(36), sty.Align(sty.Center), sty.Justify(sty.Center),
				sty.Background(bg), sty.TextColor(fg), sty.Margin(0, 0, 12, 0), sty.NoShrink(true),
			).
				Children(func() { ui.Icon(glyph).Style(sty.FontSize(36)) })
		}
		if p.Title != "" {
			ui.Text(p.Title).Style(sty.FontSize(20), sty.FontWeight(600), sty.TextColor(tk.Text), sty.TextAlign(sty.Center))
		}
		if p.SubTitle != "" {
			ui.Text(p.SubTitle).Style(
				sty.FontSize(13), sty.TextColor(tk.TextTertiary), sty.TextAlign(sty.Center),
				sty.MaxWidth(13*0.55*36),
			)
		}
		if p.Extra != nil {
			ui.Row().Style(
				sty.Gap(8), sty.Wrap(true), sty.Justify(sty.Center), sty.Align(sty.Center),
				sty.Margin(10, 0, 0, 0),
			).Children(p.Extra)
		}
	})
	return root
}
