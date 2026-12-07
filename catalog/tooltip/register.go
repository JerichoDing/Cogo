package tooltip

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("tooltip/basic", Basic)
	registry.Add("tooltip/placement", Placement)
}
