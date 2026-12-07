package highlighter

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("highlighter/basic", Basic)
	registry.Add("highlighter/variants", Variants)
	registry.Add("highlighter/full-featured", FullFeatured)
}
