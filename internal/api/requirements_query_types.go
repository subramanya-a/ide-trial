package api

type RequirementsQueryRequest struct {
	WorkspacePath  string   `json:"workspacePath"`
	ProjectKey     string   `json:"projectKey,omitempty"`
	Preset         string   `json:"preset"`
	SavedFilterKey string   `json:"savedFilterKey,omitempty"`
	UserScope      string   `json:"userScope,omitempty"`
	OwnerScopes    []string `json:"ownerScopes,omitempty"`
	ArtifactKinds  []string `json:"artifactKinds,omitempty"`
	Statuses       []string `json:"statuses,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	Variants       []string `json:"variants,omitempty"`
	TargetedFors   []string `json:"targetedFors,omitempty"`
	MaxResults     int      `json:"maxResults,omitempty"`
}

type RequirementsFilterPreset struct {
	Key           string   `json:"key"`
	Label         string   `json:"label"`
	Description   string   `json:"description,omitempty"`
	DefaultPreset string   `json:"defaultPreset,omitempty"`
	UserScope     string   `json:"userScope,omitempty"`
	ArtifactKinds []string `json:"artifactKinds,omitempty"`
	Statuses      []string `json:"statuses,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	Variants      []string `json:"variants,omitempty"`
	TargetedFors  []string `json:"targetedFors,omitempty"`
}

type RequirementsGapRow struct {
	GapKey         string      `json:"gapKey"`
	GapKind        string      `json:"gapKind"`
	Severity       string      `json:"severity"`
	Summary        string      `json:"summary"`
	Details        string      `json:"details,omitempty"`
	ValidationCode string      `json:"validationCode,omitempty"`
	Artifact       ArtifactDTO `json:"artifact"`
	SourcePath     string      `json:"sourcePath,omitempty"`
	IncomingCount  int         `json:"incomingCount,omitempty"`
	OutgoingCount  int         `json:"outgoingCount,omitempty"`
}

type RequirementsQueryResult struct {
	Preset                string                     `json:"preset"`
	AvailablePresets      []string                   `json:"availablePresets,omitempty"`
	AppliedSavedFilterKey string                     `json:"appliedSavedFilterKey,omitempty"`
	AppliedUserScope      string                     `json:"appliedUserScope,omitempty"`
	FilterPresets         []RequirementsFilterPreset `json:"filterPresets,omitempty"`
	Total                 int                        `json:"total"`
	CountsByGapKind       map[string]int             `json:"countsByGapKind"`
	Rows                  []RequirementsGapRow       `json:"rows"`
	ValidationSummary     ValidationSummaryDTO       `json:"validationSummary"`
}

type RequirementsTraceMatrixRequest struct {
	WorkspacePath  string   `json:"workspacePath"`
	ProjectKey     string   `json:"projectKey,omitempty"`
	SavedFilterKey string   `json:"savedFilterKey,omitempty"`
	UserScope      string   `json:"userScope,omitempty"`
	OwnerScopes    []string `json:"ownerScopes,omitempty"`
	ArtifactKinds  []string `json:"artifactKinds,omitempty"`
	Statuses       []string `json:"statuses,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	Variants       []string `json:"variants,omitempty"`
	TargetedFors   []string `json:"targetedFors,omitempty"`
}

type RequirementsTraceMatrixRow struct {
	Key                     string   `json:"key"`
	Label                   string   `json:"label"`
	RelationshipKinds       []string `json:"relationshipKinds,omitempty"`
	SourceKinds             []string `json:"sourceKinds,omitempty"`
	TargetKinds             []string `json:"targetKinds,omitempty"`
	SourceArtifactCount     int      `json:"sourceArtifactCount"`
	TargetArtifactCount     int      `json:"targetArtifactCount"`
	LinkedRelationshipCount int      `json:"linkedRelationshipCount"`
	CoveredSourceCount      int      `json:"coveredSourceCount"`
	UncoveredSourceCount    int      `json:"uncoveredSourceCount"`
}

type RequirementsTraceMatrixResult struct {
	AppliedSavedFilterKey string                       `json:"appliedSavedFilterKey,omitempty"`
	AppliedUserScope      string                       `json:"appliedUserScope,omitempty"`
	FilterPresets         []RequirementsFilterPreset   `json:"filterPresets,omitempty"`
	Rows                  []RequirementsTraceMatrixRow `json:"rows"`
}
