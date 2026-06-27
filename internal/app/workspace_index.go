package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"safecore-desktop/internal/api"
)

var (
	firstHeadingRegex         = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	artifactBlockOpenRegex    = regexp.MustCompile(`^:::(artifact|requirement|architecture|testcase)(.*)$`)
	legacyArtifactHeaderRegex = regexp.MustCompile(`^\[([A-Za-z0-9-]+)\]\s*(.*)$`)
	requirementRefRegex       = regexp.MustCompile(`\{\{req:([^}]+)\}\}`)
	artifactRefRegex          = regexp.MustCompile(`@(?:req|arch|test|id)\(([^)]+)\)`)
	docMacroRegex             = regexp.MustCompile(`\{\{doc:([^}]+)\}\}`)
	sectionMacroRegex         = regexp.MustCompile(`\{\{section:([^}#]+)#([^}]+)\}\}`)
	requirementIDRegex        = regexp.MustCompile(`^[A-Z0-9]+-[A-Z0-9]+-\d+$`)
)

type documentAnalysis struct {
	document     api.IndexedDocument
	requirements []api.RequirementOccurrence
	references   []api.ReferenceOccurrence
	issues       []api.WorkspaceIssue
	content      string
}

type artifactBlock struct {
	directiveKind string
	artifactKind  string
	id            string
	title         string
	line          int
}

func (s *BootstrapService) WorkspaceIndex(workspacePath string) (api.WorkspaceIndexState, error) {
	workspace, err := s.prepareWorkspace(workspacePath, "")
	if err != nil {
		return api.WorkspaceIndexState{}, err
	}

	docPaths, err := collectDocumentPaths(workspace.Path)
	if err != nil {
		return api.WorkspaceIndexState{}, err
	}

	knownPaths := make(map[string]struct{}, len(docPaths))
	for _, rel := range docPaths {
		knownPaths[rel] = struct{}{}
	}

	index := api.WorkspaceIndexState{
		WorkspacePath: workspace.Path,
		Documents:     make([]api.IndexedDocument, 0, len(docPaths)),
	}

	globalRequirements := map[string]string{}

	for _, rel := range docPaths {
		analysis, err := analyzeDocument(workspace.Path, rel, knownPaths)
		if err != nil {
			index.Issues = append(index.Issues, api.WorkspaceIssue{
				Level:        "error",
				Message:      err.Error(),
				RelativePath: rel,
			})
			continue
		}

		index.Documents = append(index.Documents, analysis.document)
		index.Requirements = append(index.Requirements, analysis.requirements...)
		index.References = append(index.References, analysis.references...)
		index.Issues = append(index.Issues, analysis.issues...)

		for _, req := range analysis.requirements {
			if firstPath, exists := globalRequirements[req.ID]; exists && firstPath != req.RelativePath {
				index.Issues = append(index.Issues, api.WorkspaceIssue{
					Level:        "error",
					Message:      fmt.Sprintf("Requirement ID %q is duplicated across workspace documents.", req.ID),
					RelativePath: req.RelativePath,
					Line:         req.Line,
				})
			} else {
				globalRequirements[req.ID] = req.RelativePath
			}
		}
	}

	sort.Slice(index.Documents, func(i, j int) bool {
		return strings.ToLower(index.Documents[i].RelativePath) < strings.ToLower(index.Documents[j].RelativePath)
	})
	sort.Slice(index.Requirements, func(i, j int) bool {
		if index.Requirements[i].ID == index.Requirements[j].ID {
			return index.Requirements[i].RelativePath < index.Requirements[j].RelativePath
		}
		return index.Requirements[i].ID < index.Requirements[j].ID
	})
	sort.Slice(index.References, func(i, j int) bool {
		if index.References[i].SourcePath == index.References[j].SourcePath {
			return index.References[i].Line < index.References[j].Line
		}
		return index.References[i].SourcePath < index.References[j].SourcePath
	})

	return index, nil
}

func (s *BootstrapService) SearchWorkspace(workspacePath, query string) ([]api.SearchHit, error) {
	index, err := s.WorkspaceIndex(workspacePath)
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return nil, nil
	}

	hits := make([]api.SearchHit, 0)
	for _, doc := range index.Documents {
		if strings.Contains(strings.ToLower(doc.RelativePath), q) || strings.Contains(strings.ToLower(doc.Title), q) {
			hits = append(hits, api.SearchHit{
				Kind:         "document",
				RelativePath: doc.RelativePath,
				Title:        doc.Title,
				Snippet:      doc.RelativePath,
			})
		}
		for _, id := range doc.RequirementIDs {
			if strings.Contains(strings.ToLower(id), q) {
				hits = append(hits, api.SearchHit{
					Kind:         "requirement",
					RelativePath: doc.RelativePath,
					Title:        id,
					Snippet:      "Requirement ID match",
				})
			}
		}
	}

	for _, ref := range index.References {
		if strings.Contains(strings.ToLower(ref.Target), q) || strings.Contains(strings.ToLower(ref.Label), q) {
			hits = append(hits, api.SearchHit{
				Kind:         ref.Kind,
				RelativePath: ref.SourcePath,
				Title:        ref.Label,
				Snippet:      ref.Target,
				Line:         ref.Line,
			})
		}
	}

	return hits, nil
}

func collectDocumentPaths(workspacePath string) ([]string, error) {
	var docs []string
	err := filepath.WalkDir(workspacePath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == workspaceDirName {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(strings.ToLower(d.Name()), ".md") {
			return nil
		}
		rel, err := filepath.Rel(workspacePath, path)
		if err != nil {
			return err
		}
		docs = append(docs, filepath.ToSlash(rel))
		return nil
	})
	return docs, err
}

func analyzeDocument(workspacePath, relPath string, knownPaths map[string]struct{}) (documentAnalysis, error) {
	absPath := filepath.Join(workspacePath, filepath.FromSlash(relPath))
	raw, err := os.ReadFile(absPath)
	if err != nil {
		return documentAnalysis{}, fmt.Errorf("read %s: %w", relPath, err)
	}

	content := string(raw)
	lines := strings.Split(content, "\n")
	title := strings.TrimSuffix(filepath.Base(relPath), filepath.Ext(relPath))
	if match := firstHeadingRegex.FindStringSubmatch(content); len(match) > 1 && strings.TrimSpace(match[1]) != "" {
		title = strings.TrimSpace(match[1])
	}

	result := documentAnalysis{
		document: api.IndexedDocument{
			RelativePath:   relPath,
			Title:          title,
			RequirementIDs: []string{},
		},
		content: content,
	}

	artifactBlocks, blockIssues := parseArtifactBlocks(content, relPath)
	result.issues = append(result.issues, blockIssues...)
	localReqs := map[string]int{}
	for _, block := range artifactBlocks {
		if block.id == "" {
			result.issues = append(result.issues, api.WorkspaceIssue{
				Level:        "error",
				Message:      fmt.Sprintf("Artifact block %q is missing an ID.", block.title),
				RelativePath: relPath,
				Line:         block.line,
			})
		} else if !requirementIDRegex.MatchString(block.id) {
			result.issues = append(result.issues, api.WorkspaceIssue{
				Level:        "error",
				Message:      fmt.Sprintf("Artifact ID %q does not match the expected format.", block.id),
				RelativePath: relPath,
				Line:         block.line,
			})
		} else {
			localReqs[block.id]++
			result.document.RequirementIDs = append(result.document.RequirementIDs, block.id)
			result.requirements = append(result.requirements, api.RequirementOccurrence{
				ID:           block.id,
				Title:        block.title,
				RelativePath: relPath,
				Line:         block.line,
			})
		}
	}

	for lineIndex, line := range lines {
		lineNumber := lineIndex + 1

		for _, match := range requirementRefRegex.FindAllStringSubmatch(line, -1) {
			id := strings.TrimSpace(match[1])
			valid := requirementIDRegex.MatchString(id)
			if !valid {
				result.issues = append(result.issues, api.WorkspaceIssue{Level: "warning", Message: fmt.Sprintf("Requirement reference %q is malformed.", id), RelativePath: relPath, Line: lineNumber})
			}
			result.references = append(result.references, api.ReferenceOccurrence{
				Kind:       "requirement-ref",
				SourcePath: relPath,
				Target:     id,
				Label:      id,
				Valid:      valid,
				Line:       lineNumber,
			})
		}

		for _, match := range artifactRefRegex.FindAllStringSubmatch(line, -1) {
			id := strings.TrimSpace(match[1])
			valid := requirementIDRegex.MatchString(id)
			if !valid {
				result.issues = append(result.issues, api.WorkspaceIssue{
					Level:        "warning",
					Message:      fmt.Sprintf("Artifact reference %q is malformed.", id),
					RelativePath: relPath,
					Line:         lineNumber,
				})
			}
			result.references = append(result.references, api.ReferenceOccurrence{
				Kind:       "artifact-ref",
				SourcePath: relPath,
				Target:     id,
				Label:      id,
				Valid:      valid,
				Line:       lineNumber,
			})
		}

		for _, match := range docMacroRegex.FindAllStringSubmatch(line, -1) {
			target := normalizeRelative(match[1])
			_, valid := knownPaths[target]
			if !valid {
				result.issues = append(result.issues, api.WorkspaceIssue{Level: "warning", Message: fmt.Sprintf("Document macro target %q was not found.", target), RelativePath: relPath, Line: lineNumber})
			}
			result.references = append(result.references, api.ReferenceOccurrence{
				Kind:       "doc-macro",
				SourcePath: relPath,
				Target:     target,
				Label:      filepath.Base(target),
				Valid:      valid,
				Line:       lineNumber,
			})
		}

		for _, match := range sectionMacroRegex.FindAllStringSubmatch(line, -1) {
			target := normalizeRelative(match[1])
			heading := strings.TrimSpace(match[2])
			_, valid := knownPaths[target]
			if !valid {
				result.issues = append(result.issues, api.WorkspaceIssue{Level: "warning", Message: fmt.Sprintf("Section macro target %q was not found.", target), RelativePath: relPath, Line: lineNumber})
			}
			result.references = append(result.references, api.ReferenceOccurrence{
				Kind:       "section-macro",
				SourcePath: relPath,
				Target:     target + "#" + heading,
				Label:      heading,
				Valid:      valid,
				Line:       lineNumber,
			})
		}
	}

	for id, count := range localReqs {
		if count > 1 {
			result.issues = append(result.issues, api.WorkspaceIssue{
				Level:        "error",
				Message:      fmt.Sprintf("Requirement ID %q is duplicated in this document.", id),
				RelativePath: relPath,
			})
		}
	}

	sort.Strings(result.document.RequirementIDs)
	return result, nil
}

func normalizeRelative(value string) string {
	return strings.TrimLeft(strings.ReplaceAll(strings.TrimSpace(value), "\\", "/"), "/")
}

func parseArtifactBlocks(content, relPath string) ([]artifactBlock, []api.WorkspaceIssue) {
	lines := strings.Split(content, "\n")
	blocks := make([]artifactBlock, 0)
	issues := make([]api.WorkspaceIssue, 0)

	for index := 0; index < len(lines); index++ {
		matches := artifactBlockOpenRegex.FindStringSubmatch(strings.TrimSpace(lines[index]))
		if len(matches) == 0 {
			continue
		}

		directiveKind := strings.TrimSpace(matches[1])
		headerRemainder := strings.TrimSpace(matches[2])
		lineNumber := index + 1
		if headerRemainder != "" {
			closing := findArtifactBlockTerminator(lines, index+1)
			if closing == -1 {
				issues = append(issues, api.WorkspaceIssue{
					Level:        "error",
					Message:      "Legacy artifact block is missing a closing ::: marker.",
					RelativePath: relPath,
					Line:         lineNumber,
				})
				continue
			}

			blockID := ""
			blockTitle := "Artifact"
			if headerMatch := legacyArtifactHeaderRegex.FindStringSubmatch(headerRemainder); len(headerMatch) > 0 {
				blockID = strings.TrimSpace(headerMatch[1])
				if trimmedTitle := strings.TrimSpace(headerMatch[2]); trimmedTitle != "" {
					blockTitle = trimmedTitle
				}
			} else if headerRemainder != "" {
				blockTitle = headerRemainder
			}

			blocks = append(blocks, artifactBlock{
				directiveKind: directiveKind,
				artifactKind:  defaultArtifactKindForDirective(directiveKind),
				id:            blockID,
				title:         blockTitle,
				line:          lineNumber,
			})
			index = closing
			continue
		}

		metadata, separator := parseArtifactMetadata(lines, index+1)
		if separator == -1 {
			issues = append(issues, api.WorkspaceIssue{
				Level:        "error",
				Message:      "Artifact block is missing the metadata/body separator ::: marker.",
				RelativePath: relPath,
				Line:         lineNumber,
			})
			continue
		}

		closing := findArtifactBlockTerminator(lines, separator+1)
		if closing == -1 {
			issues = append(issues, api.WorkspaceIssue{
				Level:        "error",
				Message:      "Artifact block is missing a closing ::: marker.",
				RelativePath: relPath,
				Line:         lineNumber,
			})
			index = separator
			continue
		}

		artifactKind := strings.TrimSpace(metadata["kind"])
		if artifactKind == "" {
			artifactKind = defaultArtifactKindForDirective(directiveKind)
		}
		title := strings.TrimSpace(metadata["title"])
		if title == "" {
			title = "Artifact"
		}

		blocks = append(blocks, artifactBlock{
			directiveKind: directiveKind,
			artifactKind:  artifactKind,
			id:            strings.TrimSpace(metadata["id"]),
			title:         title,
			line:          lineNumber,
		})
		index = closing
	}

	return blocks, issues
}

func parseArtifactMetadata(lines []string, startIndex int) (map[string]string, int) {
	metadata := make(map[string]string)
	for index := startIndex; index < len(lines); index++ {
		trimmed := strings.TrimSpace(lines[index])
		if trimmed == ":::" {
			return metadata, index
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(lines[index], "  ") || strings.HasPrefix(lines[index], "\t") {
			continue
		}

		parts := strings.SplitN(trimmed, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		if key != "" {
			metadata[key] = value
		}
	}
	return metadata, -1
}

func findArtifactBlockTerminator(lines []string, startIndex int) int {
	for index := startIndex; index < len(lines); index++ {
		if strings.TrimSpace(lines[index]) == ":::" {
			return index
		}
	}
	return -1
}

func defaultArtifactKindForDirective(directiveKind string) string {
	switch directiveKind {
	case "architecture":
		return "architecture_item"
	case "testcase":
		return "test_case"
	default:
		return directiveKind
	}
}
