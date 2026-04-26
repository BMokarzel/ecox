package edge

import "time"

const EdgeTypeMeasures EdgeType = "measures"

type MeasuresProperties struct{}

func (m *MeasuresProperties) EdgeType() EdgeType { return EdgeTypeMeasures }

func NewMeasuresEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeMeasures, Properties: &MeasuresProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
