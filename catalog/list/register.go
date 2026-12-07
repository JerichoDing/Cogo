package list

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("list/basic", Basic)
	registry.Add("list/variants", Variants)
}
