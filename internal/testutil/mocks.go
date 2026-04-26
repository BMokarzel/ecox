package testutil

import (
	"ecox/internal/entity/node"
	"ecox/internal/entity/system"
	"ecox/internal/job"
	"ecox/pkg/logger"
)

// MockLogger is a no-op logger for tests.
type MockLogger struct{}

func (m *MockLogger) Debug(msg string, args ...any) {}
func (m *MockLogger) Info(msg string, args ...any)  {}
func (m *MockLogger) Warn(msg string, args ...any)  {}
func (m *MockLogger) Error(msg string, args ...any) {}
func (m *MockLogger) With(args ...any) logger.Logger { return m }

// MockNodeRepository allows per-test behavior via function fields.
type MockNodeRepository struct {
	CreateNodeFn         func(*node.Node) error
	UpdateNodeFn         func(*node.Node) error
	GetNodeByIDFn        func(string) (*node.Node, error)
	GetNodesBySystemIDFn func(string) ([]*node.Node, error)
	DeleteNodeFn         func(string) error
}

func (m *MockNodeRepository) CreateNode(n *node.Node) error {
	return m.CreateNodeFn(n)
}
func (m *MockNodeRepository) UpdateNode(n *node.Node) error {
	return m.UpdateNodeFn(n)
}
func (m *MockNodeRepository) GetNodeByID(id string) (*node.Node, error) {
	return m.GetNodeByIDFn(id)
}
func (m *MockNodeRepository) GetNodesBySystemID(systemID string) ([]*node.Node, error) {
	return m.GetNodesBySystemIDFn(systemID)
}
func (m *MockNodeRepository) DeleteNode(id string) error {
	return m.DeleteNodeFn(id)
}

// MockSystemRepository allows per-test behavior via function fields.
type MockSystemRepository struct {
	CreateSystemFn      func(*system.System) error
	UpdateSystemFn      func(*system.System) error
	GetSystemByIDFn     func(string) (*system.System, error)
	GetSystemsByTypeFn  func(system.SystemType) ([]*system.System, error)
	DeleteSystemFn      func(string) error
}

func (m *MockSystemRepository) CreateSystem(s *system.System) error {
	return m.CreateSystemFn(s)
}
func (m *MockSystemRepository) UpdateSystem(s *system.System) error {
	return m.UpdateSystemFn(s)
}
func (m *MockSystemRepository) GetSystemByID(id string) (*system.System, error) {
	return m.GetSystemByIDFn(id)
}
func (m *MockSystemRepository) GetSystemsByType(t system.SystemType) ([]*system.System, error) {
	return m.GetSystemsByTypeFn(t)
}
func (m *MockSystemRepository) DeleteSystem(id string) error {
	return m.DeleteSystemFn(id)
}

// MockNodeService allows per-test behavior via function fields.
type MockNodeService struct {
	CreateFn        func(name string, t node.NodeType, systemID string, props node.NodeProperties) (*node.Node, error)
	UpdateFn        func(id string, name string, props node.NodeProperties) (*node.Node, error)
	GetByIDFn       func(id string) (*node.Node, error)
	GetBySystemIDFn func(systemID string) ([]*node.Node, error)
	DeleteFn        func(id string) error
}

func (m *MockNodeService) Create(name string, t node.NodeType, systemID string, props node.NodeProperties) (*node.Node, error) {
	return m.CreateFn(name, t, systemID, props)
}
func (m *MockNodeService) Update(id string, name string, props node.NodeProperties) (*node.Node, error) {
	return m.UpdateFn(id, name, props)
}
func (m *MockNodeService) GetByID(id string) (*node.Node, error) {
	return m.GetByIDFn(id)
}
func (m *MockNodeService) GetBySystemID(systemID string) ([]*node.Node, error) {
	return m.GetBySystemIDFn(systemID)
}
func (m *MockNodeService) Delete(id string) error {
	return m.DeleteFn(id)
}

// MockSystemService allows per-test behavior via function fields.
type MockSystemService struct {
	CreateFn    func(name string, t system.SystemType) (*system.System, error)
	UpdateFn    func(id string, name string) (*system.System, error)
	GetByIDFn   func(id string) (*system.System, error)
	GetByTypeFn func(t system.SystemType) ([]*system.System, error)
	DeleteFn    func(id string) error
}

func (m *MockSystemService) Create(name string, t system.SystemType) (*system.System, error) {
	return m.CreateFn(name, t)
}
func (m *MockSystemService) Update(id string, name string) (*system.System, error) {
	return m.UpdateFn(id, name)
}
func (m *MockSystemService) GetByID(id string) (*system.System, error) {
	return m.GetByIDFn(id)
}
func (m *MockSystemService) GetByType(t system.SystemType) ([]*system.System, error) {
	return m.GetByTypeFn(t)
}
func (m *MockSystemService) Delete(id string) error {
	return m.DeleteFn(id)
}

// MockDispatcher captures dispatched jobs.
type MockDispatcher struct {
	Jobs []job.Job
}

func (m *MockDispatcher) Dispatch(j job.Job) {
	m.Jobs = append(m.Jobs, j)
}
