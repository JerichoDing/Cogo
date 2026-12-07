package selectdemo

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("select/basic", Basic)
	registry.Add("select/variants", Variants)
}
