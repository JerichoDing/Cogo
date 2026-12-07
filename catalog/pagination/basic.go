package pagination

import (
	"github.com/JerichoDing/cogo/pkg/nav"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func Basic() {
	ui.Column().Style(s.Gap(16), s.Align(s.Center)).Children(func() {

		nav.Pagination(ui.NewSignal(1), nav.PaginationProps{Total: 50})
		nav.Pagination(ui.NewSignal(6), nav.PaginationProps{Total: 500})
	})
}
