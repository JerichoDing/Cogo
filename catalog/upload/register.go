package upload

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("upload/basic", Basic)
	registry.Add("upload/dragger", Dragger)
}
