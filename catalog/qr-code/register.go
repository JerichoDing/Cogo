package qrcode

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("qr-code/basic", Basic)
	registry.Add("qr-code/status", Status)
}
