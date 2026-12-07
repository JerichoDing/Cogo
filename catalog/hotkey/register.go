package hotkey

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("hotkey/basic", Basic)
	registry.Add("hotkey/variants", Variants)
	registry.Add("hotkey/sizes", Sizes)
}
