package badge

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("badge/basic", Basic)
	registry.Add("badge/status", Status)
}
