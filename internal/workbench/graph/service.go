package graph

import (
	"fmt"
	"path/filepath"
	"sort"
	"sync"

	"github.com/google/uuid"
)

type Service struct {
	mu            sync.RWMutex
	nodes         map[string]Node
	relationships map[string]Relationship
}

func NewService() *Service {
	return &Service{
		nodes:         make(map[string]Node),
		relationships: make(map[string]Relationship),
	}
}

func (s *Service) ReplaceState(nodes []Node, relationships []Relationship) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nodes = make(map[string]Node, len(nodes))
	for _, node := range nodes {
		s.nodes[node.NodeKey] = node
	}
	s.relationships = make(map[string]Relationship, len(relationships))
	for _, relationship := range relationships {
		s.relationships[relationship.EdgeKey] = relationship
	}
}

func (s *Service) SnapshotNodes() []Node {
	s.mu.RLock()
	defer s.mu.RUnlock()

	nodes := make([]Node, 0, len(s.nodes))
	for _, node := range s.nodes {
		nodes = append(nodes, node)
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].UpdatedAt > nodes[j].UpdatedAt
	})
	return nodes
}

func (s *Service) SnapshotRelationships() []Relationship {
	s.mu.RLock()
	defer s.mu.RUnlock()

	relationships := make([]Relationship, 0, len(s.relationships))
	for _, relationship := range s.relationships {
		relationships = append(relationships, relationship)
	}
	sort.Slice(relationships, func(i, j int) bool {
		return relationships[i].UpdatedAt > relationships[j].UpdatedAt
	})
	return relationships
}

func (s *Service) UpsertNode(node Node) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nodes[node.NodeKey] = node
}

func (s *Service) FindByNodeKey(nodeKey string) (Node, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	node, ok := s.nodes[nodeKey]
	return node, ok
}

func (s *Service) CreateRelationship(kind, sourceNodeKey, targetNodeKey string, fields map[string]any, createdAt string) (Relationship, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	source, ok := s.nodes[sourceNodeKey]
	if !ok {
		return Relationship{}, fmt.Errorf("source artifact was not found")
	}
	target, ok := s.nodes[targetNodeKey]
	if !ok {
		return Relationship{}, fmt.Errorf("target artifact was not found")
	}

	relationship := Relationship{
		EdgeKey:          stringsLowerlessUUID(),
		RelationshipKind: kind,
		SourceNodeKey:    sourceNodeKey,
		TargetNodeKey:    targetNodeKey,
		SourcePublicID:   source.PublicID,
		TargetPublicID:   target.PublicID,
		Fields:           cloneMap(fields),
		CreatedAt:        createdAt,
		UpdatedAt:        createdAt,
	}
	s.relationships[relationship.EdgeKey] = relationship
	return relationship, nil
}

func (s *Service) WorkspaceState(workspacePath string) WorkspaceState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cleanPath := filepath.Clean(workspacePath)
	counts := make(map[string]int)
	projectSet := make(map[string]struct{})
	nodes := make([]Node, 0, len(s.nodes))
	relationships := make([]Relationship, 0, len(s.relationships))

	for _, node := range s.nodes {
		if cleanPath != "." && cleanPath != "" && filepath.Clean(node.WorkspacePath) != cleanPath {
			continue
		}
		counts[node.ArtifactKind]++
		if node.ProjectKey != "" {
			projectSet[node.ProjectKey] = struct{}{}
		}
		nodes = append(nodes, node)
	}
	for _, relationship := range s.relationships {
		source, ok := s.nodes[relationship.SourceNodeKey]
		if !ok {
			continue
		}
		if cleanPath != "." && cleanPath != "" && filepath.Clean(source.WorkspacePath) != cleanPath {
			continue
		}
		relationships = append(relationships, relationship)
	}

	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].UpdatedAt > nodes[j].UpdatedAt
	})
	if len(nodes) > 5 {
		nodes = nodes[:5]
	}

	projectKeys := make([]string, 0, len(projectSet))
	for projectKey := range projectSet {
		projectKeys = append(projectKeys, projectKey)
	}
	sort.Strings(projectKeys)
	sort.Slice(relationships, func(i, j int) bool {
		return relationships[i].UpdatedAt > relationships[j].UpdatedAt
	})

	return WorkspaceState{
		WorkspacePath:        cleanPath,
		ProjectKeys:          projectKeys,
		ArtifactCountsByKind: counts,
		RecentlyTouched:      nodes,
		Relationships:        relationships,
	}
}

func cloneMap(source map[string]any) map[string]any {
	if len(source) == 0 {
		return map[string]any{}
	}
	cloned := make(map[string]any, len(source))
	for key, value := range source {
		cloned[key] = value
	}
	return cloned
}

func stringsLowerlessUUID() string {
	return uuid.NewString()
}
