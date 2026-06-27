package graph

type Node struct {
	NodeKey       string
	PublicID      string
	Aliases       []string
	WorkspacePath string
	ProjectKey    string
	ArtifactKind  string
	TypeCode      string
	Title         string
	Status        string
	Tags          []string
	Fields        map[string]any
	CreatedAt     string
	UpdatedAt     string
}

type Relationship struct {
	EdgeKey          string
	RelationshipKind string
	SourceNodeKey    string
	TargetNodeKey    string
	SourcePublicID   string
	TargetPublicID   string
	Fields           map[string]any
	CreatedAt        string
	UpdatedAt        string
}

type WorkspaceState struct {
	WorkspacePath        string
	ProjectKeys          []string
	ArtifactCountsByKind map[string]int
	RecentlyTouched      []Node
	Relationships        []Relationship
}
