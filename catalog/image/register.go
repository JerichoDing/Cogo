package image

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("image/basic", Basic)
	registry.Add("image/states", States)
	registry.Add("image/gallery", Gallery)
}
