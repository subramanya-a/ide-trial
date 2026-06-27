package validation

import (
	"fmt"
	"regexp"
	"strings"

	"safecore-desktop/internal/api"
	"safecore-desktop/internal/workbench/graph"
)

var publicIDPattern = regexp.MustCompile(`^[A-Z0-9]+-[A-Z0-9]+-\d{6}$`)

var allowedArtifactKinds = map[string]struct{}{
	"customer_requirement":    {},
	"stakeholder_requirement": {},
	"system_requirement":      {},
	"software_requirement":    {},
	"architecture_item":       {},
	"design_item":             {},
	"test_case":               {},
}

var allowedRelationshipKinds = map[string]struct{}{
	"derives_from": {},
	"refines":      {},
	"satisfies":    {},
	"allocates_to": {},
	"implements":   {},
	"decomposes":   {},
	"verifies":     {},
	"depends_on":   {},
	"impacts":      {},
	"relates_to":   {},
	"documents":    {},
}

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) ValidateNode(node graph.Node, existing []graph.Node) []api.ValidationIssueDTO {
	issues := make([]api.ValidationIssueDTO, 0)

	if strings.TrimSpace(node.NodeKey) == "" || strings.TrimSpace(node.PublicID) == "" || strings.TrimSpace(node.ProjectKey) == "" || strings.TrimSpace(node.ArtifactKind) == "" {
		issues = append(issues, issue("VID-005", "error", "Canonical identity fields are missing.", node, nil))
	}
	if !publicIDPattern.MatchString(strings.TrimSpace(node.PublicID)) {
		issues = append(issues, issue("VID-003", "error", fmt.Sprintf("Primary ID %q does not match the active ID format.", node.PublicID), node, nil))
	}
	if _, ok := allowedArtifactKinds[strings.TrimSpace(node.ArtifactKind)]; !ok {
		issues = append(issues, issue("VSH-002", "error", fmt.Sprintf("Artifact kind %q is not registered.", node.ArtifactKind), node, nil))
	}
	if strings.TrimSpace(node.Title) == "" {
		issues = append(issues, issue("VSH-001", "error", "Artifact title is required.", node, nil))
	}

	for _, existingNode := range existing {
		if existingNode.NodeKey == node.NodeKey {
			continue
		}
		if strings.EqualFold(existingNode.PublicID, node.PublicID) {
			issues = append(issues, issue("VID-001", "error", fmt.Sprintf("Primary ID %q is already in use.", node.PublicID), node, nil))
		}
		for _, alias := range existingNode.Aliases {
			if strings.EqualFold(alias, node.PublicID) {
				issues = append(issues, issue("VID-002", "error", fmt.Sprintf("Primary ID %q conflicts with an existing alias.", node.PublicID), node, nil))
			}
		}
	}

	return issues
}

func (e *Engine) ValidateRelationshipCandidate(kind string, source, target graph.Node, existing []graph.Relationship) []api.ValidationIssueDTO {
	issues := make([]api.ValidationIssueDTO, 0)
	trimmedKind := strings.TrimSpace(kind)

	if _, ok := allowedRelationshipKinds[trimmedKind]; !ok {
		issues = append(issues, issue("VRL-001", "error", fmt.Sprintf("Relationship kind %q is not registered.", trimmedKind), source, nil))
		return issues
	}
	if source.NodeKey == target.NodeKey {
		issues = append(issues, issue("VRL-004", "warning", "Self relationships are not allowed in the current workbench profile.", source, nil))
	}

	switch trimmedKind {
	case "derives_from":
		if !isAllowed(source.ArtifactKind, "stakeholder_requirement", "system_requirement", "software_requirement") || !isAllowed(target.ArtifactKind, "customer_requirement", "stakeholder_requirement", "system_requirement") {
			issues = append(issues, issue("VRL-002", "error", "The derives_from relationship is not allowed between the selected artifact kinds.", source, nil))
		}
	case "verifies":
		if source.ArtifactKind != "test_case" || !isAllowed(target.ArtifactKind, "customer_requirement", "stakeholder_requirement", "system_requirement", "software_requirement", "architecture_item", "design_item") {
			issues = append(issues, issue("VRL-003", "error", "Verification links must point from a test case to a verifiable lifecycle artifact.", source, nil))
		}
	case "implements":
		if source.ArtifactKind != "design_item" || !isAllowed(target.ArtifactKind, "architecture_item", "software_requirement") {
			issues = append(issues, issue("VRL-002", "error", "The implements relationship is only valid from design items to architecture or software requirements.", source, nil))
		}
	case "satisfies":
		if source.ArtifactKind != "architecture_item" || !isAllowed(target.ArtifactKind, "software_requirement", "system_requirement") {
			issues = append(issues, issue("VRL-002", "error", "The satisfies relationship is only valid from architecture items to system or software requirements.", source, nil))
		}
	case "documents":
		if !isAllowed(source.ArtifactKind, "architecture_item", "design_item", "test_case") || !isAllowed(target.ArtifactKind, "architecture_item", "design_item", "software_requirement", "system_requirement") {
			issues = append(issues, issue("VRL-002", "error", "The documents relationship is not allowed between the selected artifact kinds.", source, nil))
		}
	}

	for _, relationship := range existing {
		if relationship.RelationshipKind == trimmedKind && relationship.SourceNodeKey == source.NodeKey && relationship.TargetNodeKey == target.NodeKey {
			issues = append(issues, issue("VRL-005", "error", "An identical relationship already exists.", source, nil))
			break
		}
	}

	return issues
}

func (e *Engine) ValidateWorkspace(nodes []graph.Node, relationships []graph.Relationship) []api.ValidationIssueDTO {
	issues := make([]api.ValidationIssueDTO, 0)
	for _, node := range nodes {
		issues = append(issues, e.ValidateNode(node, nodes)...)
	}

	for _, relationship := range relationships {
		source, sourceOK := findNode(nodes, relationship.SourceNodeKey)
		target, targetOK := findNode(nodes, relationship.TargetNodeKey)
		if !sourceOK || !targetOK {
			issues = append(issues, api.ValidationIssueDTO{
				IssueID:          "relationship-endpoint-missing",
				Severity:         "error",
				Code:             "VRL-002",
				Message:          "Relationship endpoints could not be resolved.",
				ArtifactNodeKey:  relationship.SourceNodeKey,
				ArtifactPublicID: relationship.SourcePublicID,
			})
			continue
		}
		issues = append(issues, e.ValidateRelationshipCandidate(relationship.RelationshipKind, source, target, nil)...)
	}

	for _, node := range nodes {
		switch node.ArtifactKind {
		case "system_requirement":
			if !hasIncomingRelationship(relationships, node.NodeKey, "derives_from") {
				issues = append(issues, issue("VTR-002", "warning", "System requirement has no upstream customer or stakeholder derivation.", node, nil))
			}
			if !hasIncomingRelationshipAny(relationships, node.NodeKey, "satisfies", "implements") {
				issues = append(issues, issue("VSG-001", "warning", "System requirement has no satisfying architecture or design implementation link.", node, nil))
			}
			if !hasIncomingRelationship(relationships, node.NodeKey, "verifies") {
				issues = append(issues, issue("VVR-001", "warning", "System requirement has no linked verification artifact.", node, nil))
			}
		case "software_requirement":
			if !hasIncomingRelationship(relationships, node.NodeKey, "derives_from") {
				issues = append(issues, issue("VTR-003", "warning", "Software requirement has no upstream system derivation.", node, nil))
			}
			if !hasIncomingRelationshipAny(relationships, node.NodeKey, "satisfies", "implements") {
				issues = append(issues, issue("VSG-002", "warning", "Software requirement has no satisfying architecture or design implementation link.", node, nil))
			}
			if !hasIncomingRelationship(relationships, node.NodeKey, "verifies") {
				issues = append(issues, issue("VVR-002", "warning", "Software requirement has no linked verification artifact.", node, nil))
			}
		}
	}

	return dedupeIssues(issues)
}

func SummarizeIssues(issues []api.ValidationIssueDTO) api.ValidationSummaryDTO {
	summary := api.ValidationSummaryDTO{Total: len(issues)}
	for _, issue := range issues {
		switch issue.Severity {
		case "error":
			summary.Errors++
		case "warning":
			summary.Warnings++
		default:
			summary.Infos++
		}
		switch issue.Code {
		case "VTR-002", "VTR-003":
			summary.OrphanCount++
		case "VSG-001", "VSG-002":
			summary.UnsatisfiedCount++
		case "VVR-001", "VVR-002":
			summary.UnverifiedCount++
		}
	}
	return summary
}

func HasErrors(issues []api.ValidationIssueDTO) bool {
	for _, issue := range issues {
		if issue.Severity == "error" {
			return true
		}
	}
	return false
}

func FilterIssuesForArtifact(issues []api.ValidationIssueDTO, nodeKey string) []api.ValidationIssueDTO {
	filtered := make([]api.ValidationIssueDTO, 0)
	for _, issue := range issues {
		if issue.ArtifactNodeKey == nodeKey {
			filtered = append(filtered, issue)
		}
	}
	return filtered
}

func FilterIssuesForNodeKeys(issues []api.ValidationIssueDTO, nodeKeys ...string) []api.ValidationIssueDTO {
	set := make(map[string]struct{}, len(nodeKeys))
	for _, nodeKey := range nodeKeys {
		set[nodeKey] = struct{}{}
	}
	filtered := make([]api.ValidationIssueDTO, 0)
	for _, issue := range issues {
		if _, ok := set[issue.ArtifactNodeKey]; ok {
			filtered = append(filtered, issue)
		}
	}
	return filtered
}

func issue(code, severity, message string, node graph.Node, actions []api.SuggestedActionDTO) api.ValidationIssueDTO {
	return api.ValidationIssueDTO{
		IssueID:          fmt.Sprintf("%s:%s", code, node.NodeKey),
		Severity:         severity,
		Code:             code,
		Message:          message,
		ArtifactNodeKey:  node.NodeKey,
		ArtifactPublicID: node.PublicID,
		SuggestedActions: actions,
	}
}

func isAllowed(actual string, allowed ...string) bool {
	for _, item := range allowed {
		if actual == item {
			return true
		}
	}
	return false
}

func findNode(nodes []graph.Node, nodeKey string) (graph.Node, bool) {
	for _, node := range nodes {
		if node.NodeKey == nodeKey {
			return node, true
		}
	}
	return graph.Node{}, false
}

func hasIncomingRelationship(relationships []graph.Relationship, targetNodeKey, kind string) bool {
	for _, relationship := range relationships {
		if relationship.TargetNodeKey == targetNodeKey && relationship.RelationshipKind == kind {
			return true
		}
	}
	return false
}

func hasIncomingRelationshipAny(relationships []graph.Relationship, targetNodeKey string, kinds ...string) bool {
	for _, kind := range kinds {
		if hasIncomingRelationship(relationships, targetNodeKey, kind) {
			return true
		}
	}
	return false
}

func dedupeIssues(issues []api.ValidationIssueDTO) []api.ValidationIssueDTO {
	filtered := make([]api.ValidationIssueDTO, 0, len(issues))
	seen := make(map[string]struct{}, len(issues))
	for _, issue := range issues {
		key := issue.Code + "|" + issue.ArtifactNodeKey + "|" + issue.Message
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		filtered = append(filtered, issue)
	}
	return filtered
}
