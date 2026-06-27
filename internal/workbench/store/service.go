package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"safecore-desktop/internal/workbench/graph"
)

const (
	workspaceDirName  = ".safecore"
	workbenchFileName = "workbench.json"
	currentVersion    = 1
)

type State struct {
	Version       int                  `json:"version"`
	Counters      map[string]int       `json:"counters"`
	Nodes         []graph.Node         `json:"nodes"`
	Relationships []graph.Relationship `json:"relationships"`
}

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) Load(workspacePath string) (State, error) {
	cleanPath, err := normalizeWorkspacePath(workspacePath)
	if err != nil {
		return State{}, err
	}

	filePath := s.filePath(cleanPath)
	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return State{
				Version:       currentVersion,
				Counters:      map[string]int{},
				Nodes:         []graph.Node{},
				Relationships: []graph.Relationship{},
			}, nil
		}
		return State{}, fmt.Errorf("read workbench state: %w", err)
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return State{}, fmt.Errorf("parse workbench state: %w", err)
	}
	if state.Version == 0 {
		state.Version = currentVersion
	}
	if state.Counters == nil {
		state.Counters = map[string]int{}
	}
	if state.Nodes == nil {
		state.Nodes = []graph.Node{}
	}
	if state.Relationships == nil {
		state.Relationships = []graph.Relationship{}
	}
	return state, nil
}

func (s *Service) Save(workspacePath string, state State) error {
	cleanPath, err := normalizeWorkspacePath(workspacePath)
	if err != nil {
		return err
	}

	state.Version = currentVersion
	if state.Counters == nil {
		state.Counters = map[string]int{}
	}
	if state.Nodes == nil {
		state.Nodes = []graph.Node{}
	}
	if state.Relationships == nil {
		state.Relationships = []graph.Relationship{}
	}

	filePath := s.filePath(cleanPath)
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return fmt.Errorf("create workbench metadata dir: %w", err)
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal workbench state: %w", err)
	}

	if err := os.WriteFile(filePath, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write workbench state: %w", err)
	}
	return nil
}

func (s *Service) filePath(workspacePath string) string {
	return filepath.Join(workspacePath, workspaceDirName, workbenchFileName)
}

func normalizeWorkspacePath(workspacePath string) (string, error) {
	raw := strings.TrimSpace(workspacePath)
	if raw == "" {
		return "", fmt.Errorf("workspace path is required")
	}
	cleanPath := filepath.Clean(raw)
	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return "", fmt.Errorf("resolve workspace path: %w", err)
	}
	return absPath, nil
}
