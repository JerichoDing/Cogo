package motion

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("motion/springs", Springs)
	registry.Add("motion/presets", Presets)
}
