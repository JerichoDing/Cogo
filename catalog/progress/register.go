package progress

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("progress/basic", Basic)
	registry.Add("progress/variants", Variants)
}
