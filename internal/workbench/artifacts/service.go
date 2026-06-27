package artifacts

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"safecore-desktop/internal/api"
	"safecore-desktop/internal/workbench/graph"
	"safecore-desktop/internal/workbench/ids"
	"safecore-desktop/internal/workbench/validation"
)

type Service struct {
	ids       *ids.Service
	graph     *graph.Service
	validator *validation.Engine
}

func NewService(idsService *ids.Service, graphService *graph.Service, validator *validation.Engine) *Service {
	return &Service{
		ids:       idsService,
		graph:     graphService,
		validator: validator,
	}
}

func (s *Service) CreateArtifact(req api.CreateArtifactRequest) (api.CreateArtifactResult, error) {
	projectKey := strings.TrimSpace(req.ProjectKey)
	if projectKey == "" {
		return api.CreateArtifactResult{}, fmt.Errorf("project key is required")
	}
	artifactKind := strings.TrimSpace(req.ArtifactKind)
	if artifactKind == "" {
		return api.CreateArtifactResult{}, fmt.Errorf("artifact kind is required")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return api.CreateArtifactResult{}, fmt.Errorf("title is required")
	}

	identity, err := s.ids.Allocate(projectKey, resolveTypeCode(artifactKind))
	if err != nil {
		return api.CreateArtifactResult{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	node := graph.Node{
		NodeKey:       identity.NodeKey,
		PublicID:      identity.PublicID,
		Aliases:       nil,
		WorkspacePath: filepath.Clean(req.WorkspacePath),
		ProjectKey:    identity.ProjectKey,
		ArtifactKind:  artifactKind,
		TypeCode:      identity.TypeCode,
		Title:         title,
		Status:        strings.TrimSpace(req.Status),
		Tags:          append([]string(nil), req.Tags...),
		Fields:        cloneMap(req.Fields),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	validationIssues := s.validator.ValidateNode(node, s.graph.SnapshotNodes())
	if validation.HasErrors(validationIssues) {
		return api.CreateArtifactResult{
			Artifact: api.ArtifactDTO{
				NodeKey:       node.NodeKey,
				PublicID:      node.PublicID,
				Aliases:       append([]string(nil), node.Aliases...),
				WorkspacePath: node.WorkspacePath,
				ProjectKey:    node.ProjectKey,
				ArtifactKind:  node.ArtifactKind,
				TypeCode:      node.TypeCode,
				Title:         node.Title,
				Status:        node.Status,
				Tags:          append([]string(nil), node.Tags...),
				Fields:        cloneMap(node.Fields),
				CreatedAt:     node.CreatedAt,
				UpdatedAt:     node.UpdatedAt,
			},
			CreatedRelationships: []api.RelationshipDTO{},
			ValidationIssues:     validationIssues,
		}, nil
	}

	s.graph.UpsertNode(node)
	workspaceIssues := s.validator.ValidateWorkspace(s.graph.SnapshotNodes(), s.graph.SnapshotRelationships())
	validationIssues = validation.FilterIssuesForArtifact(workspaceIssues, node.NodeKey)

	return api.CreateArtifactResult{
		Artifact: api.ArtifactDTO{
			NodeKey:       node.NodeKey,
			PublicID:      node.PublicID,
			Aliases:       append([]string(nil), node.Aliases...),
			WorkspacePath: node.WorkspacePath,
			ProjectKey:    node.ProjectKey,
			ArtifactKind:  node.ArtifactKind,
			TypeCode:      node.TypeCode,
			Title:         node.Title,
			Status:        node.Status,
			Tags:          append([]string(nil), node.Tags...),
			Fields:        cloneMap(node.Fields),
			CreatedAt:     node.CreatedAt,
			UpdatedAt:     node.UpdatedAt,
		},
		CreatedRelationships: []api.RelationshipDTO{},
		ValidationIssues:     validationIssues,
	}, nil
}

func resolveTypeCode(artifactKind string) string {
	switch strings.ToLower(strings.TrimSpace(artifactKind)) {
	case "customer_requirement":
		return "CUS"
	case "stakeholder_requirement":
		return "STK"
	case "system_requirement":
		return "SYS"
	case "architecture_item":
		return "SWE2"
	case "design_item":
		return "SWE3"
	case "test_case":
		return "SWE5"
	default:
		return "REQ"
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
