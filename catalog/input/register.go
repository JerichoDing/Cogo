package input

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("input/basic", Basic)
	registry.Add("input/variants", Variants)
	registry.Add("input/sizes", Sizes)
}
