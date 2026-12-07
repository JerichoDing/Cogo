package inputotp

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("input-otp/basic", Basic)
}
