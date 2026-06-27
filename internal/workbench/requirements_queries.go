package workbench

import (
	"path/filepath"
	"sort"
	"strings"

	"safecore-desktop/internal/api"
	"safecore-desktop/internal/workbench/graph"
	"safecore-desktop/internal/workbench/validation"
)

var requirementsQueryPresets = []string{
	"all_gaps",
	"missing_incoming",
	"missing_outgoing",
	"unverified",
	"unsatisfied",
	"review_queue",
}

var requirementsFilterPresets = []api.RequirementsFilterPreset{
	{
		Key:           "all_items",
		Label:         "All Items",
		Description:   "Show all requirement artifacts without narrowing the lifecycle scope.",
		DefaultPreset: "all_gaps",
		UserScope:     "all",
	},
	{
		Key:           "systems_review",
		Label:         "Systems Review",
		Description:   "Focus on system and software requirements that need review attention.",
		DefaultPreset: "review_queue",
		UserScope:     "all",
		ArtifactKinds: []string{"system_requirement", "software_requirement"},
	},
	{
		Key:           "verification_gaps",
		Label:         "Verification Gaps",
		Description:   "Focus on lifecycle artifacts missing verification coverage.",
		DefaultPreset: "unverified",
		UserScope:     "all",
	},
	{
		Key:           "safety_scope",
		Label:         "Safety Scope",
		Description:   "Focus on safety-tagged lifecycle artifacts and their open gaps.",
		DefaultPreset: "all_gaps",
		UserScope:     "all",
		Tags:          []string{"safety"},
	},
	{
		Key:           "my_scope",
		Label:         "My Scope",
		Description:   "Apply ownership-scoped filtering for the current user or responsibility context.",
		DefaultPreset: "review_queue",
		UserScope:     "my_scope",
	},
}

type requirementsTraceMatrixDefinition struct {
	Key               string
	Label             string
	RelationshipKinds []string
	SourceKinds       []string
	TargetKinds       []string
}

var requirementsTraceMatrixDefinitions = []requirementsTraceMatrixDefinition{
	{
		Key:               "stakeholder_derives_from_customer",
		Label:             "Stakeholder Derives From Customer",
		RelationshipKinds: []string{"derives_from"},
		SourceKinds:       []string{"stakeholder_requirement"},
		TargetKinds:       []string{"customer_requirement"},
	},
	{
		Key:               "system_derives_from_stakeholder",
		Label:             "System Derives From Stakeholder",
		RelationshipKinds: []string{"derives_from"},
		SourceKinds:       []string{"system_requirement"},
		TargetKinds:       []string{"stakeholder_requirement"},
	},
	{
		Key:               "software_derives_from_system",
		Label:             "Software Derives From System",
		RelationshipKinds: []string{"derives_from"},
		SourceKinds:       []string{"software_requirement"},
		TargetKinds:       []string{"system_requirement"},
	},
	{
		Key:               "architecture_satisfies_requirements",
		Label:             "Architecture Satisfies Requirements",
		RelationshipKinds: []string{"satisfies"},
		SourceKinds:       []string{"architecture_item"},
		TargetKinds:       []string{"system_requirement", "software_requirement"},
	},
	{
		Key:               "design_implements_arch_or_requirement",
		Label:             "Design Implements Architecture Or Requirement",
		RelationshipKinds: []string{"implements"},
		SourceKinds:       []string{"design_item"},
		TargetKinds:       []string{"architecture_item", "software_requirement"},
	},
	{
		Key:               "tests_verify_lifecycle",
		Label:             "Tests Verify Lifecycle Artifacts",
		RelationshipKinds: []string{"verifies"},
		SourceKinds:       []string{"test_case"},
		TargetKinds:       []string{"customer_requirement", "stakeholder_requirement", "system_requirement", "software_requirement", "architecture_item", "design_item"},
	},
}

func (f *Facade) QueryRequirements(req api.RequirementsQueryRequest) (api.RequirementsQueryResult, error) {
	if err := f.loadWorkspace(req.WorkspacePath); err != nil {
		return api.RequirementsQueryResult{}, err
	}

	effectiveReq := applyRequirementsSavedFilter(req)
	nodes := filterRequirementQueryNodes(f.graph.SnapshotNodes(), effectiveReq)
	relationships := filterRequirementQueryRelationships(f.graph.SnapshotRelationships(), nodes)
	issues := f.validator.ValidateWorkspace(nodes, relationships)
	rows, counts := buildRequirementGapRows(nodes, relationships, issues, normalizeRequirementsQueryPreset(effectiveReq.Preset))

	total := len(rows)
	maxResults := effectiveReq.MaxResults
	if maxResults <= 0 {
		maxResults = 100
	}
	if len(rows) > maxResults {
		rows = rows[:maxResults]
	}

	return api.RequirementsQueryResult{
		Preset:                normalizeRequirementsQueryPreset(effectiveReq.Preset),
		AvailablePresets:      append([]string(nil), requirementsQueryPresets...),
		AppliedSavedFilterKey: strings.TrimSpace(effectiveReq.SavedFilterKey),
		AppliedUserScope:      normalizedRequirementsUserScope(effectiveReq.UserScope),
		FilterPresets:         cloneRequirementsFilterPresets(),
		Total:                 total,
		CountsByGapKind:       counts,
		Rows:                  rows,
		ValidationSummary:     validation.SummarizeIssues(issues),
	}, nil
}

func (f *Facade) GetRequirementsTraceMatrix(req api.RequirementsTraceMatrixRequest) (api.RequirementsTraceMatrixResult, error) {
	if err := f.loadWorkspace(req.WorkspacePath); err != nil {
		return api.RequirementsTraceMatrixResult{}, err
	}

	effectiveReq := applyRequirementsSavedFilter(api.RequirementsQueryRequest{
		WorkspacePath:  req.WorkspacePath,
		ProjectKey:     req.ProjectKey,
		SavedFilterKey: req.SavedFilterKey,
		UserScope:      req.UserScope,
		OwnerScopes:    append([]string(nil), req.OwnerScopes...),
		ArtifactKinds:  append([]string(nil), req.ArtifactKinds...),
		Statuses:       append([]string(nil), req.Statuses...),
		Tags:           append([]string(nil), req.Tags...),
		Variants:       append([]string(nil), req.Variants...),
		TargetedFors:   append([]string(nil), req.TargetedFors...),
	})
	nodes := filterRequirementQueryNodes(f.graph.SnapshotNodes(), effectiveReq)
	relationships := filterRequirementQueryRelationships(f.graph.SnapshotRelationships(), nodes)

	return api.RequirementsTraceMatrixResult{
		AppliedSavedFilterKey: strings.TrimSpace(effectiveReq.SavedFilterKey),
		AppliedUserScope:      normalizedRequirementsUserScope(effectiveReq.UserScope),
		FilterPresets:         cloneRequirementsFilterPresets(),
		Rows:                  buildRequirementsTraceMatrixRows(nodes, relationships),
	}, nil
}

func buildRequirementGapRows(
	nodes []graph.Node,
	relationships []graph.Relationship,
	issues []api.ValidationIssueDTO,
	preset string,
) ([]api.RequirementsGapRow, map[string]int) {
	incoming := make(map[string][]graph.Relationship)
	outgoing := make(map[string][]graph.Relationship)
	for _, relationship := range relationships {
		incoming[relationship.TargetNodeKey] = append(incoming[relationship.TargetNodeKey], relationship)
		outgoing[relationship.SourceNodeKey] = append(outgoing[relationship.SourceNodeKey], relationship)
	}

	issuesByNode := make(map[string][]api.ValidationIssueDTO)
	for _, issue := range issues {
		if strings.TrimSpace(issue.ArtifactNodeKey) == "" {
			continue
		}
		issuesByNode[issue.ArtifactNodeKey] = append(issuesByNode[issue.ArtifactNodeKey], issue)
	}

	rows := make([]api.RequirementsGapRow, 0)
	counts := make(map[string]int)
	seen := make(map[string]struct{})

	addRow := func(
		node graph.Node,
		gapKind string,
		severity string,
		summary string,
		details string,
		validationCode string,
		incomingCount int,
		outgoingCount int,
	) {
		if !matchesRequirementsQueryPreset(preset, gapKind, severity) {
			return
		}

		gapKey := node.NodeKey + "|" + gapKind
		if gapKind == "validation_issue" && validationCode != "" {
			gapKey += "|" + validationCode
		}
		if _, ok := seen[gapKey]; ok {
			return
		}
		seen[gapKey] = struct{}{}
		counts[gapKind]++

		sourcePath := ""
		if raw, ok := node.Fields["source_path"].(string); ok {
			sourcePath = raw
		}

		rows = append(rows, api.RequirementsGapRow{
			GapKey:         gapKey,
			GapKind:        gapKind,
			Severity:       severity,
			Summary:        summary,
			Details:        details,
			ValidationCode: validationCode,
			Artifact:       artifactDTOFromNode(node),
			SourcePath:     sourcePath,
			IncomingCount:  incomingCount,
			OutgoingCount:  outgoingCount,
		})
	}

	for _, node := range nodes {
		incomingCount := len(incoming[node.NodeKey])
		outgoingCount := len(outgoing[node.NodeKey])

		if shouldTrackMissingIncoming(node.ArtifactKind) && incomingCount == 0 {
			addRow(
				node,
				"missing_incoming",
				"warning",
				"Artifact has no incoming trace links.",
				"Incoming coverage is empty for this lifecycle artifact.",
				"",
				incomingCount,
				outgoingCount,
			)
		}
		if shouldTrackMissingOutgoing(node.ArtifactKind) && outgoingCount == 0 {
			addRow(
				node,
				"missing_outgoing",
				"warning",
				"Artifact has no outgoing trace links.",
				"Downstream coverage is empty for this lifecycle artifact.",
				"",
				incomingCount,
				outgoingCount,
			)
		}
		if shouldTrackUnverified(node.ArtifactKind) && !hasIncomingRelationshipKind(incoming[node.NodeKey], "verifies") {
			addRow(
				node,
				"unverified",
				"warning",
				"Artifact has no linked verification coverage.",
				"No incoming verification relationship is present for this artifact.",
				"",
				incomingCount,
				outgoingCount,
			)
		}
		if shouldTrackUnsatisfied(node.ArtifactKind) && !hasIncomingRelationshipKind(incoming[node.NodeKey], "satisfies", "implements") {
			addRow(
				node,
				"unsatisfied",
				"warning",
				"Requirement has no satisfying architecture or implementation trace.",
				"No incoming satisfies or implements relationship is present for this requirement.",
				"",
				incomingCount,
				outgoingCount,
			)
		}

		for _, issue := range issuesByNode[node.NodeKey] {
			gapKind := gapKindForValidationIssue(issue.Code)
			addRow(
				node,
				gapKind,
				normalizeValidationSeverity(issue.Severity),
				issue.Message,
				issue.Message,
				issue.Code,
				incomingCount,
				outgoingCount,
			)
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		leftRank := validationSeverityRank(rows[i].Severity)
		rightRank := validationSeverityRank(rows[j].Severity)
		if leftRank != rightRank {
			return leftRank > rightRank
		}
		if rows[i].GapKind != rows[j].GapKind {
			return rows[i].GapKind < rows[j].GapKind
		}
		if rows[i].Artifact.PublicID != rows[j].Artifact.PublicID {
			return rows[i].Artifact.PublicID < rows[j].Artifact.PublicID
		}
		return rows[i].Artifact.UpdatedAt > rows[j].Artifact.UpdatedAt
	})

	return rows, counts
}

func filterRequirementQueryNodes(nodes []graph.Node, req api.RequirementsQueryRequest) []graph.Node {
	workspacePath := filepath.Clean(strings.TrimSpace(req.WorkspacePath))
	projectKey := strings.ToUpper(strings.TrimSpace(req.ProjectKey))
	artifactKinds := stringSet(req.ArtifactKinds, false)
	statuses := stringSet(req.Statuses, true)
	tags := stringSet(req.Tags, true)
	variants := stringSet(req.Variants, true)
	targetedFors := stringSet(req.TargetedFors, true)
	ownerScopes := stringSet(req.OwnerScopes, true)

	filtered := make([]graph.Node, 0, len(nodes))
	for _, node := range nodes {
		if workspacePath != "" && workspacePath != "." && filepath.Clean(node.WorkspacePath) != workspacePath {
			continue
		}
		if projectKey != "" && !strings.EqualFold(node.ProjectKey, projectKey) {
			continue
		}
		if len(artifactKinds) > 0 {
			if _, ok := artifactKinds[strings.TrimSpace(node.ArtifactKind)]; !ok {
				continue
			}
		}
		if len(statuses) > 0 {
			if _, ok := statuses[strings.ToLower(strings.TrimSpace(node.Status))]; !ok {
				continue
			}
		}
		if len(tags) > 0 && !nodeContainsAllTags(node, tags) {
			continue
		}
		if len(variants) > 0 && !nodeFieldMatchesAny(node, variants, "variant", "variants") {
			continue
		}
		if len(targetedFors) > 0 && !nodeFieldMatchesAny(node, targetedFors, "targeted_for", "targetedFor", "target") {
			continue
		}
		if len(ownerScopes) > 0 && !nodeFieldMatchesAny(node, ownerScopes, "owner", "owner_scope", "responsible_scope", "ownerScope") {
			continue
		}
		filtered = append(filtered, node)
	}
	return filtered
}

func filterRequirementQueryRelationships(relationships []graph.Relationship, nodes []graph.Node) []graph.Relationship {
	nodeKeys := make(map[string]struct{}, len(nodes))
	for _, node := range nodes {
		nodeKeys[node.NodeKey] = struct{}{}
	}

	filtered := make([]graph.Relationship, 0, len(relationships))
	for _, relationship := range relationships {
		if _, ok := nodeKeys[relationship.SourceNodeKey]; !ok {
			continue
		}
		if _, ok := nodeKeys[relationship.TargetNodeKey]; !ok {
			continue
		}
		filtered = append(filtered, relationship)
	}
	return filtered
}

func artifactDTOFromNode(node graph.Node) api.ArtifactDTO {
	return api.ArtifactDTO{
		NodeKey:       node.NodeKey,
		PublicID:      node.PublicID,
		Aliases:       append([]string(nil), node.Aliases...),
		WorkspacePath: node.WorkspacePath,
		ProjectKey:    node.ProjectKey,
		ArtifactKind:  node.ArtifactKind,
		TypeCode:      node.TypeCode,
		Title:         node.Title,
		Status:        node.Status,
		Tags:          append([]string(nil), node.Tags...),
		Fields:        cloneMap(node.Fields),
		CreatedAt:     node.CreatedAt,
		UpdatedAt:     node.UpdatedAt,
	}
}

func buildRequirementsTraceMatrixRows(nodes []graph.Node, relationships []graph.Relationship) []api.RequirementsTraceMatrixRow {
	nodeByKey := make(map[string]graph.Node, len(nodes))
	for _, node := range nodes {
		nodeByKey[node.NodeKey] = node
	}

	rows := make([]api.RequirementsTraceMatrixRow, 0, len(requirementsTraceMatrixDefinitions))
	for _, definition := range requirementsTraceMatrixDefinitions {
		sourceKinds := stringSet(definition.SourceKinds, false)
		targetKinds := stringSet(definition.TargetKinds, false)
		relationshipKinds := stringSet(definition.RelationshipKinds, true)
		coveredSources := make(map[string]struct{})
		sourceArtifactCount := 0
		targetArtifactCount := 0
		linkedRelationshipCount := 0

		for _, node := range nodes {
			if _, ok := sourceKinds[node.ArtifactKind]; ok {
				sourceArtifactCount++
			}
			if _, ok := targetKinds[node.ArtifactKind]; ok {
				targetArtifactCount++
			}
		}

		for _, relationship := range relationships {
			source, sourceOK := nodeByKey[relationship.SourceNodeKey]
			target, targetOK := nodeByKey[relationship.TargetNodeKey]
			if !sourceOK || !targetOK {
				continue
			}
			if _, ok := sourceKinds[source.ArtifactKind]; !ok {
				continue
			}
			if _, ok := targetKinds[target.ArtifactKind]; !ok {
				continue
			}
			if _, ok := relationshipKinds[strings.ToLower(strings.TrimSpace(relationship.RelationshipKind))]; !ok {
				continue
			}
			linkedRelationshipCount++
			coveredSources[source.NodeKey] = struct{}{}
		}

		rows = append(rows, api.RequirementsTraceMatrixRow{
			Key:                     definition.Key,
			Label:                   definition.Label,
			RelationshipKinds:       append([]string(nil), definition.RelationshipKinds...),
			SourceKinds:             append([]string(nil), definition.SourceKinds...),
			TargetKinds:             append([]string(nil), definition.TargetKinds...),
			SourceArtifactCount:     sourceArtifactCount,
			TargetArtifactCount:     targetArtifactCount,
			LinkedRelationshipCount: linkedRelationshipCount,
			CoveredSourceCount:      len(coveredSources),
			UncoveredSourceCount:    maxInt(sourceArtifactCount-len(coveredSources), 0),
		})
	}

	return rows
}

func applyRequirementsSavedFilter(req api.RequirementsQueryRequest) api.RequirementsQueryRequest {
	effective := req
	preset := requirementsFilterPresetByKey(req.SavedFilterKey)
	if preset == nil {
		effective.UserScope = normalizedRequirementsUserScope(req.UserScope)
		return effective
	}

	if strings.TrimSpace(effective.Preset) == "" {
		effective.Preset = preset.DefaultPreset
	}
	if strings.TrimSpace(effective.UserScope) == "" {
		effective.UserScope = preset.UserScope
	}
	effective.SavedFilterKey = preset.Key
	effective.ArtifactKinds = mergeStringLists(preset.ArtifactKinds, effective.ArtifactKinds)
	effective.Statuses = mergeStringLists(preset.Statuses, effective.Statuses)
	effective.Tags = mergeStringLists(preset.Tags, effective.Tags)
	effective.Variants = mergeStringLists(preset.Variants, effective.Variants)
	effective.TargetedFors = mergeStringLists(preset.TargetedFors, effective.TargetedFors)
	effective.UserScope = normalizedRequirementsUserScope(effective.UserScope)
	return effective
}

func cloneRequirementsFilterPresets() []api.RequirementsFilterPreset {
	cloned := make([]api.RequirementsFilterPreset, 0, len(requirementsFilterPresets))
	for _, preset := range requirementsFilterPresets {
		cloned = append(cloned, api.RequirementsFilterPreset{
			Key:           preset.Key,
			Label:         preset.Label,
			Description:   preset.Description,
			DefaultPreset: preset.DefaultPreset,
			UserScope:     preset.UserScope,
			ArtifactKinds: append([]string(nil), preset.ArtifactKinds...),
			Statuses:      append([]string(nil), preset.Statuses...),
			Tags:          append([]string(nil), preset.Tags...),
			Variants:      append([]string(nil), preset.Variants...),
			TargetedFors:  append([]string(nil), preset.TargetedFors...),
		})
	}
	return cloned
}

func requirementsFilterPresetByKey(key string) *api.RequirementsFilterPreset {
	normalized := strings.TrimSpace(strings.ToLower(key))
	for i := range requirementsFilterPresets {
		if strings.EqualFold(requirementsFilterPresets[i].Key, normalized) {
			return &requirementsFilterPresets[i]
		}
	}
	return nil
}

func normalizeRequirementsQueryPreset(preset string) string {
	normalized := strings.TrimSpace(strings.ToLower(preset))
	for _, candidate := range requirementsQueryPresets {
		if normalized == candidate {
			return candidate
		}
	}
	return "all_gaps"
}

func matchesRequirementsQueryPreset(preset, gapKind, severity string) bool {
	switch preset {
	case "missing_incoming":
		return gapKind == "missing_incoming"
	case "missing_outgoing":
		return gapKind == "missing_outgoing"
	case "unverified":
		return gapKind == "unverified"
	case "unsatisfied":
		return gapKind == "unsatisfied"
	case "review_queue":
		return severity == "error" || severity == "warning"
	default:
		return true
	}
}

func gapKindForValidationIssue(code string) string {
	switch {
	case strings.HasPrefix(code, "VVR-"):
		return "unverified"
	case strings.HasPrefix(code, "VSG-"):
		return "unsatisfied"
	default:
		return "validation_issue"
	}
}

func shouldTrackMissingIncoming(artifactKind string) bool {
	switch artifactKind {
	case "stakeholder_requirement", "system_requirement", "software_requirement", "architecture_item", "design_item", "test_case":
		return true
	default:
		return false
	}
}

func shouldTrackMissingOutgoing(artifactKind string) bool {
	switch artifactKind {
	case "customer_requirement", "stakeholder_requirement", "system_requirement", "software_requirement", "architecture_item", "design_item":
		return true
	default:
		return false
	}
}

func shouldTrackUnverified(artifactKind string) bool {
	switch artifactKind {
	case "customer_requirement", "stakeholder_requirement", "system_requirement", "software_requirement", "architecture_item", "design_item":
		return true
	default:
		return false
	}
}

func shouldTrackUnsatisfied(artifactKind string) bool {
	switch artifactKind {
	case "system_requirement", "software_requirement":
		return true
	default:
		return false
	}
}

func hasIncomingRelationshipKind(relationships []graph.Relationship, kinds ...string) bool {
	if len(relationships) == 0 {
		return false
	}
	allowed := stringSet(kinds, true)
	for _, relationship := range relationships {
		if _, ok := allowed[strings.ToLower(strings.TrimSpace(relationship.RelationshipKind))]; ok {
			return true
		}
	}
	return false
}

func nodeContainsAllTags(node graph.Node, required map[string]struct{}) bool {
	nodeTags := make(map[string]struct{}, len(node.Tags))
	for _, tag := range node.Tags {
		nodeTags[strings.ToLower(strings.TrimSpace(tag))] = struct{}{}
	}
	for tag := range required {
		if _, ok := nodeTags[tag]; !ok {
			return false
		}
	}
	return true
}

func stringSet(values []string, toLower bool) map[string]struct{} {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if toLower {
			trimmed = strings.ToLower(trimmed)
		}
		set[trimmed] = struct{}{}
	}
	return set
}

func mergeStringLists(base, override []string) []string {
	if len(base) == 0 && len(override) == 0 {
		return nil
	}
	merged := make([]string, 0, len(base)+len(override))
	seen := make(map[string]struct{}, len(base)+len(override))
	for _, group := range [][]string{base, override} {
		for _, value := range group {
			trimmed := strings.TrimSpace(value)
			if trimmed == "" {
				continue
			}
			key := strings.ToLower(trimmed)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			merged = append(merged, trimmed)
		}
	}
	return merged
}

func normalizedRequirementsUserScope(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "my_scope":
		return "my_scope"
	case "team_scope":
		return "team_scope"
	default:
		return "all"
	}
}

func nodeFieldMatchesAny(node graph.Node, expected map[string]struct{}, fieldKeys ...string) bool {
	for _, fieldKey := range fieldKeys {
		for _, value := range fieldStringValues(node.Fields[fieldKey]) {
			if _, ok := expected[strings.ToLower(strings.TrimSpace(value))]; ok {
				return true
			}
		}
	}
	return false
}

func fieldStringValues(value any) []string {
	switch typed := value.(type) {
	case string:
		trimmed := strings.TrimSpace(typed)
		if trimmed == "" {
			return nil
		}
		return []string{trimmed}
	case []string:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			trimmed := strings.TrimSpace(item)
			if trimmed != "" {
				values = append(values, trimmed)
			}
		}
		return values
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			values = append(values, fieldStringValues(item)...)
		}
		return values
	default:
		return nil
	}
}

func maxInt(left, right int) int {
	if left > right {
		return left
	}
	return right
}

func validationSeverityRank(severity string) int {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "error":
		return 3
	case "warning":
		return 2
	default:
		return 1
	}
}

func normalizeValidationSeverity(severity string) string {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "error":
		return "error"
	case "warning":
		return "warning"
	default:
		return "info"
	}
}
