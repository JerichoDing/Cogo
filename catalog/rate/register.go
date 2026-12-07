package rate

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("rate/basic", Basic)
	registry.Add("rate/half", Half)
}
