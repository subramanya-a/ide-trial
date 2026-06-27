package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"safecore-desktop/internal/api"
)

var (
	modelAssetExtensions = map[string]struct{}{
		".png": {}, ".jpg": {}, ".jpeg": {}, ".gif": {}, ".webp": {}, ".svg": {}, ".bmp": {},
	}
	modelConfigExtensions = map[string]struct{}{
		".json": {}, ".yaml": {}, ".yml": {}, ".toml": {}, ".ini": {},
	}
	modelAnyHints = map[string]struct{}{
		"model": {}, "shared": {}, "ref": {}, "refs": {}, "reference": {}, "references": {},
		"asset": {}, "assets": {}, "image": {}, "images": {}, "img": {}, "config": {}, ".safecore": {},
	}
	modelDocumentHints = map[string]struct{}{
		"model": {}, "shared": {}, "ref": {}, "refs": {}, "reference": {}, "references": {},
		"template": {}, "templates": {}, ".safecore": {},
	}
	modelConfigHints = map[string]struct{}{
		"config": {}, "model": {}, ".safecore": {},
	}
)

func (s *BootstrapService) WorkbenchState(workspacePath string) (api.WorkbenchState, error) {
	workspace, err := s.prepareWorkspace(workspacePath, "")
	if err != nil {
		return api.WorkbenchState{}, err
	}
	tree, err := s.buildWorkspaceTree(workspace.Path)
	if err != nil {
		return api.WorkbenchState{}, err
	}
	modelTree, err := s.buildModelTree(workspace.Path)
	if err != nil {
		return api.WorkbenchState{}, err
	}
	return api.WorkbenchState{
		Workspace: workspace,
		Tree:      tree,
		ModelTree: modelTree,
		Views: []api.WorkbenchView{
			{Key: "explorer", Label: "Explorer"},
			{Key: "search", Label: "Search"},
			{Key: "source-control", Label: "Source Control"},
		},
	}, nil
}

func (s *BootstrapService) CreatePath(req api.CreatePathRequest) (api.WorkbenchState, error) {
	parentAbs, err := safeWorkspacePath(req.WorkspacePath, req.ParentPath)
	if err != nil {
		return api.WorkbenchState{}, err
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		return api.WorkbenchState{}, errors.New("name is required")
	}
	if strings.ContainsAny(name, `/\`) {
		return api.WorkbenchState{}, errors.New("name must not contain path separators")
	}

	targetAbs := filepath.Join(parentAbs, name)
	rel, err := filepath.Rel(filepath.Clean(req.WorkspacePath), targetAbs)
	if err != nil {
		return api.WorkbenchState{}, fmt.Errorf("resolve target path: %w", err)
	}
	if strings.HasPrefix(rel, "..") {
		return api.WorkbenchState{}, errors.New("target path escapes workspace")
	}

	switch req.NodeType {
	case "folder":
		if err := os.MkdirAll(targetAbs, 0o755); err != nil {
			return api.WorkbenchState{}, fmt.Errorf("create folder: %w", err)
		}
	case "document":
		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			targetAbs += ".md"
			name += ".md"
		}
		if err := os.MkdirAll(filepath.Dir(targetAbs), 0o755); err != nil {
			return api.WorkbenchState{}, fmt.Errorf("create parent folders: %w", err)
		}
		if _, err := os.Stat(targetAbs); err == nil {
			return api.WorkbenchState{}, errors.New("document already exists")
		}
		content := []byte("# " + strings.TrimSuffix(name, filepath.Ext(name)) + "\n\n")
		if err := os.WriteFile(targetAbs, content, 0o644); err != nil {
			return api.WorkbenchState{}, fmt.Errorf("create document: %w", err)
		}
	default:
		return api.WorkbenchState{}, errors.New("unsupported node type")
	}

	return s.WorkbenchState(req.WorkspacePath)
}

func (s *BootstrapService) RenamePath(req api.RenamePathRequest) (api.WorkbenchState, error) {
	sourceAbs, err := safeWorkspacePath(req.WorkspacePath, req.RelativePath)
	if err != nil {
		return api.WorkbenchState{}, err
	}
	newName := strings.TrimSpace(req.NewName)
	if newName == "" {
		return api.WorkbenchState{}, errors.New("new name is required")
	}
	if strings.ContainsAny(newName, `/\`) {
		return api.WorkbenchState{}, errors.New("new name must not contain path separators")
	}

	targetAbs := filepath.Join(filepath.Dir(sourceAbs), newName)
	if err := os.Rename(sourceAbs, targetAbs); err != nil {
		return api.WorkbenchState{}, fmt.Errorf("rename path: %w", err)
	}
	return s.WorkbenchState(req.WorkspacePath)
}

func (s *BootstrapService) MovePath(req api.MovePathRequest) (api.WorkbenchState, error) {
	sourceAbs, err := safeWorkspacePath(req.WorkspacePath, req.SourceRelative)
	if err != nil {
		return api.WorkbenchState{}, err
	}
	targetParentAbs, err := safeWorkspacePath(req.WorkspacePath, req.TargetParentPath)
	if err != nil {
		return api.WorkbenchState{}, err
	}

	targetAbs := filepath.Join(targetParentAbs, filepath.Base(sourceAbs))
	if err := os.Rename(sourceAbs, targetAbs); err != nil {
		return api.WorkbenchState{}, fmt.Errorf("move path: %w", err)
	}
	return s.WorkbenchState(req.WorkspacePath)
}

func (s *BootstrapService) DeletePath(req api.DeletePathRequest) (api.WorkbenchState, error) {
	targetAbs, err := safeWorkspacePath(req.WorkspacePath, req.RelativePath)
	if err != nil {
		return api.WorkbenchState{}, err
	}
	if err := os.RemoveAll(targetAbs); err != nil {
		return api.WorkbenchState{}, fmt.Errorf("delete path: %w", err)
	}
	return s.WorkbenchState(req.WorkspacePath)
}

func (s *BootstrapService) ReadDocument(workspacePath, relativePath string) (api.DocumentState, error) {
	targetAbs, err := safeWorkspacePath(workspacePath, relativePath)
	if err != nil {
		return api.DocumentState{}, err
	}

	info, err := os.Stat(targetAbs)
	if err != nil {
		return api.DocumentState{}, fmt.Errorf("read document stat: %w", err)
	}
	if info.IsDir() {
		return api.DocumentState{}, errors.New("selected path is a folder")
	}

	content, err := os.ReadFile(targetAbs)
	if err != nil {
		return api.DocumentState{}, fmt.Errorf("read document: %w", err)
	}

	return api.DocumentState{
		WorkspacePath: workspacePath,
		RelativePath:  relativePath,
		Name:          filepath.Base(relativePath),
		Content:       string(content),
	}, nil
}

func (s *BootstrapService) SaveDocument(req api.SaveDocumentRequest) (api.DocumentState, error) {
	targetAbs, err := safeWorkspacePath(req.WorkspacePath, req.RelativePath)
	if err != nil {
		return api.DocumentState{}, err
	}

	info, err := os.Stat(targetAbs)
	if err != nil {
		return api.DocumentState{}, fmt.Errorf("save document stat: %w", err)
	}
	if info.IsDir() {
		return api.DocumentState{}, errors.New("selected path is a folder")
	}

	tmpPath := targetAbs + ".tmp"
	if err := os.WriteFile(tmpPath, []byte(req.Content), 0o644); err != nil {
		return api.DocumentState{}, fmt.Errorf("write temp document: %w", err)
	}
	if err := os.Rename(tmpPath, targetAbs); err != nil {
		_ = os.Remove(tmpPath)
		return api.DocumentState{}, fmt.Errorf("replace document: %w", err)
	}

	return api.DocumentState{
		WorkspacePath: req.WorkspacePath,
		RelativePath:  req.RelativePath,
		Name:          filepath.Base(req.RelativePath),
		Content:       req.Content,
	}, nil
}

func (s *BootstrapService) buildWorkspaceTree(workspacePath string) (*api.WorkspaceTreeNode, error) {
	root := &api.WorkspaceTreeNode{
		Name:         filepath.Base(workspacePath),
		RelativePath: "",
		NodeType:     "workspace",
	}

	if err := walkWorkspaceChildren(workspacePath, "", root); err != nil {
		return nil, err
	}
	return root, nil
}

func (s *BootstrapService) buildModelTree(workspacePath string) (*api.WorkspaceTreeNode, error) {
	root := &api.WorkspaceTreeNode{
		Name:         "Model",
		RelativePath: "__model__",
		NodeType:     "model-root",
	}
	groups := []*api.WorkspaceTreeNode{
		{Name: "Reference Assets", RelativePath: "__model__/assets", NodeType: "model-group"},
		{Name: "Reference Docs", RelativePath: "__model__/docs", NodeType: "model-group"},
		{Name: "Markdown Config", RelativePath: "__model__/config", NodeType: "model-group"},
	}

	if err := walkModelChildren(workspacePath, "", groups); err != nil {
		return nil, err
	}

	for _, group := range groups {
		sortTreeChildren(group)
		if len(group.Children) > 0 {
			root.Children = append(root.Children, group)
		}
	}
	return root, nil
}

func walkWorkspaceChildren(workspacePath, rel string, parent *api.WorkspaceTreeNode) error {
	currentAbs := filepath.Join(workspacePath, filepath.FromSlash(rel))
	entries, err := os.ReadDir(currentAbs)
	if err != nil {
		return fmt.Errorf("read workspace tree: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	for _, entry := range entries {
		if entry.Name() == workspaceDirName {
			continue
		}
		childRel := filepath.ToSlash(filepath.Join(rel, entry.Name()))
		if entry.IsDir() {
			node := &api.WorkspaceTreeNode{
				Name:         entry.Name(),
				RelativePath: childRel,
				NodeType:     "folder",
			}
			if err := walkWorkspaceChildren(workspacePath, childRel, node); err != nil {
				return err
			}
			parent.Children = append(parent.Children, node)
			continue
		}

		if strings.HasSuffix(strings.ToLower(entry.Name()), ".md") {
			parent.Children = append(parent.Children, &api.WorkspaceTreeNode{
				Name:         entry.Name(),
				RelativePath: childRel,
				NodeType:     "document",
			})
		}
	}

	return nil
}

func walkModelChildren(workspacePath, rel string, groups []*api.WorkspaceTreeNode) error {
	currentAbs := filepath.Join(workspacePath, filepath.FromSlash(rel))
	entries, err := os.ReadDir(currentAbs)
	if err != nil {
		return fmt.Errorf("read model tree: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	for _, entry := range entries {
		if entry.Name() == ".git" {
			continue
		}

		childRel := filepath.ToSlash(filepath.Join(rel, entry.Name()))
		if entry.IsDir() {
			if err := walkModelChildren(workspacePath, childRel, groups); err != nil {
				return err
			}
			continue
		}

		groupIndex, nodeType, ok := classifyModelPath(childRel)
		if !ok {
			continue
		}
		insertModelNode(groups[groupIndex], childRel, nodeType)
	}

	return nil
}

func classifyModelPath(relativePath string) (int, string, bool) {
	normalized := strings.ToLower(filepath.ToSlash(relativePath))
	segments := strings.Split(normalized, "/")
	fileName := segments[len(segments)-1]
	ext := filepath.Ext(fileName)
	folderSegments := segments[:max(0, len(segments)-1)]
	hasAnyHint := hasPathHint(folderSegments, modelAnyHints)
	hasDocumentHint := hasPathHint(folderSegments, modelDocumentHints)
	hasConfigHint := hasPathHint(folderSegments, modelConfigHints)

	if _, ok := modelAssetExtensions[ext]; ok && hasAnyHint {
		return 0, "asset", true
	}
	if ext == ".md" && hasDocumentHint {
		return 1, "document", true
	}
	if _, ok := modelConfigExtensions[ext]; ok && (hasConfigHint || strings.Contains(fileName, "config")) {
		return 2, "config", true
	}

	return 0, "", false
}

func hasPathHint(segments []string, hints map[string]struct{}) bool {
	for _, segment := range segments {
		if _, ok := hints[segment]; ok {
			return true
		}
	}
	return false
}

func insertModelNode(group *api.WorkspaceTreeNode, relativePath, nodeType string) {
	segments := strings.Split(filepath.ToSlash(relativePath), "/")
	parent := group
	for index, segment := range segments[:max(0, len(segments)-1)] {
		folderID := fmt.Sprintf("%s/%s", group.RelativePath, strings.Join(segments[:index+1], "/"))
		parent = ensureModelFolder(parent, segment, folderID)
	}

	parent.Children = append(parent.Children, &api.WorkspaceTreeNode{
		Name:         segments[len(segments)-1],
		RelativePath: filepath.ToSlash(relativePath),
		NodeType:     nodeType,
	})
}

func ensureModelFolder(parent *api.WorkspaceTreeNode, name, syntheticPath string) *api.WorkspaceTreeNode {
	for _, child := range parent.Children {
		if child.NodeType == "folder" && child.Name == name && child.RelativePath == syntheticPath {
			return child
		}
	}

	node := &api.WorkspaceTreeNode{
		Name:         name,
		RelativePath: syntheticPath,
		NodeType:     "folder",
	}
	parent.Children = append(parent.Children, node)
	return node
}

func sortTreeChildren(node *api.WorkspaceTreeNode) {
	if node == nil || len(node.Children) == 0 {
		return
	}

	sort.Slice(node.Children, func(i, j int) bool {
		leftFolderLike := node.Children[i].NodeType == "folder" || node.Children[i].NodeType == "model-group"
		rightFolderLike := node.Children[j].NodeType == "folder" || node.Children[j].NodeType == "model-group"
		if leftFolderLike != rightFolderLike {
			return leftFolderLike
		}
		return strings.ToLower(node.Children[i].Name) < strings.ToLower(node.Children[j].Name)
	})

	for _, child := range node.Children {
		sortTreeChildren(child)
	}
}

func safeWorkspacePath(workspacePath, rel string) (string, error) {
	root := filepath.Clean(strings.TrimSpace(workspacePath))
	if root == "" {
		return "", errors.New("workspace path is required")
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve workspace root: %w", err)
	}

	cleanRel := filepath.Clean(strings.TrimSpace(rel))
	if cleanRel == "." {
		cleanRel = ""
	}

	target := absRoot
	if cleanRel != "" {
		target = filepath.Join(absRoot, cleanRel)
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", fmt.Errorf("resolve target path: %w", err)
	}
	relativeCheck, err := filepath.Rel(absRoot, absTarget)
	if err != nil {
		return "", fmt.Errorf("validate target path: %w", err)
	}
	if strings.HasPrefix(relativeCheck, "..") {
		return "", errors.New("path escapes workspace root")
	}
	return absTarget, nil
}
