package edge

import "time"

const EdgeTypeMapsTo EdgeType = "maps_to"

type MapsToProperties struct{}

func (m *MapsToProperties) EdgeType() EdgeType { return EdgeTypeMapsTo }

func NewMapsToEdge(from, to string) *Edge {
	return &Edge{
		ID: "", From: from, To: to,
		Type: EdgeTypeMapsTo, Properties: &MapsToProperties{},
		CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
}
