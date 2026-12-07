package modal

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("modal/basic", Basic)
	registry.Add("modal/texts", Texts)
}
