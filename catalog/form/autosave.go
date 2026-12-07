package form

import (
	"time"

	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/form"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Agent struct {
	Name   string
	Stream bool
}

func Autosave() {
	saved := ui.NewSignal("Not changed yet")
	tk := theme.SurfaceTokens()
	ui.Row().Style(s.Gap(32), s.Align(s.Start)).Children(func() {
		ui.Column().Key("autosave").Style(s.Width(340), s.Gap(8)).Children(func() {
			f := form.New(Agent{Name: "Translator", Stream: true})
			form.View(f, form.Props[Agent]{ChangeDebounce: 500 * time.Millisecond, OnValuesChange: func(a Agent) {
				saved.Set("Saved “" + a.Name + "” at " + time.Now().Format("15:04:05"))
			}}, func() {
				form.Group(f, form.GroupProps{Title: "Auto-save"}, func() {
					name := form.Bind(f, &f.Values.Name)
					form.Field(f, form.FieldProps{Name: "name", Label: "Name", Value: name}, func() {
						field.Input(name, field.InputProps{}).Style(s.Width(160))
					})
					stream := form.Bind(f, &f.Values.Stream)
					form.Field(f, form.FieldProps{Name: "stream", Label: "Stream replies", Value: stream}, func() {
						choice.Switch(stream, choice.SwitchProps{})
					})
				})
			})

			ui.Text(saved).Style(s.FontSize(12), s.TextColor(tk.TextSecondary))
		})
		ui.Column().Key("float").Style(s.Width(340)).Children(func() {
			f := form.New(Agent{Name: "Writer"})
			form.View(f, form.Props[Agent]{OnSubmit: func(Agent) error { return nil }}, func() {
				form.Group(f, form.GroupProps{Title: "Floating footer"}, func() {
					name := form.Bind(f, &f.Values.Name)
					form.Field(f, form.FieldProps{Name: "name", Label: "Name", Desc: "Edit to show the footer", Value: name}, func() {
						field.Input(name, field.InputProps{}).Style(s.Width(160))
					})
				})
				form.SubmitFooter(f, form.SubmitFooterProps{Float: true, Texts: form.FooterTexts{Submit: "Save"}})
			})
		})
	})
}
