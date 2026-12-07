package form

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/feedback"
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/form"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Profile struct {
	Name, Bio string
	Beta      bool
}

func Basic() {
	f := form.New(Profile{Name: "Ada"})
	ui.Column().Style(s.Width(600)).Children(func() {
		form.View(f, form.Props[Profile]{ItemMinWidth: 240, OnSubmit: func(p Profile) error {
			feedback.ShowToast(feedback.ToastProps{Title: "Saved " + p.Name, Type: feedback.ToastSuccess})
			return nil
		}}, func() {
			form.Group(f, form.GroupProps{Title: "Profile", Icon: lucide.Settings()}, func() {
				name := form.Bind(f, &f.Values.Name)
				form.Field(f, form.FieldProps{Name: "name", Label: "Name", Desc: "Shown to other members", Required: true, Value: name}, func() {
					field.Input(name, field.InputProps{InvalidWhen: func() bool { return f.Error("name") != "" }}).Style(s.Width(240))
				})
				bio := form.Bind(f, &f.Values.Bio)
				form.Field(f, form.FieldProps{Name: "bio", Label: "Bio", Value: bio}, func() {
					field.TextArea(bio, field.TextAreaProps{Placeholder: "Introduce yourself", MinRows: 2, MaxRows: 4}).Style(s.Width(320))
				})
			})
			form.Group(f, form.GroupProps{Title: "Labs", Icon: lucide.Sparkles()}, func() {
				beta := form.Bind(f, &f.Values.Beta)
				form.Field(f, form.FieldProps{Name: "beta", Label: "Beta features", Tag: "beta", Desc: "Enable experimental features", Value: beta}, func() {
					choice.Switch(beta, choice.SwitchProps{})
				})
			})
			form.SubmitFooter(f, form.SubmitFooterProps{})
		})
		feedback.ToastHost(feedback.ToastHostProps{})
	})
}
