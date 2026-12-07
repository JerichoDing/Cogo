package dropdownmenu

import (
	"github.com/JerichoDing/cogo/pkg/action"
	"github.com/JerichoDing/cogo/pkg/lucide"
	"github.com/JerichoDing/cogo/pkg/overlay"
	"github.com/egoist/mygo/ui"
)

var moreItems = []overlay.MenuItem{
	{Key: "copy-link", Label: "Copy link", Icon: lucide.Link()},
	{Key: "search", Label: "Find in page", Icon: lucide.Search(), Hotkey: "mod+f"},
}

func ActionIconTrigger() {
	moreOpen := ui.NewSignal(false)
	overlay.DropdownMenu(moreOpen, overlay.DropdownMenuProps{Items: moreItems}, func(t ui.Element) {
		action.StyleActionIcon(t, lucide.Ellipsis(), action.ActionIconProps{}).Label("More").Selected(moreOpen.Get)
	})
}
