package selectdemo

import (
	"github.com/JerichoDing/cogo/pkg/field"
	"github.com/JerichoDing/cogo/pkg/lucide"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var models = []field.SelectOption{
	{Value: "opus", Label: "Claude Opus", Icon: lucide.Sparkles()},
	{Value: "sonnet", Label: "Claude Sonnet", Icon: lucide.Sparkles()},
	{Value: "haiku", Label: "Claude Haiku", Icon: lucide.Zap()},
	{Value: "legacy", Label: "Legacy model", Icon: lucide.Archive(), Disabled: true},
}

func Basic() {
	model := ui.NewSignal("")
	ui.Column().Style(s.Height(260)).Children(func() {
		field.Select(model, field.SelectProps{Options: models, Placeholder: "Select a model"}).Style(s.Width(260))
	})
}
