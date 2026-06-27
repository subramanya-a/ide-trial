package api

type CreateArtifactRequest struct {
	WorkspacePath string         `json:"workspacePath"`
	ProjectKey    string         `json:"projectKey"`
	ArtifactKind  string         `json:"artifactKind"`
	Title         string         `json:"title"`
	Status        string         `json:"status,omitempty"`
	Tags          []string       `json:"tags,omitempty"`
	Fields        map[string]any `json:"fields,omitempty"`
}

type CreateArtifactResult struct {
	Artifact             ArtifactDTO          `json:"artifact"`
	CreatedRelationships []RelationshipDTO    `json:"createdRelationships"`
	ValidationIssues     []ValidationIssueDTO `json:"validationIssues"`
	Document             *DocumentState       `json:"document,omitempty"`
}

type CreateRelationshipRequest struct {
	WorkspacePath    string         `json:"workspacePath"`
	RelationshipKind string         `json:"relationshipKind"`
	SourcePublicID   string         `json:"sourcePublicId"`
	TargetPublicID   string         `json:"targetPublicId"`
	Fields           map[string]any `json:"fields,omitempty"`
}

type CreateRelationshipResult struct {
	Relationship     RelationshipDTO      `json:"relationship"`
	ValidationIssues []ValidationIssueDTO `json:"validationIssues"`
}

type ResolveArtifactIdRequest struct {
	WorkspacePath   string `json:"workspacePath"`
	ProjectKey      string `json:"projectKey,omitempty"`
	PublicIDOrAlias string `json:"publicIdOrAlias"`
}

type ResolveArtifactIdResult struct {
	Found             bool         `json:"found"`
	Artifact          *ArtifactDTO `json:"artifact,omitempty"`
	ResolvedFromAlias bool         `json:"resolvedFromAlias,omitempty"`
	MatchedAlias      string       `json:"matchedAlias,omitempty"`
}
