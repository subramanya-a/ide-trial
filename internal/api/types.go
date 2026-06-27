package api

type BootstrapStatus struct {
	AppName         string   `json:"appName"`
	DesktopShell    string   `json:"desktopShell"`
	Frontend        string   `json:"frontend"`
	Backend         string   `json:"backend"`
	Phase           string   `json:"phase"`
	PhaseGoals      []string `json:"phaseGoals"`
	BridgeAvailable bool     `json:"bridgeAvailable"`
}

type ThemeOption struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type WorkspaceSummary struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	HasConfig  bool   `json:"hasConfig"`
	OrgCount   int    `json:"orgCount"`
	LastOpened string `json:"lastOpened,omitempty"`
}

type StartupState struct {
	Status           BootstrapStatus    `json:"status"`
	RecentWorkspaces []WorkspaceSummary `json:"recentWorkspaces"`
	ThemeOptions     []ThemeOption      `json:"themeOptions"`
	FirstLaunch      bool               `json:"firstLaunch"`
}

type CreateWorkspaceRequest struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type WorkspaceActionResult struct {
	Cancelled bool             `json:"cancelled"`
	Created   bool             `json:"created"`
	Workspace WorkspaceSummary `json:"workspace"`
}

type WorkbenchState struct {
	Workspace WorkspaceSummary   `json:"workspace"`
	Tree      *WorkspaceTreeNode `json:"tree"`
	ModelTree *WorkspaceTreeNode `json:"modelTree,omitempty"`
	Views     []WorkbenchView    `json:"views"`
}

type WorkbenchView struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type WorkspaceTreeNode struct {
	Name         string               `json:"name"`
	RelativePath string               `json:"relativePath"`
	NodeType     string               `json:"nodeType"`
	Children     []*WorkspaceTreeNode `json:"children,omitempty"`
}

type CreatePathRequest struct {
	WorkspacePath string `json:"workspacePath"`
	ParentPath    string `json:"parentPath"`
	Name          string `json:"name"`
	NodeType      string `json:"nodeType"`
}

type RenamePathRequest struct {
	WorkspacePath string `json:"workspacePath"`
	RelativePath  string `json:"relativePath"`
	NewName       string `json:"newName"`
}

type MovePathRequest struct {
	WorkspacePath    string `json:"workspacePath"`
	SourceRelative   string `json:"sourceRelative"`
	TargetParentPath string `json:"targetParentPath"`
}

type DeletePathRequest struct {
	WorkspacePath string `json:"workspacePath"`
	RelativePath  string `json:"relativePath"`
}

type DocumentState struct {
	WorkspacePath string `json:"workspacePath"`
	RelativePath  string `json:"relativePath"`
	Name          string `json:"name"`
	Content       string `json:"content"`
}

type SaveDocumentRequest struct {
	WorkspacePath string `json:"workspacePath"`
	RelativePath  string `json:"relativePath"`
	Content       string `json:"content"`
}

type IndexedDocument struct {
	RelativePath   string   `json:"relativePath"`
	Title          string   `json:"title"`
	RequirementIDs []string `json:"requirementIds"`
}

type RequirementOccurrence struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	RelativePath string `json:"relativePath"`
	Line         int    `json:"line"`
}

type ReferenceOccurrence struct {
	Kind       string `json:"kind"`
	SourcePath string `json:"sourcePath"`
	Target     string `json:"target"`
	Label      string `json:"label"`
	Valid      bool   `json:"valid"`
	Line       int    `json:"line"`
}

type WorkspaceIssue struct {
	Level        string `json:"level"`
	Message      string `json:"message"`
	RelativePath string `json:"relativePath"`
	Line         int    `json:"line"`
}

type WorkspaceIndexState struct {
	WorkspacePath string                  `json:"workspacePath"`
	Documents     []IndexedDocument       `json:"documents"`
	Requirements  []RequirementOccurrence `json:"requirements"`
	References    []ReferenceOccurrence   `json:"references"`
	Issues        []WorkspaceIssue        `json:"issues"`
}

type SearchHit struct {
	Kind         string `json:"kind"`
	RelativePath string `json:"relativePath"`
	Title        string `json:"title"`
	Snippet      string `json:"snippet"`
	Line         int    `json:"line"`
}

type SourceControlState struct {
	WorkspacePath   string                `json:"workspacePath"`
	RepositoryReady bool                  `json:"repositoryReady"`
	Branch          string                `json:"branch"`
	HasChanges      bool                  `json:"hasChanges"`
	ChangedFiles    []SourceControlFile   `json:"changedFiles"`
	History         []SourceControlCommit `json:"history"`
}

type SourceControlFile struct {
	RelativePath   string `json:"relativePath"`
	StagedStatus   string `json:"stagedStatus"`
	WorktreeStatus string `json:"worktreeStatus"`
	StatusLabel    string `json:"statusLabel"`
}

type SourceControlCommit struct {
	Hash      string `json:"hash"`
	ShortHash string `json:"shortHash"`
	Author    string `json:"author"`
	Date      string `json:"date"`
	Summary   string `json:"summary"`
}

type SourceControlDiff struct {
	RelativePath string `json:"relativePath"`
	Content      string `json:"content"`
}

type CommitWorkspaceRequest struct {
	WorkspacePath string `json:"workspacePath"`
	Message       string `json:"message"`
}

type RestorePathRequest struct {
	WorkspacePath string `json:"workspacePath"`
	RelativePath  string `json:"relativePath"`
}

type WorkspaceFileChange struct {
	WorkspacePath string `json:"workspacePath"`
	RelativePath  string `json:"relativePath"`
	Kind          string `json:"kind"`
	IsDirectory   bool   `json:"isDirectory"`
	Exists        bool   `json:"exists"`
}

type ExportDocumentOverride struct {
	RelativePath string `json:"relativePath"`
	Content      string `json:"content"`
}

type ExportPDFRequest struct {
	WorkspacePath     string                   `json:"workspacePath"`
	RelativePath      string                   `json:"relativePath"`
	IncludeChildPages bool                     `json:"includeChildPages"`
	DocumentOverrides []ExportDocumentOverride `json:"documentOverrides,omitempty"`
}

type ExportPDFResult struct {
	OutputPath    string `json:"outputPath"`
	DocumentCount int    `json:"documentCount"`
}
