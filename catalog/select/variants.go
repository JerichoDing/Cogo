package selectdemo

import (
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	langs = []field.SelectOption{{Value: "en", Label: "English"}, {Value: "zh", Label: "简体中文"}, {Value: "ja", Label: "日本語"}}
)

func Variants() {
	lang := []*ui.Signal[string]{ui.NewSignal("en"), ui.NewSignal("en"), ui.NewSignal("en")}

	ui.Column().Style(s.Gap(12), s.Height(300)).Children(func() {
		for i, v := range []field.InputVariant{field.InputOutlined, field.InputFilled, field.InputBorderless} {
			field.Select(lang[i], field.SelectProps{Options: langs, Variant: v}).Style(s.Width(220))
		}
		field.Select(lang[0], field.SelectProps{Options: langs, Size: theme.Small}).Style(s.Width(220))
	})
}
