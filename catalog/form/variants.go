package form

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/form"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Prefs struct {
	Sounds, Badges, Digest, Compact bool
}

func prefs(f *form.Form[Prefs], v form.Variant) {
	form.View(f, form.Props[Prefs]{Variant: v}, func() {
		form.Group(f, form.GroupProps{Title: "Notifications", Icon: lucide.Bell()}, func() {
			sounds := form.Bind(f, &f.Values.Sounds)
			form.Field(f, form.FieldProps{Name: "sounds", Label: "Sounds", Desc: "Play a sound for new messages", Value: sounds}, func() {
				choice.Switch(sounds, choice.SwitchProps{})
			})
			badges := form.Bind(f, &f.Values.Badges)
			form.Field(f, form.FieldProps{Name: "badges", Label: "Badges", Value: badges}, func() {
				choice.Switch(badges, choice.SwitchProps{})
			})
		})
		form.Group(f, form.GroupProps{Title: "Email", Icon: lucide.Mail(), DefaultCollapsed: true}, func() {
			digest := form.Bind(f, &f.Values.Digest)
			form.Field(f, form.FieldProps{Name: "digest", Label: "Weekly digest", Value: digest}, func() {
				choice.Switch(digest, choice.SwitchProps{})
			})
		})
	})
}

func Variants() {
	ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
		ui.Column().Key("filled").Style(s.Width(360)).Children(func() { prefs(form.New(Prefs{Sounds: true, Badges: true}), form.Filled) })
		ui.Column().Key("outlined").Style(s.Width(360)).Children(func() { prefs(form.New(Prefs{Digest: true}), form.Outlined) })
	})
}
