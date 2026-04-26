package node

import (
	"encoding/json"
	"fmt"
)

func DecodeProperties(t NodeType, raw json.RawMessage) (NodeProperties, error) {
	if raw == nil {
		return nil, nil
	}
	switch t {
	case NodeTypeBackend:
		var p BackendProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeEndpoint:
		var p EndpointProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeFunction:
		var p FunctionProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeJob:
		var p JobProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeModule:
		var p ModuleProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeService:
		var p ServiceProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeUseCase:
		var p UseCaseProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCompany:
		var p CompanyProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeBusinessUnit:
		var p BusinessUnitProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeProduct:
		var p ProductProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeFeature:
		var p FeatureProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCapability:
		var p CapabilityProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeClient:
		var p ClientProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeConfig:
		var p ConfigProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeSecret:
		var p SecretProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeToggle:
		var p ToggleProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeEnvVar:
		var p EnvVarProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeDatabase:
		var p DatabaseProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeTable:
		var p TableProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeColumn:
		var p ColumnProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeSchema:
		var p SchemaProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeEntity:
		var p EntityProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeData:
		var p DataProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeDTO:
		var p DTOProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeFlow:
		var p FlowProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCall:
		var p CallProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeEvent:
		var p EventProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeQueue:
		var p QueueProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeFlowControl:
		var p FlowControlProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeDataTransform:
		var p DataTransformProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeApp:
		var p AppProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypePlatform:
		var p PlatformProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeScreen:
		var p ScreenProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeComponent:
		var p ComponentProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeUIEvent:
		var p UIEventProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeState:
		var p StateProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCloudProvider:
		var p CloudProviderProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCloudAccount:
		var p CloudAccountProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCloudRegion:
		var p CloudRegionProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeNamespace:
		var p NamespaceProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeVM:
		var p VMProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCloudEnv:
		var p CloudEnvProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCluster:
		var p ClusterProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeNetwork:
		var p NetworkProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeSubnet:
		var p SubnetProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeGateway:
		var p GatewayProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeLoadBalancer:
		var p LoadBalancerProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeVPN:
		var p VPNProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeFirewall:
		var p FirewallProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeDNS:
		var p DNSProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeTrace:
		var p TraceProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeLog:
		var p LogProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeMetric:
		var p MetricProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeSpan:
		var p SpanProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeAlert:
		var p AlertProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeCrew:
		var p CrewProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeTeam:
		var p TeamProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeSquad:
		var p SquadProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypePerson:
		var p PersonProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeHardware:
		var p HardwareProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeDevice:
		var p DeviceProperties
		return &p, json.Unmarshal(raw, &p)
	case NodeTypeServer:
		var p ServerProperties
		return &p, json.Unmarshal(raw, &p)
	default:
		return nil, fmt.Errorf("unknown node type: %s", t)
	}
}
