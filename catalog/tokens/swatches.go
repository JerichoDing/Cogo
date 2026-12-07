package tokens

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var groups = []string{"Text", "Bg", "Fill", "Border", "Primary", "Error", "Warning", "Success", "Info"}

func Swatches() {
	palette := ui.NewMemo(theme.TokensOf)
	names := theme.ColorTokenNames()
	ui.ScrollView().Style(s.AlignSelf(s.Stretch), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Gap(24), s.Padding(4)).Children(func() {
			for _, group := range groups {
				ui.Column().Style(s.Gap(12)).Children(func() {
					ui.Text(group).Style(s.FontSize(func() float32 { return palette.Get().FontSizeLG }), s.FontWeight(600))
					ui.Row().Style(s.Wrap(true), s.Gap(12)).Children(func() {
						for _, name := range names {
							if strings.HasPrefix(name, group) {
								swatch(palette, name)
							}
						}
					})
				})
			}
		})
	})
}

func swatch(palette *ui.Memo[*theme.Tokens], name string) {
	color := ui.NewMemo(func() s.Color { c, _ := palette.Get().Color(name); return c })
	small := func() float32 { return palette.Get().FontSizeSM }
	ui.Row().Key(name).Style(s.Width(216), s.Gap(10)).Children(func() {
		ui.Box().Style(s.Width(36), s.Height(36), s.Radius(func() float32 { return palette.Get().BorderRadiusSM }), s.Background(color.Get), s.BorderWidth(1), s.BorderColor(func() s.Color { return palette.Get().FillBorder() }))
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(name).Style(s.FontSize(small), s.FontWeight(500))
			ui.Text(func() string { return cssValue(color.Get()) }).Style(s.FontSize(small), s.TextColor(func() s.Color { return palette.Get().TextTertiary }))
		})
	})
}

func cssValue(c s.Color) string {
	if c.A == 255 {
		return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
	}
	alpha := strconv.FormatFloat(float64(c.A)/255, 'f', 2, 64)
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", c.R, c.G, c.B, alpha)
}
