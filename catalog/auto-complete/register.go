package autocomplete

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("auto-complete/basic", Basic)
}
