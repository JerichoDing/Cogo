package radio

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("radio/basic", Basic)
	registry.Add("radio/vertical", Vertical)
}
