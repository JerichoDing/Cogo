package drawer

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("drawer/basic", Basic)
	registry.Add("drawer/placement", Placement)
}
