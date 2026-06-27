package app

import (
	"safecore-desktop/internal/api"
	"safecore-desktop/internal/workbench"
)

type ServiceContainer struct {
	bootstrap *BootstrapService
	workbench *workbench.Facade
}

func NewServiceContainer() *ServiceContainer {
	return &ServiceContainer{
		bootstrap: NewBootstrapService(),
		workbench: workbench.NewFacade(),
	}
}

func (c *ServiceContainer) Status() api.BootstrapStatus {
	return c.bootstrap.Status()
}

func (c *ServiceContainer) StartupState() api.StartupState {
	return c.bootstrap.StartupState()
}

func (c *ServiceContainer) OpenWorkspaceRoot(path string) (api.WorkspaceActionResult, error) {
	return c.bootstrap.OpenWorkspaceRoot(path)
}

func (c *ServiceContainer) CreateWorkspaceRoot(req api.CreateWorkspaceRequest) (api.WorkspaceActionResult, error) {
	return c.bootstrap.CreateWorkspaceRoot(req)
}

func (c *ServiceContainer) WorkbenchState(workspacePath string) (api.WorkbenchState, error) {
	return c.bootstrap.WorkbenchState(workspacePath)
}

func (c *ServiceContainer) CreatePath(req api.CreatePathRequest) (api.WorkbenchState, error) {
	return c.bootstrap.CreatePath(req)
}

func (c *ServiceContainer) RenamePath(req api.RenamePathRequest) (api.WorkbenchState, error) {
	return c.bootstrap.RenamePath(req)
}

func (c *ServiceContainer) MovePath(req api.MovePathRequest) (api.WorkbenchState, error) {
	return c.bootstrap.MovePath(req)
}

func (c *ServiceContainer) DeletePath(req api.DeletePathRequest) (api.WorkbenchState, error) {
	return c.bootstrap.DeletePath(req)
}

func (c *ServiceContainer) ReadDocument(workspacePath, relativePath string) (api.DocumentState, error) {
	return c.bootstrap.ReadDocument(workspacePath, relativePath)
}

func (c *ServiceContainer) SaveDocument(req api.SaveDocumentRequest) (api.DocumentState, error) {
	return c.bootstrap.SaveDocument(req)
}

func (c *ServiceContainer) WorkspaceIndex(workspacePath string) (api.WorkspaceIndexState, error) {
	return c.bootstrap.WorkspaceIndex(workspacePath)
}

func (c *ServiceContainer) SearchWorkspace(workspacePath, query string) ([]api.SearchHit, error) {
	return c.bootstrap.SearchWorkspace(workspacePath, query)
}

func (c *ServiceContainer) SourceControlState(workspacePath string) (api.SourceControlState, error) {
	return c.bootstrap.SourceControlState(workspacePath)
}

func (c *ServiceContainer) SourceControlDiff(workspacePath, relativePath string) (api.SourceControlDiff, error) {
	return c.bootstrap.SourceControlDiff(workspacePath, relativePath)
}

func (c *ServiceContainer) CommitWorkspace(req api.CommitWorkspaceRequest) (api.SourceControlState, error) {
	return c.bootstrap.CommitWorkspace(req)
}

func (c *ServiceContainer) RestorePath(req api.RestorePathRequest) (api.SourceControlState, error) {
	return c.bootstrap.RestorePath(req)
}

func (c *ServiceContainer) ExportPDF(req api.ExportPDFRequest, outputPath string) (api.ExportPDFResult, error) {
	return c.bootstrap.ExportPDF(req, outputPath)
}

func (c *ServiceContainer) CreateArtifact(req api.CreateArtifactRequest) (api.CreateArtifactResult, error) {
	return c.workbench.CreateArtifact(req)
}

func (c *ServiceContainer) CreateRelationship(req api.CreateRelationshipRequest) (api.CreateRelationshipResult, error) {
	return c.workbench.CreateRelationship(req)
}

func (c *ServiceContainer) GetGraphWorkspaceState(req api.GraphWorkspaceStateRequest) (api.GraphWorkspaceState, error) {
	return c.workbench.GetGraphWorkspaceState(req)
}

func (c *ServiceContainer) ResolveArtifactId(req api.ResolveArtifactIdRequest) (api.ResolveArtifactIdResult, error) {
	return c.workbench.ResolveArtifactId(req)
}

func (c *ServiceContainer) QueryRequirements(req api.RequirementsQueryRequest) (api.RequirementsQueryResult, error) {
	return c.workbench.QueryRequirements(req)
}

func (c *ServiceContainer) GetRequirementsTraceMatrix(req api.RequirementsTraceMatrixRequest) (api.RequirementsTraceMatrixResult, error) {
	return c.workbench.GetRequirementsTraceMatrix(req)
}
