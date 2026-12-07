package spin

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("spin/basic", Basic)
	registry.Add("spin/content", Content)
}
