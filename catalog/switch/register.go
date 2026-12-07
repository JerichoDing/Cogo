package switchdemo

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("switch/basic", Basic)
}
