package checkbox

import (
	"github.com/JerichoDing/cogo/pkg/choice"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Group() {
	fruits := []struct {
		name    string
		checked *ui.Signal[bool]
	}{{"Apple", ui.NewSignal(true)}, {"Banana", ui.NewSignal(false)}, {"Cherry", ui.NewSignal(false)}}
	count := ui.NewMemo(func() int {
		n := 0
		for _, f := range fruits {
			if f.checked.Get() {
				n++
			}
		}
		return n
	})
	all := ui.NewSignal(false)
	ui.Watch(count.Get, func(n, _ int) { all.Set(n == len(fruits)) })
	ui.Column().Style(s.Gap(10)).Children(func() {
		choice.Checkbox(all, "All fruits", choice.CheckboxProps{IndeterminateWhen: func() bool { n := count.Get(); return n > 0 && n < len(fruits) }}).OnChange(func() {
			value := all.Peek()
			for _, f := range fruits {
				f.checked.Set(value)
			}
		})
		ui.Row().Style(s.Gap(16), s.PaddingX(24)).Children(func() {
			for _, f := range fruits {
				choice.Checkbox(f.checked, f.name, choice.CheckboxProps{})
			}
		})
	})
}
