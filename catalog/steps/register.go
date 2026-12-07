package steps

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("steps/basic", Basic)
	registry.Add("steps/vertical", Vertical)
}
