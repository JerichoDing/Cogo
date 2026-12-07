package block

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("block/basic", Basic)
}
