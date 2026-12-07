package draggablepanel

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("draggable-panel/basic", Basic)
	registry.Add("draggable-panel/placement", Placement)
}
