package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	"safecore-desktop/internal/api"
	appsvc "safecore-desktop/internal/app"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx         context.Context
	service     *appsvc.ServiceContainer
	watcherMu   sync.Mutex
	watcher     *appsvc.WorkspaceWatcher
	watchedPath string
}

func NewApp() *App {
	return &App{
		service: appsvc.NewServiceContainer(),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) shutdown(_ context.Context) {
	a.stopWorkspaceWatcher()
}

func (a *App) BootstrapStatus() api.BootstrapStatus {
	return a.service.Status()
}

func (a *App) GetStartupState() api.StartupState {
	return a.service.StartupState()
}

func (a *App) PickWorkspaceRoot() (api.WorkspaceActionResult, error) {
	if a.ctx == nil {
		return api.WorkspaceActionResult{}, errors.New("desktop runtime is not ready")
	}
	path, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Open Workspace Root",
	})
	if err != nil {
		return api.WorkspaceActionResult{}, err
	}
	if path == "" {
		return api.WorkspaceActionResult{Cancelled: true}, nil
	}
	return a.service.OpenWorkspaceRoot(path)
}

func (a *App) CreateWorkspaceRoot(req api.CreateWorkspaceRequest) (api.WorkspaceActionResult, error) {
	return a.service.CreateWorkspaceRoot(req)
}

func (a *App) OpenRecentWorkspace(path string) (api.WorkspaceActionResult, error) {
	return a.service.OpenWorkspaceRoot(path)
}

func (a *App) GetWorkbenchState(workspacePath string) (api.WorkbenchState, error) {
	return a.service.WorkbenchState(workspacePath)
}

func (a *App) CreatePath(req api.CreatePathRequest) (api.WorkbenchState, error) {
	return a.service.CreatePath(req)
}

func (a *App) RenamePath(req api.RenamePathRequest) (api.WorkbenchState, error) {
	return a.service.RenamePath(req)
}

func (a *App) MovePath(req api.MovePathRequest) (api.WorkbenchState, error) {
	return a.service.MovePath(req)
}

func (a *App) DeletePath(req api.DeletePathRequest) (api.WorkbenchState, error) {
	return a.service.DeletePath(req)
}

func (a *App) ReadDocument(workspacePath, relativePath string) (api.DocumentState, error) {
	return a.service.ReadDocument(workspacePath, relativePath)
}

func (a *App) SaveDocument(req api.SaveDocumentRequest) (api.DocumentState, error) {
	return a.service.SaveDocument(req)
}

func (a *App) GetWorkspaceIndex(workspacePath string) (api.WorkspaceIndexState, error) {
	return a.service.WorkspaceIndex(workspacePath)
}

func (a *App) SearchWorkspace(workspacePath, query string) ([]api.SearchHit, error) {
	return a.service.SearchWorkspace(workspacePath, query)
}

func (a *App) GetSourceControlState(workspacePath string) (api.SourceControlState, error) {
	return a.service.SourceControlState(workspacePath)
}

func (a *App) GetSourceControlDiff(workspacePath, relativePath string) (api.SourceControlDiff, error) {
	return a.service.SourceControlDiff(workspacePath, relativePath)
}

func (a *App) CommitWorkspace(req api.CommitWorkspaceRequest) (api.SourceControlState, error) {
	return a.service.CommitWorkspace(req)
}

func (a *App) RestorePath(req api.RestorePathRequest) (api.SourceControlState, error) {
	return a.service.RestorePath(req)
}

func (a *App) StartWorkspaceWatch(workspacePath string) error {
	if a.ctx == nil {
		return errors.New("desktop runtime is not ready")
	}

	cleanPath := filepath.Clean(workspacePath)
	a.watcherMu.Lock()
	defer a.watcherMu.Unlock()

	if a.watcher != nil && filepath.Clean(a.watchedPath) == cleanPath {
		return nil
	}
	if a.watcher != nil {
		_ = a.watcher.Close()
		a.watcher = nil
		a.watchedPath = ""
	}

	watcher, err := appsvc.NewWorkspaceWatcher(cleanPath, func(change api.WorkspaceFileChange) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, "workspace:file-changed", change)
		}
	})
	if err != nil {
		return err
	}

	a.watcher = watcher
	a.watchedPath = cleanPath
	return nil
}

func (a *App) StopWorkspaceWatch() {
	a.stopWorkspaceWatcher()
}

func (a *App) ExportPDF(req api.ExportPDFRequest) (api.ExportPDFResult, error) {
	if a.ctx == nil {
		return api.ExportPDFResult{}, errors.New("desktop runtime is not ready")
	}

	relativePath := filepath.ToSlash(strings.TrimSpace(req.RelativePath))
	baseName := strings.TrimSuffix(filepath.Base(relativePath), filepath.Ext(relativePath))
	if baseName == "" {
		baseName = "export"
	}
	if req.IncludeChildPages {
		baseName += "-with-children"
	}

	outputPath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export PDF",
		DefaultFilename: fmt.Sprintf("%s.pdf", baseName),
		Filters: []runtime.FileFilter{
			{
				DisplayName: "PDF Document (*.pdf)",
				Pattern:     "*.pdf",
			},
		},
	})
	if err != nil {
		return api.ExportPDFResult{}, err
	}
	if outputPath == "" {
		return api.ExportPDFResult{}, errors.New("export cancelled")
	}
	if !strings.HasSuffix(strings.ToLower(outputPath), ".pdf") {
		outputPath += ".pdf"
	}

	return a.service.ExportPDF(req, outputPath)
}

func (a *App) CreateArtifact(req api.CreateArtifactRequest) (api.CreateArtifactResult, error) {
	return a.service.CreateArtifact(req)
}

func (a *App) CreateRelationship(req api.CreateRelationshipRequest) (api.CreateRelationshipResult, error) {
	return a.service.CreateRelationship(req)
}

func (a *App) GetGraphWorkspaceState(req api.GraphWorkspaceStateRequest) (api.GraphWorkspaceState, error) {
	return a.service.GetGraphWorkspaceState(req)
}

func (a *App) ResolveArtifactId(req api.ResolveArtifactIdRequest) (api.ResolveArtifactIdResult, error) {
	return a.service.ResolveArtifactId(req)
}

func (a *App) QueryRequirements(req api.RequirementsQueryRequest) (api.RequirementsQueryResult, error) {
	return a.service.QueryRequirements(req)
}

func (a *App) GetRequirementsTraceMatrix(req api.RequirementsTraceMatrixRequest) (api.RequirementsTraceMatrixResult, error) {
	return a.service.GetRequirementsTraceMatrix(req)
}

func (a *App) stopWorkspaceWatcher() {
	a.watcherMu.Lock()
	defer a.watcherMu.Unlock()

	if a.watcher != nil {
		_ = a.watcher.Close()
		a.watcher = nil
		a.watchedPath = ""
	}
}
