package node

import "time"

const NodeTypeCompany NodeType = "company"

type CompanyProperties struct {
	Mission string
	Values  []string
	OKRs    []string
}

func (c *CompanyProperties) NodeType() NodeType {
	return NodeTypeCompany
}

func NewCompanyNode(name string, systemID string, props *CompanyProperties) *Node {
	return &Node{
		ID:         "",
		Name:       name,
		Type:       NodeTypeCompany,
		SystemID:   systemID,
		Properties: props,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
}
