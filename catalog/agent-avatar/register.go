package agentavatar

import "github.com/JerichoDing/cogo/catalog/registry"

func init() {
	registry.Add("agent-avatar/basic", Basic)
	registry.Add("agent-avatar/states", States)
}
