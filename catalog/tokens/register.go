package tokens

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("tokens/swatches", Swatches)
}
