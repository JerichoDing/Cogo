package autocomplete

import (
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var options = []field.AutoCompleteOption{
	{Value: "claude-opus-4", Label: "Claude Opus 4"},
	{Value: "claude-sonnet-4", Label: "Claude Sonnet 4"},
	{Value: "gpt-5", Label: "GPT-5"},
	{Value: "gemini-2.5-pro", Label: "Gemini 2.5 Pro"},
	{Value: "deepseek-r1", Label: "DeepSeek R1", Disabled: true},
}

func Basic() {
	model := ui.NewSignal("")
	ui.Column().Style(s.Gap(8), s.Width(320), s.Height(280)).Children(func() {
		field.AutoComplete(model, field.AutoCompleteProps{
			Options: options, EmptyText: "No models found", Placeholder: "Type a model name", Prefix: lucide.Bot(),
		}).Label("Model")
		ui.Text(func() string { return "Model: " + model.Get() }).Style(s.FontSize(12))
	})
}
