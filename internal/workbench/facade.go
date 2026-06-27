package workbench

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"safecore-desktop/internal/api"
	"safecore-desktop/internal/workbench/artifacts"
	"safecore-desktop/internal/workbench/graph"
	"safecore-desktop/internal/workbench/ids"
	"safecore-desktop/internal/workbench/plugins"
	"safecore-desktop/internal/workbench/store"
	"safecore-desktop/internal/workbench/validation"
)

type Facade struct {
	ids       *ids.Service
	graph     *graph.Service
	artifacts *artifacts.Service
	plugins   *plugins.Registry
	store     *store.Service
	validator *validation.Engine
}

func NewFacade() *Facade {
	idService := ids.NewService()
	graphService := graph.NewService()
	pluginRegistry := plugins.NewRegistry()
	pluginRegistry.Register("requirements")
	validator := validation.NewEngine()

	return &Facade{
		ids:       idService,
		graph:     graphService,
		artifacts: artifacts.NewService(idService, graphService, validator),
		plugins:   pluginRegistry,
		store:     store.NewService(),
		validator: validator,
	}
}

func (f *Facade) CreateArtifact(req api.CreateArtifactRequest) (api.CreateArtifactResult, error) {
	if err := f.loadWorkspace(req.WorkspacePath); err != nil {
		return api.CreateArtifactResult{}, err
	}

	result, err := f.artifacts.CreateArtifact(req)
	if err != nil {
		return api.CreateArtifactResult{}, err
	}
	if !validation.HasErrors(result.ValidationIssues) {
		document, err := f.materializeArtifactDocument(req.WorkspacePath, result.Artifact)
		if err != nil {
			return api.CreateArtifactResult{}, err
		}
		result.Document = &document
		if err := f.attachArtifactSourcePath(result.Artifact.NodeKey, document.RelativePath); err != nil {
			return api.CreateArtifactResult{}, err
		}
		if updatedNode, ok := f.graph.FindByNodeKey(result.Artifact.NodeKey); ok {
			result.Artifact.Fields = cloneMap(updatedNode.Fields)
			result.Artifact.UpdatedAt = updatedNode.UpdatedAt
		}
	}
	if err := f.saveWorkspace(req.WorkspacePath); err != nil {
		return api.CreateArtifactResult{}, err
	}
	return result, nil
}

func (f *Facade) GetGraphWorkspaceState(req api.GraphWorkspaceStateRequest) (api.GraphWorkspaceState, error) {
	if err := f.loadWorkspace(req.WorkspacePath); err != nil {
		return api.GraphWorkspaceState{}, err
	}

	state := f.graph.WorkspaceState(req.WorkspacePath)
	artifacts := make([]api.ArtifactDTO, 0, len(state.RecentlyTouched))
	for _, node := range state.RecentlyTouched {
		artifacts = append(artifacts, api.ArtifactDTO{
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
		})
	}
	relationships := make([]api.RelationshipDTO, 0, len(state.Relationships))
	for _, relationship := range state.Relationships {
		relationships = append(relationships, api.RelationshipDTO{
			EdgeKey:          relationship.EdgeKey,
			RelationshipKind: relationship.RelationshipKind,
			SourceNodeKey:    relationship.SourceNodeKey,
			TargetNodeKey:    relationship.TargetNodeKey,
			SourcePublicID:   relationship.SourcePublicID,
			TargetPublicID:   relationship.TargetPublicID,
			Fields:           cloneMap(relationship.Fields),
			CreatedAt:        relationship.CreatedAt,
			UpdatedAt:        relationship.UpdatedAt,
		})
	}

	return api.GraphWorkspaceState{
		WorkspacePath:            state.WorkspacePath,
		ProjectKeys:              state.ProjectKeys,
		ArtifactCountsByKind:     state.ArtifactCountsByKind,
		ValidationSummary:        validation.SummarizeIssues(f.validator.ValidateWorkspace(f.graph.SnapshotNodes(), f.graph.SnapshotRelationships())),
		RecentlyTouchedArtifacts: artifacts,
		Relationships:            relationships,
	}, nil
}

func (f *Facade) CreateRelationship(req api.CreateRelationshipRequest) (api.CreateRelationshipResult, error) {
	if err := f.loadWorkspace(req.WorkspacePath); err != nil {
		return api.CreateRelationshipResult{}, err
	}

	relationshipKind := strings.TrimSpace(req.RelationshipKind)
	if relationshipKind == "" {
		return api.CreateRelationshipResult{}, fmt.Errorf("relationship kind is required")
	}

	source := f.ids.ResolveVisibleID(req.SourcePublicID)
	if !source.Found {
		return api.CreateRelationshipResult{}, fmt.Errorf("source artifact %q was not found", req.SourcePublicID)
	}
	target := f.ids.ResolveVisibleID(req.TargetPublicID)
	if !target.Found {
		return api.CreateRelationshipResult{}, fmt.Errorf("target artifact %q was not found", req.TargetPublicID)
	}
	sourceNode, sourceOK := f.graph.FindByNodeKey(source.NodeKey)
	if !sourceOK {
		return api.CreateRelationshipResult{}, fmt.Errorf("source artifact %q could not be loaded", req.SourcePublicID)
	}
	targetNode, targetOK := f.graph.FindByNodeKey(target.NodeKey)
	if !targetOK {
		return api.CreateRelationshipResult{}, fmt.Errorf("target artifact %q could not be loaded", req.TargetPublicID)
	}

	validationIssues := f.validator.ValidateRelationshipCandidate(relationshipKind, sourceNode, targetNode, f.graph.SnapshotRelationships())
	if validation.HasErrors(validationIssues) {
		return api.CreateRelationshipResult{
			ValidationIssues: validationIssues,
		}, nil
	}

	relationship, err := f.graph.CreateRelationship(
		relationshipKind,
		source.NodeKey,
		target.NodeKey,
		req.Fields,
		time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return api.CreateRelationshipResult{}, err
	}
	if err := f.saveWorkspace(req.WorkspacePath); err != nil {
		return api.CreateRelationshipResult{}, err
	}
	workspaceIssues := f.validator.ValidateWorkspace(f.graph.SnapshotNodes(), f.graph.SnapshotRelationships())
	validationIssues = append(validationIssues, validation.FilterIssuesForNodeKeys(workspaceIssues, source.NodeKey, target.NodeKey)...)

	return api.CreateRelationshipResult{
		Relationship: api.RelationshipDTO{
			EdgeKey:          relationship.EdgeKey,
			RelationshipKind: relationship.RelationshipKind,
			SourceNodeKey:    relationship.SourceNodeKey,
			TargetNodeKey:    relationship.TargetNodeKey,
			SourcePublicID:   relationship.SourcePublicID,
			TargetPublicID:   relationship.TargetPublicID,
			Fields:           cloneMap(relationship.Fields),
			CreatedAt:        relationship.CreatedAt,
			UpdatedAt:        relationship.UpdatedAt,
		},
		ValidationIssues: validationIssues,
	}, nil
}

func (f *Facade) ResolveArtifactId(req api.ResolveArtifactIdRequest) (api.ResolveArtifactIdResult, error) {
	if err := f.loadWorkspace(req.WorkspacePath); err != nil {
		return api.ResolveArtifactIdResult{}, err
	}

	resolution := f.ids.ResolveVisibleID(req.PublicIDOrAlias)
	if !resolution.Found {
		return api.ResolveArtifactIdResult{}, nil
	}

	node, ok := f.graph.FindByNodeKey(resolution.NodeKey)
	if !ok {
		return api.ResolveArtifactIdResult{
			Found:             true,
			ResolvedFromAlias: resolution.ResolvedFromAlias,
			MatchedAlias:      resolution.MatchedAlias,
		}, nil
	}

	artifact := api.ArtifactDTO{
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
	}

	return api.ResolveArtifactIdResult{
		Found:             true,
		Artifact:          &artifact,
		ResolvedFromAlias: resolution.ResolvedFromAlias,
		MatchedAlias:      resolution.MatchedAlias,
	}, nil
}

func (f *Facade) attachArtifactSourcePath(nodeKey, relativePath string) error {
	node, ok := f.graph.FindByNodeKey(nodeKey)
	if !ok {
		return fmt.Errorf("artifact %q could not be loaded to update source path", nodeKey)
	}

	updated := node
	updated.Fields = cloneMap(node.Fields)
	updated.Fields["source_path"] = relativePath
	updated.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	f.graph.UpsertNode(updated)
	return nil
}

func (f *Facade) materializeArtifactDocument(workspacePath string, artifact api.ArtifactDTO) (api.DocumentState, error) {
	relativePath := artifactDocumentRelativePath(artifact)
	absolutePath, err := safeArtifactDocumentPath(workspacePath, relativePath)
	if err != nil {
		return api.DocumentState{}, err
	}
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		return api.DocumentState{}, fmt.Errorf("create artifact document folders: %w", err)
	}

	if existing, err := os.ReadFile(absolutePath); err == nil {
		return api.DocumentState{
			WorkspacePath: workspacePath,
			RelativePath:  relativePath,
			Name:          filepath.Base(relativePath),
			Content:       string(existing),
		}, nil
	} else if !os.IsNotExist(err) {
		return api.DocumentState{}, fmt.Errorf("read existing artifact document: %w", err)
	}

	content := renderArtifactDocumentContent(artifact)
	if err := os.WriteFile(absolutePath, []byte(content), 0o644); err != nil {
		return api.DocumentState{}, fmt.Errorf("write artifact document: %w", err)
	}

	return api.DocumentState{
		WorkspacePath: workspacePath,
		RelativePath:  relativePath,
		Name:          filepath.Base(relativePath),
		Content:       content,
	}, nil
}

func artifactDocumentRelativePath(artifact api.ArtifactDTO) string {
	root := "artifacts"
	switch artifact.ArtifactKind {
	case "customer_requirement", "stakeholder_requirement", "system_requirement", "software_requirement":
		root = "requirements"
	case "architecture_item", "design_item":
		root = "architecture"
	case "test_case":
		root = "verification"
	}

	return filepath.ToSlash(filepath.Join(
		root,
		strings.ToLower(strings.TrimSpace(artifact.ProjectKey)),
		strings.ToLower(strings.TrimSpace(artifact.ArtifactKind)),
		fmt.Sprintf("%s.md", artifact.PublicID),
	))
}

func safeArtifactDocumentPath(workspacePath, relativePath string) (string, error) {
	workspaceRoot, err := filepath.Abs(filepath.Clean(strings.TrimSpace(workspacePath)))
	if err != nil {
		return "", fmt.Errorf("resolve workspace root: %w", err)
	}
	absolutePath, err := filepath.Abs(filepath.Join(workspaceRoot, filepath.FromSlash(relativePath)))
	if err != nil {
		return "", fmt.Errorf("resolve artifact document path: %w", err)
	}
	relativeCheck, err := filepath.Rel(workspaceRoot, absolutePath)
	if err != nil {
		return "", fmt.Errorf("validate artifact document path: %w", err)
	}
	if strings.HasPrefix(relativeCheck, "..") {
		return "", fmt.Errorf("artifact document path escapes workspace")
	}
	return absolutePath, nil
}

func renderArtifactDocumentContent(artifact api.ArtifactDTO) string {
	var builder strings.Builder
	title := strings.TrimSpace(artifact.Title)
	if title == "" {
		title = artifact.PublicID
	}

	builder.WriteString("# ")
	builder.WriteString(title)
	builder.WriteString("\n\n")
	builder.WriteString(":::")
	builder.WriteString(artifactDirectiveAlias(artifact.ArtifactKind))
	builder.WriteString("\n")
	builder.WriteString("kind: ")
	builder.WriteString(artifact.ArtifactKind)
	builder.WriteString("\n")
	builder.WriteString("id: ")
	builder.WriteString(artifact.PublicID)
	builder.WriteString("\n")
	builder.WriteString("title: ")
	builder.WriteString(title)
	builder.WriteString("\n")
	if strings.TrimSpace(artifact.Status) != "" {
		builder.WriteString("status: ")
		builder.WriteString(strings.TrimSpace(artifact.Status))
		builder.WriteString("\n")
	}
	builder.WriteString("tags: ")
	builder.WriteString(renderStringList(artifact.Tags))
	builder.WriteString("\n")
	builder.WriteString("links: {}\n")
	builder.WriteString("fields: ")
	builder.WriteString(renderFieldMap(filterArtifactDocumentFields(artifact.Fields)))
	builder.WriteString("\n")
	builder.WriteString(":::\n")
	builder.WriteString(title)
	builder.WriteString("\n")
	builder.WriteString(":::\n")
	return builder.String()
}

func artifactDirectiveAlias(artifactKind string) string {
	switch artifactKind {
	case "customer_requirement", "stakeholder_requirement", "system_requirement", "software_requirement":
		return "requirement"
	case "architecture_item":
		return "architecture"
	case "test_case":
		return "testcase"
	default:
		return "artifact"
	}
}

func renderStringList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}

	parts := make([]string, 0, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		parts = append(parts, trimmed)
	}
	if len(parts) == 0 {
		return "[]"
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

func renderFieldMap(values map[string]any) string {
	if len(values) == 0 {
		return "{}"
	}

	parts := make([]string, 0, len(values))
	for key, value := range values {
		parts = append(parts, fmt.Sprintf("%s: %v", key, value))
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

func filterArtifactDocumentFields(fields map[string]any) map[string]any {
	filtered := make(map[string]any)
	for key, value := range fields {
		if strings.EqualFold(strings.TrimSpace(key), "source_path") {
			continue
		}
		filtered[key] = value
	}
	return filtered
}

func (f *Facade) loadWorkspace(workspacePath string) error {
	state, err := f.store.Load(workspacePath)
	if err != nil {
		return err
	}
	f.graph.ReplaceState(state.Nodes, state.Relationships)
	f.ids.ReplaceState(state.Counters, state.Nodes)
	return nil
}

func (f *Facade) saveWorkspace(workspacePath string) error {
	nodes := f.graph.SnapshotNodes()
	relationships := f.graph.SnapshotRelationships()
	counters := f.ids.Counters()
	if len(nodes) == 0 && len(relationships) == 0 && len(counters) == 0 {
		return nil
	}

	if err := f.store.Save(workspacePath, store.State{
		Counters:      counters,
		Nodes:         nodes,
		Relationships: relationships,
	}); err != nil {
		return fmt.Errorf("persist workbench workspace state: %w", err)
	}
	return nil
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
