package inputpassword

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("input-password/basic", Basic)
}
