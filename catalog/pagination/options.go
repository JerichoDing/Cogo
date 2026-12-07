package pagination

import (
	"fmt"

	"github.com/JerichoDing/cogo/pkg/nav"
	"github.com/JerichoDing/cogo/pkg/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Options() {
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {

		nav.Pagination(ui.NewSignal(3), nav.PaginationProps{Total: 85, PageSize: 20,
			ShowTotal: func(total, from, to int) string { return fmt.Sprintf("%d-%d of %d items", from, to, total) }})
		nav.Pagination(ui.NewSignal(10), nav.PaginationProps{Total: 500, ShowLessItems: true})
		nav.Pagination(ui.NewSignal(2), nav.PaginationProps{Total: 120, Size: theme.Small})
		nav.Pagination(ui.NewSignal(4), nav.PaginationProps{Total: 120, Disabled: true})
	})
}
