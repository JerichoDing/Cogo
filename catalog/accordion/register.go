package accordion

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("accordion/basic", Basic)
	registry.Add("accordion/variants", Variants)
}
