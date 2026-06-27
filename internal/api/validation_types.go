package api

type SuggestedActionDTO struct {
	ActionID   string         `json:"actionId"`
	Label      string         `json:"label"`
	ActionKind string         `json:"actionKind"`
	Payload    map[string]any `json:"payload,omitempty"`
}

type ValidationIssueDTO struct {
	IssueID          string               `json:"issueId"`
	Severity         string               `json:"severity"`
	Code             string               `json:"code"`
	Message          string               `json:"message"`
	ArtifactNodeKey  string               `json:"artifactNodeKey,omitempty"`
	ArtifactPublicID string               `json:"artifactPublicId,omitempty"`
	SourcePath       string               `json:"sourcePath,omitempty"`
	LineStart        int                  `json:"lineStart,omitempty"`
	LineEnd          int                  `json:"lineEnd,omitempty"`
	SuggestedActions []SuggestedActionDTO `json:"suggestedActions,omitempty"`
}

type ValidationSummaryDTO struct {
	Total            int `json:"total"`
	Infos            int `json:"infos"`
	Warnings         int `json:"warnings"`
	Errors           int `json:"errors"`
	OrphanCount      int `json:"orphanCount,omitempty"`
	UnsatisfiedCount int `json:"unsatisfiedCount,omitempty"`
	UnverifiedCount  int `json:"unverifiedCount,omitempty"`
}

type ValidationReportRequest struct {
	WorkspacePath string `json:"workspacePath"`
	ProjectKey    string `json:"projectKey,omitempty"`
}

type ValidationReportState struct {
	Issues  []ValidationIssueDTO `json:"issues"`
	Summary ValidationSummaryDTO `json:"summary"`
}
