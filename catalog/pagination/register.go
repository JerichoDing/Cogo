package pagination

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("pagination/basic", Basic)
	registry.Add("pagination/options", Options)
}
