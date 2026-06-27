package app

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"safecore-desktop/internal/api"
)

func (s *BootstrapService) SourceControlState(workspacePath string) (api.SourceControlState, error) {
	workspace, err := s.prepareWorkspace(workspacePath, "")
	if err != nil {
		return api.SourceControlState{}, err
	}
	if err := ensureGitRepository(workspace.Path); err != nil {
		return api.SourceControlState{}, err
	}

	branch := gitCurrentBranch(workspace.Path)
	changedFiles, err := gitChangedFiles(workspace.Path)
	if err != nil {
		return api.SourceControlState{}, err
	}
	history, err := gitHistory(workspace.Path, 15)
	if err != nil {
		return api.SourceControlState{}, err
	}

	return api.SourceControlState{
		WorkspacePath:   workspace.Path,
		RepositoryReady: true,
		Branch:          branch,
		HasChanges:      len(changedFiles) > 0,
		ChangedFiles:    changedFiles,
		History:         history,
	}, nil
}

func (s *BootstrapService) SourceControlDiff(workspacePath, relativePath string) (api.SourceControlDiff, error) {
	workspace, err := s.prepareWorkspace(workspacePath, "")
	if err != nil {
		return api.SourceControlDiff{}, err
	}
	if err := ensureGitRepository(workspace.Path); err != nil {
		return api.SourceControlDiff{}, err
	}

	relPath := normalizeRelative(relativePath)
	if relPath == "" {
		return api.SourceControlDiff{}, fmt.Errorf("relative path is required")
	}

	changedFiles, err := gitChangedFiles(workspace.Path)
	if err != nil {
		return api.SourceControlDiff{}, err
	}

	var selected *api.SourceControlFile
	for i := range changedFiles {
		if changedFiles[i].RelativePath == relPath {
			selected = &changedFiles[i]
			break
		}
	}
	if selected == nil {
		return api.SourceControlDiff{
			RelativePath: relPath,
			Content:      "No diff is available for the selected path.",
		}, nil
	}

	targetAbs, err := safeWorkspacePath(workspace.Path, relPath)
	if err != nil {
		return api.SourceControlDiff{}, err
	}

	if selected.StagedStatus == "?" && selected.WorktreeStatus == "?" {
		content, readErr := os.ReadFile(targetAbs)
		if readErr != nil {
			return api.SourceControlDiff{
				RelativePath: relPath,
				Content:      "Untracked file is pending add, but the current file contents could not be read.",
			}, nil
		}
		return api.SourceControlDiff{
			RelativePath: relPath,
			Content:      "Untracked file pending first commit.\n\n" + string(content),
		}, nil
	}

	sections := make([]string, 0, 2)
	if out, diffErr := runGit(workspace.Path, "diff", "--", relPath); diffErr == nil && strings.TrimSpace(out) != "" {
		sections = append(sections, "Unstaged Changes\n\n"+out)
	}
	if out, diffErr := runGit(workspace.Path, "diff", "--cached", "--", relPath); diffErr == nil && strings.TrimSpace(out) != "" {
		sections = append(sections, "Staged Changes\n\n"+out)
	}

	if len(sections) == 0 {
		if !fileExists(targetAbs) {
			sections = append(sections, "File deleted on disk. Use Restore to recover the last committed version.")
		} else {
			sections = append(sections, "Git reports the file as changed, but no textual diff is currently available.")
		}
	}

	return api.SourceControlDiff{
		RelativePath: relPath,
		Content:      strings.Join(sections, "\n\n"),
	}, nil
}

func (s *BootstrapService) CommitWorkspace(req api.CommitWorkspaceRequest) (api.SourceControlState, error) {
	workspace, err := s.prepareWorkspace(req.WorkspacePath, "")
	if err != nil {
		return api.SourceControlState{}, err
	}
	if err := ensureGitRepository(workspace.Path); err != nil {
		return api.SourceControlState{}, err
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		return api.SourceControlState{}, fmt.Errorf("commit message is required")
	}

	state, err := s.SourceControlState(workspace.Path)
	if err != nil {
		return api.SourceControlState{}, err
	}
	if !state.HasChanges {
		return api.SourceControlState{}, fmt.Errorf("there are no saved changes to commit")
	}

	if _, err := runGit(workspace.Path, "add", "-A"); err != nil {
		return api.SourceControlState{}, err
	}
	if _, err := runGit(workspace.Path, "commit", "-m", message); err != nil {
		return api.SourceControlState{}, err
	}

	return s.SourceControlState(workspace.Path)
}

func (s *BootstrapService) RestorePath(req api.RestorePathRequest) (api.SourceControlState, error) {
	workspace, err := s.prepareWorkspace(req.WorkspacePath, "")
	if err != nil {
		return api.SourceControlState{}, err
	}
	if err := ensureGitRepository(workspace.Path); err != nil {
		return api.SourceControlState{}, err
	}

	relPath := normalizeRelative(req.RelativePath)
	if relPath == "" {
		return api.SourceControlState{}, fmt.Errorf("relative path is required")
	}

	changedFiles, err := gitChangedFiles(workspace.Path)
	if err != nil {
		return api.SourceControlState{}, err
	}

	var selected *api.SourceControlFile
	for i := range changedFiles {
		if changedFiles[i].RelativePath == relPath {
			selected = &changedFiles[i]
			break
		}
	}
	if selected == nil {
		return s.SourceControlState(workspace.Path)
	}

	targetAbs, err := safeWorkspacePath(workspace.Path, relPath)
	if err != nil {
		return api.SourceControlState{}, err
	}

	if selected.StagedStatus == "?" && selected.WorktreeStatus == "?" {
		_ = os.RemoveAll(targetAbs)
		return s.SourceControlState(workspace.Path)
	}

	if gitHasHead(workspace.Path) {
		if _, err := runGit(workspace.Path, "restore", "--source=HEAD", "--staged", "--worktree", "--", relPath); err != nil {
			return api.SourceControlState{}, err
		}
		return s.SourceControlState(workspace.Path)
	}

	if _, err := runGit(workspace.Path, "rm", "-f", "--cached", "--ignore-unmatch", "--", relPath); err != nil {
		return api.SourceControlState{}, err
	}
	_ = os.RemoveAll(targetAbs)
	return s.SourceControlState(workspace.Path)
}

func ensureGitRepository(workspacePath string) error {
	if _, err := runGit(workspacePath, "rev-parse", "--is-inside-work-tree"); err == nil {
		return nil
	}
	if _, err := runGit(workspacePath, "init", "-b", "main"); err != nil {
		if _, fallbackErr := runGit(workspacePath, "init"); fallbackErr != nil {
			return fallbackErr
		}
	}
	return ensureWorkspaceGitignore(workspacePath)
}

func ensureWorkspaceGitignore(workspacePath string) error {
	gitignorePath := filepath.Join(workspacePath, ".gitignore")
	const ignoreEntry = ".safecore/"

	current, err := os.ReadFile(gitignorePath)
	if err == nil {
		for _, line := range strings.Split(strings.ReplaceAll(string(current), "\r\n", "\n"), "\n") {
			if strings.TrimSpace(line) == ignoreEntry {
				return nil
			}
		}
	}

	var content string
	if len(current) > 0 {
		content = strings.TrimRight(string(current), "\r\n") + "\n" + ignoreEntry + "\n"
	} else {
		content = ignoreEntry + "\n"
	}
	return os.WriteFile(gitignorePath, []byte(content), 0o644)
}

func gitCurrentBranch(workspacePath string) string {
	out, err := runGit(workspacePath, "branch", "--show-current")
	if err == nil && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	out, err = runGit(workspacePath, "rev-parse", "--abbrev-ref", "HEAD")
	if err == nil && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	return "main"
}

func gitHasHead(workspacePath string) bool {
	_, err := runGit(workspacePath, "rev-parse", "--verify", "HEAD")
	return err == nil
}

func gitChangedFiles(workspacePath string) ([]api.SourceControlFile, error) {
	out, err := runGit(workspacePath, "status", "--porcelain=v1", "--untracked-files=all")
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	changes := make([]api.SourceControlFile, 0, len(lines))
	for _, line := range lines {
		if len(line) < 3 {
			continue
		}

		relPath := strings.TrimSpace(line[3:])
		if relPath == "" {
			continue
		}
		if strings.Contains(relPath, " -> ") {
			parts := strings.Split(relPath, " -> ")
			relPath = parts[len(parts)-1]
		}

		relPath = filepath.ToSlash(strings.Trim(relPath, `"`))
		if strings.HasPrefix(relPath, workspaceDirName+"/") || strings.HasPrefix(relPath, ".git/") {
			continue
		}

		stagedStatus := string(line[0])
		worktreeStatus := string(line[1])
		changes = append(changes, api.SourceControlFile{
			RelativePath:   relPath,
			StagedStatus:   stagedStatus,
			WorktreeStatus: worktreeStatus,
			StatusLabel:    describeGitStatus(stagedStatus, worktreeStatus),
		})
	}

	sort.Slice(changes, func(i, j int) bool {
		return strings.ToLower(changes[i].RelativePath) < strings.ToLower(changes[j].RelativePath)
	})
	return changes, nil
}

func gitHistory(workspacePath string, limit int) ([]api.SourceControlCommit, error) {
	out, err := runGit(workspacePath, "log", fmt.Sprintf("-n%d", limit), "--date=iso-strict", "--pretty=format:%H%x1f%h%x1f%an%x1f%ad%x1f%s")
	if err != nil {
		if strings.Contains(err.Error(), "does not have any commits yet") {
			return nil, nil
		}
		return nil, err
	}

	lines := strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n")
	commits := make([]api.SourceControlCommit, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Split(line, "\x1f")
		if len(fields) < 5 {
			continue
		}
		commits = append(commits, api.SourceControlCommit{
			Hash:      fields[0],
			ShortHash: fields[1],
			Author:    fields[2],
			Date:      fields[3],
			Summary:   fields[4],
		})
	}
	return commits, nil
}

func describeGitStatus(stagedStatus, worktreeStatus string) string {
	if stagedStatus == "?" && worktreeStatus == "?" {
		return "Untracked"
	}

	statuses := make([]string, 0, 2)
	if label := gitStatusLabel(stagedStatus); label != "" {
		statuses = append(statuses, "Staged "+label)
	}
	if label := gitStatusLabel(worktreeStatus); label != "" {
		statuses = append(statuses, label)
	}
	if len(statuses) == 0 {
		return "Changed"
	}
	return strings.Join(statuses, " + ")
}

func gitStatusLabel(value string) string {
	switch value {
	case "M":
		return "Modified"
	case "A":
		return "Added"
	case "D":
		return "Deleted"
	case "R":
		return "Renamed"
	case "C":
		return "Copied"
	case "U":
		return "Conflicted"
	default:
		return ""
	}
}

func runGit(workspacePath string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = workspacePath

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = strings.TrimSpace(stdout.String())
		}
		if message == "" {
			message = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), message)
	}

	return stdout.String(), nil
}
