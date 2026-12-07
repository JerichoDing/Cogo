package empty

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("empty/basic", Basic)
	registry.Add("empty/page", Page)
}
