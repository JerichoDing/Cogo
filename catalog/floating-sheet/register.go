package floatingsheet

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("floating-sheet/basic", Basic)
	registry.Add("floating-sheet/inline", Inline)
}
