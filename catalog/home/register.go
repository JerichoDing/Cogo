package home

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("home/showcase", Showcase)
}
