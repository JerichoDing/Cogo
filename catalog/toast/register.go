package toast

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("toast/basic", Basic)
	registry.Add("toast/action", Action)
}
