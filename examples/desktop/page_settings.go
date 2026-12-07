package main

import (
	"time"

	"github.com/JerichoDing/cogo/examples/desktop/locales"
	"github.com/JerichoDing/cogo/pkg/choice"
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/form"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/theme"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func languages(m locales.Messages) []field.SelectOption {
	options := []field.SelectOption{{Value: "", Label: m.SettingsLanguageSystem()}}
	for _, tag := range []string{"en", "zh-Hans"} {
		options = append(options, field.SelectOption{Value: tag, Label: i18n.Autonym(tag)})
	}
	return options
}

func settingsPage() {
	tk := theme.SurfaceTokens()
	m := tr()
	f := state.settings
	ui.Column().Style(style.Align(style.Center), style.Padding(24, 24, 128, 24)).Children(func() {
		ui.Column().Style(style.Width(720), style.MaxWidth(style.Percent(100)), style.Gap(24)).Children(func() {
			ui.Text(m.SettingsGeneral()).Style(style.FontSize(36), style.FontWeight(700), style.LineHeight(1.25))
			form.View(f, form.Props[settings]{
				Variant:             form.Borderless,
				ItemMinWidth:        272,
				ItemMinWidthPercent: 34,
				Gap:                 36,
				ChangeDebounce:      300 * time.Millisecond,
				OnValuesChange:      saveSettings,
			}, func() {
				name := form.Bind(f, &f.Values.Name)
				language := form.Bind(f, &f.Values.Language)
				notify := form.Bind(f, &f.Values.Notify)
				form.Group(f, form.GroupProps{Title: m.SettingsProfile(), Fixed: true, Extra: autoSaveHint(tk)}, func() {
					form.Field(f, form.FieldProps{Name: "name", Label: m.SettingsDisplayName(), Desc: m.SettingsDisplayNameDesc(), Required: true, Value: name}, func() {
						fill(func() {
							field.Input(name, field.InputProps{InvalidWhen: func() bool { return f.Error("name") != "" }}).Label(m.SettingsDisplayName())
						})
					})
					form.Field(f, form.FieldProps{Name: "language", Label: m.SettingsLanguage(), Desc: m.SettingsLanguageDesc(), Value: language}, func() {
						fill(func() { field.Select(language, field.SelectProps{Options: languages(m)}) })
					})
				})
				form.Group(f, form.GroupProps{Title: m.SettingsNotifications(), Fixed: true, Extra: autoSaveHint(tk)}, func() {
					form.Field(f, form.FieldProps{Name: "notify", Label: m.SettingsDesktopNotifications(), Desc: m.SettingsDesktopNotificationsDesc(), Value: notify}, func() {
						choice.Switch(notify, choice.SwitchProps{}).Label(m.SettingsDesktopNotifications())
					})
				})
			})
		})
	})
}

// field.Input and field.Select return their inner element, so the column is what stretches the
// field to the width of the form's control column.
func fill(control func()) {
	ui.Column().Style(style.AlignSelf(style.Stretch), style.Align(style.Stretch)).Children(control)
}

func saveSettings(s settings) {
	if s.Language != state.prefs.Language {
		setAppLocale(s.Language)
		state.prefs.Language = s.Language
	}
	if s.Name == "" {
		return
	}
	state.prefs = s
	state.saved.Set(true)
}

func settingsTitle() {
	ui.Text(tr().RouteSettings()).Style(style.FontWeight(500), style.Padding(0, 4, 0, 4))
}

func autoSaveHint(tk *theme.Tokens) func() {
	return func() {
		ui.Show(state.saved, func() {
			ui.Row().Style(style.Gap(4), style.Align(style.Center), style.FontSize(12), style.TextColor(tk.TextDescription)).Children(func() {
				ui.Icon(lucide.CircleCheck()).Style(style.FontSize(12))
				ui.Text(tr().SettingsSaved())
			})
		})
	}
}
