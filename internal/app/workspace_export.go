package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"safecore-desktop/internal/api"

	"github.com/go-pdf/fpdf"
)

type exportDocument struct {
	RelativePath string
	Title        string
	Content      string
}

var (
	markdownHeadingRegex = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	numberedListRegex    = regexp.MustCompile(`^\d+\.\s+`)
)

func (s *BootstrapService) ExportPDF(req api.ExportPDFRequest, outputPath string) (api.ExportPDFResult, error) {
	workspace, err := s.prepareWorkspace(req.WorkspacePath, "")
	if err != nil {
		return api.ExportPDFResult{}, err
	}

	relativePath := normalizeRelative(req.RelativePath)
	if relativePath == "" {
		return api.ExportPDFResult{}, fmt.Errorf("relative path is required")
	}
	if !strings.HasSuffix(strings.ToLower(relativePath), ".md") {
		return api.ExportPDFResult{}, fmt.Errorf("PDF export requires a markdown document")
	}
	if strings.TrimSpace(outputPath) == "" {
		return api.ExportPDFResult{}, fmt.Errorf("output path is required")
	}

	tree, err := s.buildWorkspaceTree(workspace.Path)
	if err != nil {
		return api.ExportPDFResult{}, err
	}

	overrideMap := map[string]string{}
	for _, item := range req.DocumentOverrides {
		key := normalizeRelative(item.RelativePath)
		if key == "" {
			continue
		}
		overrideMap[key] = item.Content
	}

	documents, err := collectExportDocuments(workspace.Path, tree, relativePath, req.IncludeChildPages, overrideMap)
	if err != nil {
		return api.ExportPDFResult{}, err
	}
	if len(documents) == 0 {
		return api.ExportPDFResult{}, fmt.Errorf("no exportable markdown documents were found")
	}

	if err := generatePDF(outputPath, documents, req.IncludeChildPages); err != nil {
		return api.ExportPDFResult{}, err
	}

	return api.ExportPDFResult{
		OutputPath:    outputPath,
		DocumentCount: len(documents),
	}, nil
}

func collectExportDocuments(workspacePath string, tree *api.WorkspaceTreeNode, rootRelativePath string, includeChildren bool, overrides map[string]string) ([]exportDocument, error) {
	rootNode := findTreeNode(tree, rootRelativePath)
	if rootNode == nil || rootNode.NodeType != "document" {
		return nil, fmt.Errorf("document %q was not found in the workspace tree", rootRelativePath)
	}

	documents := []exportDocument{}
	seen := map[string]struct{}{}

	appendDocument := func(relativePath string) error {
		normalized := normalizeRelative(relativePath)
		if normalized == "" {
			return nil
		}
		if _, exists := seen[normalized]; exists {
			return nil
		}

		content, err := readExportContent(workspacePath, normalized, overrides)
		if err != nil {
			return err
		}

		title := documentTitle(normalized, content)
		documents = append(documents, exportDocument{
			RelativePath: normalized,
			Title:        title,
			Content:      content,
		})
		seen[normalized] = struct{}{}
		return nil
	}

	if err := appendDocument(rootRelativePath); err != nil {
		return nil, err
	}
	if !includeChildren {
		return documents, nil
	}

	childFolderPath := strings.TrimSuffix(rootRelativePath, filepath.Ext(rootRelativePath))
	childFolderNode := findTreeNode(tree, childFolderPath)
	if childFolderNode == nil || childFolderNode.NodeType != "folder" {
		return documents, nil
	}

	if err := appendMarkdownDescendants(workspacePath, childFolderNode, overrides, seen, &documents); err != nil {
		return nil, err
	}
	return documents, nil
}

func appendMarkdownDescendants(workspacePath string, node *api.WorkspaceTreeNode, overrides map[string]string, seen map[string]struct{}, documents *[]exportDocument) error {
	if node == nil {
		return nil
	}

	if node.NodeType == "document" && strings.HasSuffix(strings.ToLower(node.RelativePath), ".md") {
		normalized := normalizeRelative(node.RelativePath)
		if _, exists := seen[normalized]; !exists {
			content, err := readExportContent(workspacePath, normalized, overrides)
			if err != nil {
				return err
			}
			*documents = append(*documents, exportDocument{
				RelativePath: normalized,
				Title:        documentTitle(normalized, content),
				Content:      content,
			})
			seen[normalized] = struct{}{}
		}
	}

	for _, child := range node.Children {
		if err := appendMarkdownDescendants(workspacePath, child, overrides, seen, documents); err != nil {
			return err
		}
	}
	return nil
}

func readExportContent(workspacePath, relativePath string, overrides map[string]string) (string, error) {
	if content, ok := overrides[relativePath]; ok {
		return content, nil
	}
	targetAbs, err := safeWorkspacePath(workspacePath, relativePath)
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(targetAbs)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func findTreeNode(node *api.WorkspaceTreeNode, relativePath string) *api.WorkspaceTreeNode {
	if node == nil {
		return nil
	}
	if normalizeRelative(node.RelativePath) == normalizeRelative(relativePath) {
		return node
	}
	for _, child := range node.Children {
		if found := findTreeNode(child, relativePath); found != nil {
			return found
		}
	}
	return nil
}

func documentTitle(relativePath, content string) string {
	if match := firstHeadingRegex.FindStringSubmatch(content); len(match) > 1 {
		return strings.TrimSpace(match[1])
	}
	base := filepath.Base(relativePath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

func generatePDF(outputPath string, documents []exportDocument, includeChildren bool) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("SafeCore Export", false)
	pdf.SetAuthor("SafeCore Desktop", false)
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 16)

	if includeChildren && len(documents) > 1 {
		pdf.AddPage()
		pdf.SetFont("Arial", "B", 18)
		pdf.CellFormat(0, 10, "Table of Contents", "", 1, "", false, 0, "")
		pdf.Ln(2)
		pdf.SetFont("Arial", "", 11)
		for index, doc := range documents {
			title := fmt.Sprintf("%d. %s", index+1, doc.Title)
			pdf.MultiCell(0, 6, title, "", "L", false)
			pdf.SetFont("Arial", "I", 9)
			pdf.SetTextColor(100, 100, 100)
			pdf.MultiCell(0, 5, doc.RelativePath, "", "L", false)
			pdf.SetTextColor(0, 0, 0)
			pdf.SetFont("Arial", "", 11)
			pdf.Ln(1)
		}
	}

	for index, doc := range documents {
		pdf.AddPage()
		renderExportDocument(pdf, doc, index+1, len(documents), includeChildren)
	}

	if err := pdf.OutputFileAndClose(outputPath); err != nil {
		return fmt.Errorf("write PDF: %w", err)
	}
	return nil
}

func renderExportDocument(pdf *fpdf.Fpdf, doc exportDocument, position, total int, includeChildren bool) {
	pdf.SetFont("Arial", "B", 20)
	pdf.MultiCell(0, 10, doc.Title, "", "L", false)
	pdf.Ln(1)

	pdf.SetFont("Arial", "I", 9)
	pdf.SetTextColor(100, 100, 100)
	meta := doc.RelativePath
	if includeChildren && total > 1 {
		meta = fmt.Sprintf("%s  |  Section %d of %d", meta, position, total)
	}
	pdf.MultiCell(0, 5, meta, "", "L", false)
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(3)

	renderMarkdownToPDF(pdf, doc.Content)
}

func renderMarkdownToPDF(pdf *fpdf.Fpdf, markdown string) {
	lines := strings.Split(strings.ReplaceAll(markdown, "\r\n", "\n"), "\n")
	var paragraph []string
	inCodeBlock := false
	var codeLines []string

	flushParagraph := func() {
		if len(paragraph) == 0 {
			return
		}
		pdf.SetFont("Arial", "", 11)
		pdf.MultiCell(0, 6, strings.Join(paragraph, " "), "", "L", false)
		pdf.Ln(1)
		paragraph = nil
	}

	flushCodeBlock := func() {
		if len(codeLines) == 0 {
			return
		}
		pdf.SetFont("Courier", "", 9)
		pdf.SetFillColor(245, 247, 250)
		pdf.MultiCell(0, 5, strings.Join(codeLines, "\n"), "1", "L", true)
		pdf.Ln(1)
		codeLines = nil
	}

	for _, rawLine := range lines {
		line := strings.TrimRight(rawLine, " \t")
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") {
			flushParagraph()
			if inCodeBlock {
				flushCodeBlock()
			}
			inCodeBlock = !inCodeBlock
			continue
		}

		if inCodeBlock {
			codeLines = append(codeLines, line)
			continue
		}

		if trimmed == "" {
			flushParagraph()
			pdf.Ln(1)
			continue
		}

		if match := markdownHeadingRegex.FindStringSubmatch(trimmed); len(match) == 3 {
			flushParagraph()
			renderHeading(pdf, len(match[1]), stripInlineMarkdown(match[2]))
			continue
		}

		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			flushParagraph()
			pdf.SetFont("Arial", "", 11)
			pdf.MultiCell(0, 6, "- "+stripInlineMarkdown(strings.TrimSpace(trimmed[2:])), "", "L", false)
			continue
		}

		if numberedListRegex.MatchString(trimmed) {
			flushParagraph()
			pdf.SetFont("Arial", "", 11)
			pdf.MultiCell(0, 6, stripInlineMarkdown(trimmed), "", "L", false)
			continue
		}

		if strings.HasPrefix(trimmed, ">") {
			flushParagraph()
			pdf.SetFont("Arial", "I", 11)
			pdf.SetTextColor(70, 70, 70)
			pdf.MultiCell(0, 6, stripInlineMarkdown(strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))), "", "L", false)
			pdf.SetTextColor(0, 0, 0)
			pdf.Ln(1)
			continue
		}

		if strings.HasPrefix(trimmed, ":::") {
			flushParagraph()
			pdf.SetFont("Arial", "B", 11)
			pdf.MultiCell(0, 6, strings.ToUpper(stripInlineMarkdown(strings.TrimPrefix(trimmed, ":::"))), "", "L", false)
			continue
		}

		if strings.HasPrefix(trimmed, "|") {
			flushParagraph()
			pdf.SetFont("Courier", "", 9)
			pdf.MultiCell(0, 5, stripInlineMarkdown(trimmed), "", "L", false)
			continue
		}

		paragraph = append(paragraph, stripInlineMarkdown(trimmed))
	}

	flushParagraph()
	flushCodeBlock()
}

func renderHeading(pdf *fpdf.Fpdf, level int, text string) {
	size := 18 - (level-1)*2
	if size < 10 {
		size = 10
	}
	pdf.SetFont("Arial", "B", float64(size))
	pdf.MultiCell(0, 7, text, "", "L", false)
	pdf.Ln(1)
}

func stripInlineMarkdown(value string) string {
	replacer := strings.NewReplacer(
		"**", "",
		"__", "",
		"*", "",
		"_", "",
		"`", "",
		"~~", "",
	)
	cleaned := replacer.Replace(value)
	linkRegex := regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
	cleaned = linkRegex.ReplaceAllString(cleaned, "$1")
	imageRegex := regexp.MustCompile(`!\[([^\]]*)\]\([^)]+\)`)
	cleaned = imageRegex.ReplaceAllString(cleaned, "$1")
	return strings.TrimSpace(cleaned)
}
