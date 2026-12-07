package form

import (
	"context"
	"strings"
	"time"

	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/form"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type Account struct {
	Email, Slug, Password, Confirm string
}

func checkSlug(ctx context.Context, v any) string {
	select {
	case <-ctx.Done():
		return ""
	case <-time.After(600 * time.Millisecond):
	}
	switch strings.ToLower(v.(string)) {
	case "admin", "root", "cogo":
		return "This slug is taken"
	}
	return ""
}

func Validation() {
	f := form.New(Account{})
	invalid := func(name string) bool { return f.Error(name) != "" }
	ui.Column().Style(s.Width(480)).Children(func() {
		form.View(f, form.Props[Account]{Layout: form.Vertical}, func() {
			form.Group(f, form.GroupProps{Title: "Create account"}, func() {
				email := form.Bind(f, &f.Values.Email)
				form.Field(f, form.FieldProps{Name: "email", Label: "Email", Required: true, Value: email,
					Validate: func() string {
						if !strings.Contains(f.Values.Email, "@") {
							return "Enter an email address"
						}
						return ""
					}}, func() {
					field.Input(email, field.InputProps{Placeholder: "you@example.com", InvalidWhen: func() bool { return invalid("email") }})
				})
				slug := form.Bind(f, &f.Values.Slug)
				form.Field(f, form.FieldProps{Name: "slug", Label: "Slug", Desc: "Checked against taken names as you type", Value: slug,
					ValidateOn: form.ValidateChange, ValidateAsync: checkSlug, ValidateDebounce: 300 * time.Millisecond}, func() {
					field.Input(slug, field.InputProps{Placeholder: `try "admin"`, InvalidWhen: func() bool { return invalid("slug") }})
					ui.Show(func() bool { return f.Validating("slug") }, func() { ui.Text("Checking…").Style(s.FontSize(12)) })
				})
				password := form.Bind(f, &f.Values.Password)
				form.Field(f, form.FieldProps{Name: "password", Label: "Password", Required: true, Value: password,
					Validate: func() string {
						if len(f.Values.Password) < 8 {
							return "At least 8 characters"
						}
						return ""
					}}, func() {
					field.InputPassword(password, field.InputProps{InvalidWhen: func() bool { return invalid("password") }})
				})
				confirm := form.Bind(f, &f.Values.Confirm)
				form.Field(f, form.FieldProps{Name: "confirm", Label: "Confirm password", Required: true, Value: confirm, Deps: []string{"password"},
					Validate: func() string {
						if f.Values.Confirm != f.Values.Password {
							return "The passwords differ"
						}
						return ""
					}}, func() {
					field.InputPassword(confirm, field.InputProps{InvalidWhen: func() bool { return invalid("confirm") }})
				})
			})
			form.SubmitFooter(f, form.SubmitFooterProps{Texts: form.FooterTexts{Submit: "Create account"}})
		})
	})
}
