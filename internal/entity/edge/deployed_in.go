package edge

import "time"

const EdgeTypeDeployedIn EdgeType = "deployed_in"

type DeployedInProperties struct{}

func (d *DeployedInProperties) EdgeType() EdgeType { return EdgeTypeDeployedIn }

func NewDeployedInEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeDeployedIn, Properties: &DeployedInProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
