package ids

import (
	"fmt"
	"strings"
	"sync"

	"safecore-desktop/internal/workbench/graph"

	"github.com/google/uuid"
)

type Identity struct {
	NodeKey    string
	PublicID   string
	ProjectKey string
	TypeCode   string
	Sequence   int
}

type Resolution struct {
	Found             bool
	NodeKey           string
	PublicID          string
	ResolvedFromAlias bool
	MatchedAlias      string
}

type Service struct {
	mu        sync.RWMutex
	nextByKey map[string]int
	resolved  map[string]Resolution
}

func NewService() *Service {
	return &Service{
		nextByKey: make(map[string]int),
		resolved:  make(map[string]Resolution),
	}
}

func (s *Service) ReplaceState(counters map[string]int, nodes []graph.Node) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextByKey = make(map[string]int, len(counters))
	for key, value := range counters {
		s.nextByKey[key] = value
	}

	s.resolved = make(map[string]Resolution, len(nodes)*2)
	for _, node := range nodes {
		s.resolved[strings.ToLower(node.PublicID)] = Resolution{
			Found:    true,
			NodeKey:  node.NodeKey,
			PublicID: node.PublicID,
		}
		for _, alias := range node.Aliases {
			alias = strings.TrimSpace(alias)
			if alias == "" {
				continue
			}
			s.resolved[strings.ToLower(alias)] = Resolution{
				Found:             true,
				NodeKey:           node.NodeKey,
				PublicID:          node.PublicID,
				ResolvedFromAlias: true,
				MatchedAlias:      alias,
			}
		}
	}
}

func (s *Service) Counters() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	cloned := make(map[string]int, len(s.nextByKey))
	for key, value := range s.nextByKey {
		cloned[key] = value
	}
	return cloned
}

func (s *Service) Allocate(projectKey, typeCode string) (Identity, error) {
	projectKey = strings.ToUpper(strings.TrimSpace(projectKey))
	typeCode = strings.ToUpper(strings.TrimSpace(typeCode))
	if projectKey == "" {
		return Identity{}, fmt.Errorf("project key is required")
	}
	if typeCode == "" {
		return Identity{}, fmt.Errorf("type code is required")
	}

	scopeKey := projectKey + ":" + typeCode

	s.mu.Lock()
	defer s.mu.Unlock()

	sequence := s.nextByKey[scopeKey] + 1
	s.nextByKey[scopeKey] = sequence

	identity := Identity{
		NodeKey:    strings.ReplaceAll(uuid.NewString(), "-", ""),
		PublicID:   fmt.Sprintf("%s-%s-%06d", projectKey, typeCode, sequence),
		ProjectKey: projectKey,
		TypeCode:   typeCode,
		Sequence:   sequence,
	}
	s.resolved[strings.ToLower(identity.PublicID)] = Resolution{
		Found:    true,
		NodeKey:  identity.NodeKey,
		PublicID: identity.PublicID,
	}

	return identity, nil
}

func (s *Service) RegisterAlias(nodeKey, publicID, alias string) error {
	alias = strings.TrimSpace(alias)
	if alias == "" {
		return nil
	}

	key := strings.ToLower(alias)

	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.resolved[key]; ok && existing.NodeKey != nodeKey {
		return fmt.Errorf("alias %q already resolves to another artifact", alias)
	}

	s.resolved[key] = Resolution{
		Found:             true,
		NodeKey:           nodeKey,
		PublicID:          publicID,
		ResolvedFromAlias: true,
		MatchedAlias:      alias,
	}
	return nil
}

func (s *Service) ResolveVisibleID(token string) Resolution {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if result, ok := s.resolved[strings.ToLower(strings.TrimSpace(token))]; ok {
		return result
	}

	return Resolution{}
}
