package dto

import (
	"encoding/json"

	"ecox/internal/entity/node"
)

func DecodeNodeProperties(t node.NodeType, raw json.RawMessage) (node.NodeProperties, error) {
	return node.DecodeProperties(t, raw)
}
