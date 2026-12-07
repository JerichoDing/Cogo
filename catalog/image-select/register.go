package imageselect

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("image-select/basic", Basic)
}
