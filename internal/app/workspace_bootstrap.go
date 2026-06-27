package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"safecore-desktop/internal/api"
)

const (
	appDirName        = "SafeCoreDesktop"
	recentFileName    = "recent-workspaces.json"
	workspaceDirName  = ".safecore"
	workspaceMetaName = "workspace.json"
)

type recentWorkspaceEntry struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	LastOpened string `json:"lastOpened"`
}

type workspaceMeta struct {
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func (s *BootstrapService) StartupState() api.StartupState {
	recents := s.listRecentWorkspaces()
	return api.StartupState{
		Status:           s.Status(),
		RecentWorkspaces: recents,
		ThemeOptions: []api.ThemeOption{
			{Key: "system", Label: "System", Description: "Use the system appearance and switch automatically."},
			{Key: "dark", Label: "Dark", Description: "Use a dark-first VS Code-like workbench theme."},
			{Key: "light", Label: "Light", Description: "Use a clean light theme for the welcome screen and workbench."},
		},
		FirstLaunch: len(recents) == 0,
	}
}

func (s *BootstrapService) OpenWorkspaceRoot(path string) (api.WorkspaceActionResult, error) {
	workspace, err := s.prepareWorkspace(path, "")
	if err != nil {
		return api.WorkspaceActionResult{}, err
	}
	return api.WorkspaceActionResult{
		Workspace: workspace,
	}, nil
}

func (s *BootstrapService) CreateWorkspaceRoot(req api.CreateWorkspaceRequest) (api.WorkspaceActionResult, error) {
	path, err := normalizeWorkspaceRootPath(req.Path)
	if err != nil {
		return api.WorkspaceActionResult{}, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = filepath.Base(path)
	}
	if strings.ContainsAny(name, `/\`) {
		return api.WorkspaceActionResult{}, errors.New("workspace name must not contain path separators")
	}
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return api.WorkspaceActionResult{}, errors.New("workspace root path points to a file; choose or create a folder instead")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return api.WorkspaceActionResult{}, explainWorkspaceAccessError(path, err)
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return api.WorkspaceActionResult{}, fmt.Errorf("create workspace root %q: %w", path, err)
	}

	metaPath := filepath.Join(path, workspaceDirName, workspaceMetaName)
	if _, err := os.Stat(metaPath); errors.Is(err, os.ErrNotExist) {
		now := time.Now().UTC().Format(time.RFC3339)
		meta := workspaceMeta{
			Name:      name,
			CreatedAt: now,
			UpdatedAt: now,
		}
		if err := writeJSON(metaPath, meta); err != nil {
			return api.WorkspaceActionResult{}, err
		}
	}

	workspace, err := s.prepareWorkspace(path, name)
	if err != nil {
		return api.WorkspaceActionResult{}, err
	}
	return api.WorkspaceActionResult{
		Created:   true,
		Workspace: workspace,
	}, nil
}

func (s *BootstrapService) prepareWorkspace(path string, fallbackName string) (api.WorkspaceSummary, error) {
	normalizedPath, err := normalizeWorkspaceRootPath(path)
	if err != nil {
		return api.WorkspaceSummary{}, err
	}

	info, err := os.Stat(normalizedPath)
	if err != nil {
		return api.WorkspaceSummary{}, explainWorkspaceAccessError(normalizedPath, err)
	}
	if !info.IsDir() {
		return api.WorkspaceSummary{}, errors.New("workspace root must be a folder")
	}

	meta, hasConfig, err := ensureWorkspaceMeta(normalizedPath, fallbackName)
	if err != nil {
		return api.WorkspaceSummary{}, err
	}

	summary := api.WorkspaceSummary{
		Name:      meta.Name,
		Path:      normalizedPath,
		HasConfig: hasConfig,
		OrgCount:  countOrgDirectories(normalizedPath),
	}

	if err := s.touchRecent(summary); err != nil {
		return api.WorkspaceSummary{}, err
	}
	summary.LastOpened = time.Now().UTC().Format(time.RFC3339)
	return summary, nil
}

func (s *BootstrapService) listRecentWorkspaces() []api.WorkspaceSummary {
	file := s.recentFilePath()
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil
	}

	var entries []recentWorkspaceEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil
	}

	now := time.Now().UTC()
	summaries := make([]api.WorkspaceSummary, 0, len(entries))
	prunedEntries := make([]recentWorkspaceEntry, 0, len(entries))
	seenPaths := map[string]struct{}{}
	for _, entry := range entries {
		normalizedPath, pathErr := normalizeWorkspaceRootPath(entry.Path)
		if pathErr != nil {
			continue
		}
		pathKey := strings.ToLower(normalizedPath)
		if _, exists := seenPaths[pathKey]; exists {
			continue
		}

		info, err := os.Stat(normalizedPath)
		if err != nil || !info.IsDir() {
			continue
		}
		seenPaths[pathKey] = struct{}{}
		hasConfig := fileExists(filepath.Join(normalizedPath, workspaceDirName, workspaceMetaName))
		summaries = append(summaries, api.WorkspaceSummary{
			Name:       entry.Name,
			Path:       normalizedPath,
			HasConfig:  hasConfig,
			OrgCount:   countOrgDirectories(normalizedPath),
			LastOpened: entry.LastOpened,
		})
		prunedEntries = append(prunedEntries, recentWorkspaceEntry{
			Name:       entry.Name,
			Path:       normalizedPath,
			LastOpened: entry.LastOpened,
		})
	}

	sort.SliceStable(summaries, func(i, j int) bool {
		ti, _ := time.Parse(time.RFC3339, summaries[i].LastOpened)
		tj, _ := time.Parse(time.RFC3339, summaries[j].LastOpened)
		if ti.IsZero() {
			ti = now.Add(-time.Hour)
		}
		if tj.IsZero() {
			tj = now.Add(-2 * time.Hour)
		}
		return tj.Before(ti)
	})

	if len(prunedEntries) != len(entries) {
		_ = writeJSON(file, prunedEntries)
	}
	return summaries
}

func (s *BootstrapService) touchRecent(workspace api.WorkspaceSummary) error {
	if err := os.MkdirAll(s.appConfigDir, 0o755); err != nil {
		return fmt.Errorf("create app config dir: %w", err)
	}

	current := s.listRecentWorkspaces()
	entries := make([]recentWorkspaceEntry, 0, len(current)+1)
	entries = append(entries, recentWorkspaceEntry{
		Name:       workspace.Name,
		Path:       workspace.Path,
		LastOpened: time.Now().UTC().Format(time.RFC3339),
	})

	for _, item := range current {
		if strings.EqualFold(filepath.Clean(item.Path), filepath.Clean(workspace.Path)) {
			continue
		}
		entries = append(entries, recentWorkspaceEntry{
			Name:       item.Name,
			Path:       item.Path,
			LastOpened: item.LastOpened,
		})
		if len(entries) >= 8 {
			break
		}
	}

	return writeJSON(s.recentFilePath(), entries)
}

func (s *BootstrapService) recentFilePath() string {
	return filepath.Join(s.appConfigDir, recentFileName)
}

func ensureWorkspaceMeta(path, fallbackName string) (workspaceMeta, bool, error) {
	metaPath := filepath.Join(path, workspaceDirName, workspaceMetaName)
	if err := os.MkdirAll(filepath.Dir(metaPath), 0o755); err != nil {
		return workspaceMeta{}, false, fmt.Errorf("create workspace config dir: %w", err)
	}

	if b, err := os.ReadFile(metaPath); err == nil {
		var meta workspaceMeta
		if err := json.Unmarshal(b, &meta); err == nil {
			if meta.Name == "" {
				meta.Name = resolveWorkspaceName(path, fallbackName)
			}
			if meta.UpdatedAt == "" {
				meta.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			}
			_ = writeJSON(metaPath, meta)
			return meta, true, nil
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	meta := workspaceMeta{
		Name:      resolveWorkspaceName(path, fallbackName),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := writeJSON(metaPath, meta); err != nil {
		return workspaceMeta{}, false, err
	}
	return meta, true, nil
}

func resolveWorkspaceName(path, fallbackName string) string {
	if strings.TrimSpace(fallbackName) != "" {
		return fallbackName
	}
	base := filepath.Base(path)
	if strings.TrimSpace(base) != "" && base != "." && base != string(filepath.Separator) {
		return base
	}
	return "Workspace Root"
}

func countOrgDirectories(path string) int {
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if strings.EqualFold(entry.Name(), workspaceDirName) {
			continue
		}
		count++
	}
	return count
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create parent directories: %w", err)
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}

func normalizeWorkspaceRootPath(path string) (string, error) {
	raw := strings.TrimSpace(path)
	if raw == "" {
		return "", errors.New("choose a workspace root folder first")
	}
	cleaned := filepath.Clean(raw)
	absPath, err := filepath.Abs(cleaned)
	if err != nil {
		return "", fmt.Errorf("resolve workspace path: %w", err)
	}
	return absPath, nil
}

func explainWorkspaceAccessError(path string, err error) error {
	switch {
	case errors.Is(err, os.ErrNotExist):
		return fmt.Errorf("workspace folder %q was not found", path)
	case errors.Is(err, os.ErrPermission):
		return fmt.Errorf("workspace folder %q cannot be opened because access is denied", path)
	default:
		return fmt.Errorf("workspace folder %q could not be opened: %w", path, err)
	}
}
