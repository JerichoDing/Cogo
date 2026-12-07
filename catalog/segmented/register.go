package segmented

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("segmented/basic", Basic)
	registry.Add("segmented/variants", Variants)
}
