package scrollarea

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("scroll-area/basic", Basic)
	registry.Add("scroll-area/horizontal", Horizontal)
}
