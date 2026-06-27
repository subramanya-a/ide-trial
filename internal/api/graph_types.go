package api

type GraphWorkspaceStateRequest struct {
	WorkspacePath string `json:"workspacePath"`
}

type ArtifactDTO struct {
	NodeKey       string         `json:"nodeKey"`
	PublicID      string         `json:"publicId"`
	Aliases       []string       `json:"aliases"`
	WorkspacePath string         `json:"workspacePath"`
	ProjectKey    string         `json:"projectKey"`
	ArtifactKind  string         `json:"artifactKind"`
	TypeCode      string         `json:"typeCode"`
	Title         string         `json:"title"`
	Status        string         `json:"status,omitempty"`
	Tags          []string       `json:"tags"`
	Fields        map[string]any `json:"fields"`
	CreatedAt     string         `json:"createdAt"`
	UpdatedAt     string         `json:"updatedAt"`
}

type RelationshipDTO struct {
	EdgeKey          string         `json:"edgeKey"`
	RelationshipKind string         `json:"relationshipKind"`
	SourceNodeKey    string         `json:"sourceNodeKey"`
	TargetNodeKey    string         `json:"targetNodeKey"`
	SourcePublicID   string         `json:"sourcePublicId,omitempty"`
	TargetPublicID   string         `json:"targetPublicId,omitempty"`
	Fields           map[string]any `json:"fields"`
	CreatedAt        string         `json:"createdAt"`
	UpdatedAt        string         `json:"updatedAt"`
}

type GraphWorkspaceState struct {
	WorkspacePath            string               `json:"workspacePath"`
	ProjectKeys              []string             `json:"projectKeys"`
	ArtifactCountsByKind     map[string]int       `json:"artifactCountsByKind"`
	ValidationSummary        ValidationSummaryDTO `json:"validationSummary"`
	RecentlyTouchedArtifacts []ArtifactDTO        `json:"recentlyTouchedArtifacts,omitempty"`
	Relationships            []RelationshipDTO    `json:"relationships,omitempty"`
}
