package colorpicker

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("color-picker/basic", Basic)
	registry.Add("color-picker/triggers", Triggers)
}
