package system

type SystemType string

const (
	SystemTypeBackend       SystemType = "backend"
	SystemTypeBusiness      SystemType = "business"
	SystemTypeClient        SystemType = "client"
	SystemTypeControl       SystemType = "control"
	SystemTypeData          SystemType = "data"
	SystemTypeFlow          SystemType = "flow"
	SystemTypeFrontend      SystemType = "frontend"
	SystemTypeHardware      SystemType = "hardware"
	SystemTypeInfra         SystemType = "infra"
	SystemTypeNetwork       SystemType = "network"
	SystemTypeObservability SystemType = "observability"
	SystemTypePeople        SystemType = "people"
)
