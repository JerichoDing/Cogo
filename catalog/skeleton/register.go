package skeleton

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("skeleton/basic", Basic)
	registry.Add("skeleton/animation", Animation)
}
