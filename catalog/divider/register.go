package divider

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("divider/basic", Basic)
	registry.Add("divider/vertical", Vertical)
}
