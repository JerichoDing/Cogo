package icon

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("icon/sizes", Sizes)
	registry.Add("icon/spin", Spin)
}
