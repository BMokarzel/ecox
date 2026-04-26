# Node Properties Proposal

> Nodes already implemented are removed from this file.
> Control section is defined but not yet implemented.

---

## Control *(defined, not implemented)*

### ConfigNode
| Field | Type | Description |
|---|---|---|
| Location | NodeLocation | Source location |
| Key | string | Config key |
| Value | string | Config value |

### SecretNode
| Field | Type | Description |
|---|---|---|
| Location | NodeLocation | Source location |
| Key | string | Secret key (no value stored) |

### ToggleNode
| Field | Type | Description |
|---|---|---|
| Location | NodeLocation | Source location |
| Key | string | Toggle key |
| Enabled | bool | Current state |

### EnvVarNode
| Field | Type | Description |
|---|---|---|
| Location | NodeLocation | Source location |
| Key | string | Variable name |

---

## Network

### NetworkNode
| Field | Type | Description |
|---|---|---|
| CIDR | string | Network CIDR block e.g. 10.0.0.0/16 |

### SubnetNode
| Field | Type | Description |
|---|---|---|
| CIDR | string | Subnet CIDR block |
| Zone | string | Availability zone |

### GatewayNode
| Field | Type | Description |
|---|---|---|
| GatewayType | string | internet, nat, transit |

### LoadBalancerNode
| Field | Type | Description |
|---|---|---|
| Algorithm | string | round_robin, least_conn, ip_hash |
| Scheme | string | internal, external |

### VPNNode
| Field | Type | Description |
|---|---|---|
| Protocol | string | wireguard, openvpn, ipsec |

### FirewallNode
| Field | Type | Description |
|---|---|---|
| *(no extra fields)* | | |

### DNSNode
| Field | Type | Description |
|---|---|---|
| Domain | string | DNS domain |
| RecordType | string | A, CNAME, MX, TXT, AAAA |

---

## Observability

### TraceNode
| Field | Type | Description |
|---|---|---|
| TraceID | string | Distributed trace ID |
| Sampled | bool | Whether the trace is sampled |

### LogNode
| Field | Type | Description |
|---|---|---|
| Level | string | debug, info, warn, error, fatal |

### MetricNode
| Field | Type | Description |
|---|---|---|
| MetricName | string | Metric identifier |
| Unit | string | e.g. ms, bytes, requests |
| MetricType | string | counter, gauge, histogram |

### SpanNode
| Field | Type | Description |
|---|---|---|
| TraceID | string | Parent trace ID |
| SpanID | string | Span identifier |
| ParentSpanID | string | Parent span ID |

### AlertNode
| Field | Type | Description |
|---|---|---|
| Severity | string | critical, high, medium, low |
| Condition | string | Expression that triggers the alert |

---

## People

### CrewNode
| Field | Type | Description |
|---|---|---|
| *(no extra fields)* | | |

### TeamNode
| Field | Type | Description |
|---|---|---|
| *(no extra fields)* | | |

### SquadNode
| Field | Type | Description |
|---|---|---|
| *(no extra fields)* | | |

### PersonNode
| Field | Type | Description |
|---|---|---|
| Role | string | e.g. engineer, manager, designer |
| Email | string | Contact email |

---

## Hardware

### HardwareNode
| Field | Type | Description |
|---|---|---|
| *(no extra fields)* | | |

### DeviceNode
| Field | Type | Description |
|---|---|---|
| DeviceType | string | router, switch, sensor, camera |
| Manufacturer | string | Device manufacturer |
| OS | string | Operating system (if applicable) |

### ServerNode
| Field | Type | Description |
|---|---|---|
| OS | string | Operating system |
| CPU | int | Number of CPUs |
| Memory | int | Memory in GB |
| Architecture | string | x86_64, arm64 |
