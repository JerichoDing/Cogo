package burger

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("burger/basic", Basic)
}
