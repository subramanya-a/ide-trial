# Backend DTO Contract

## 1. Purpose

This document defines the backend data transfer object contract for the SafeCore requirements workbench.

It provides the implementation-facing payload model connecting:

- plugin API
- canonical traceability graph
- immutable IDs
- Markdown directive authoring
- Sphinx import and migration
- validation and gap analysis
- governed export

This contract is intended to guide:

- Go backend DTO definitions
- Wails command signatures
- TypeScript frontend type definitions
- plugin-service boundary design

## 2. Contract Design Principles

- DTOs are transport contracts, not persistence models
- DTOs expose `public_id` but never require the frontend to own `node_key` creation
- DTOs are explicit and versionable
- commands are grouped by business capability, not by storage internals
- every canonical artifact returned to the frontend is normalized

## 3. Naming Conventions

### 3.1 Request Types

Request DTOs shall use:

```text
<Action><Subject>Request
```

Examples:

- `CreateArtifactRequest`
- `UpdateArtifactRequest`
- `CreateRelationshipRequest`
- `ImportSphinxProjectRequest`
- `ExportTraceDocumentRequest`

### 3.2 Response Types

Response DTOs shall use:

```text
<Subject>Result
<Subject>Response
<Subject>State
```

Examples:

- `ArtifactResult`
- `GraphQueryResponse`
- `ValidationReportState`
- `ImportProjectResult`

### 3.3 Shared Value Types

Shared nested models shall use:

```text
<Domain>Noun
```

Examples:

- `ArtifactDTO`
- `RelationshipDTO`
- `ValidationIssueDTO`
- `ImportDiagnosticDTO`

## 4. Transport Envelope Guidance

For new requirements-workbench APIs, use explicit result envelopes instead of returning loose objects where ambiguity may grow over time.

Recommended result envelope:

```ts
type CommandResult<T> = {
  ok: boolean;
  data?: T;
  error?: ErrorInfo;
  warnings?: WarningInfo[];
};
```

### 4.1 Error Shape

```ts
type ErrorInfo = {
  code: string;
  message: string;
  detail?: string;
  retriable?: boolean;
};
```

### 4.2 Warning Shape

```ts
type WarningInfo = {
  code: string;
  message: string;
  detail?: string;
};
```

## 5. Canonical Artifact DTO

This is the main artifact shape returned to frontend and plugins.

```ts
type ArtifactDTO = {
  nodeKey: string;
  publicId: string;
  aliases: string[];
  projectKey: string;
  artifactKind: string;
  typeCode: string;
  title: string;
  status?: string;
  body?: string;
  tags: string[];
  fields: Record<string, unknown>;
  linksSummary?: ArtifactLinksSummaryDTO;
  origin: ArtifactOriginDTO;
  sourceRef?: SourceBodyRefDTO;
  createdAt: string;
  updatedAt: string;
  createdBy?: string;
  updatedBy?: string;
};
```

### 5.1 Artifact DTO Rules

- `nodeKey` may be returned to the frontend for stable selection and graph navigation, but it remains platform-owned
- `publicId` is the user-facing canonical ID
- `fields` holds plugin-specific typed metadata
- `body` contains authored narrative content where relevant

## 6. Artifact Links Summary DTO

```ts
type ArtifactLinksSummaryDTO = {
  incoming: RelationshipSummaryDTO[];
  outgoing: RelationshipSummaryDTO[];
};
```

```ts
type RelationshipSummaryDTO = {
  relationshipKind: string;
  count: number;
  targetKinds?: string[];
};
```

Purpose:

- lightweight artifact detail views
- fast UI summaries without full graph expansion

## 7. Artifact Origin DTO

```ts
type ArtifactOriginDTO = {
  sourceKind: "nativeForm" | "nativeDocument" | "importSphinx" | "importOther";
  sourcePath?: string;
  sourceSection?: string;
  sourceExternalId?: string;
  sourcePlugin?: string;
};
```

## 8. Source Body Reference DTO

```ts
type SourceBodyRefDTO = {
  filePath: string;
  anchor?: string;
  blockId?: string;
  lineStart?: number;
  lineEnd?: number;
};
```

## 9. Relationship DTO

```ts
type RelationshipDTO = {
  edgeKey: string;
  relationshipKind: string;
  sourceNodeKey: string;
  targetNodeKey: string;
  sourcePublicId?: string;
  targetPublicId?: string;
  status?: string;
  rationale?: string;
  fields: Record<string, unknown>;
  origin?: RelationshipOriginDTO;
  createdAt: string;
  updatedAt: string;
};
```

```ts
type RelationshipOriginDTO = {
  sourceKind: "native" | "imported" | "derived";
  sourcePlugin?: string;
  sourcePath?: string;
};
```

## 10. Graph Query DTOs

### 10.1 Query Request

```ts
type GraphQueryRequest = {
  workspacePath: string;
  projectKey?: string;
  rootArtifactIds?: string[];
  artifactKinds?: string[];
  relationshipKinds?: string[];
  direction?: "upstream" | "downstream" | "both";
  depth?: number;
  includeAliases?: boolean;
  includeOrphans?: boolean;
  includeUnverified?: boolean;
};
```

### 10.2 Query Response

```ts
type GraphQueryResponse = {
  nodes: ArtifactDTO[];
  relationships: RelationshipDTO[];
  diagnostics?: ValidationIssueDTO[];
};
```

## 11. Create Artifact Contract

### 11.1 Create Request

```ts
type CreateArtifactRequest = {
  workspacePath: string;
  projectKey: string;
  artifactKind: string;
  title: string;
  body?: string;
  status?: string;
  tags?: string[];
  fields?: Record<string, unknown>;
  sourceRef?: SourceBodyRefDTO;
  requestedLinks?: RequestedRelationshipDTO[];
};
```

### 11.2 Create Result

```ts
type CreateArtifactResult = {
  artifact: ArtifactDTO;
  createdRelationships: RelationshipDTO[];
  validationIssues: ValidationIssueDTO[];
};
```

## 12. Update Artifact Contract

### 12.1 Update Request

```ts
type UpdateArtifactRequest = {
  workspacePath: string;
  nodeKey: string;
  title?: string;
  body?: string;
  status?: string;
  tags?: string[];
  fields?: Record<string, unknown>;
  sourceRef?: SourceBodyRefDTO;
};
```

### 12.2 Update Rules

- `publicId` is not part of the normal update request
- `nodeKey` identifies the canonical target
- identity changes require special migration commands, not normal update flows

## 13. Relationship Mutation Contract

### 13.1 Requested Relationship DTO

```ts
type RequestedRelationshipDTO = {
  relationshipKind: string;
  targetPublicId: string;
  rationale?: string;
  fields?: Record<string, unknown>;
};
```

### 13.2 Create Relationship Request

```ts
type CreateRelationshipRequest = {
  workspacePath: string;
  sourceNodeKey: string;
  relationshipKind: string;
  targetPublicId?: string;
  targetNodeKey?: string;
  rationale?: string;
  fields?: Record<string, unknown>;
};
```

### 13.3 Delete Relationship Request

```ts
type DeleteRelationshipRequest = {
  workspacePath: string;
  edgeKey: string;
};
```

## 14. Document Sync Contract

This command family keeps Markdown blocks and canonical graph records aligned.

### 14.1 Parse Document Request

```ts
type ParseStructuredDocumentRequest = {
  workspacePath: string;
  relativePath: string;
  content: string;
};
```

### 14.2 Parse Document Result

```ts
type ParseStructuredDocumentResult = {
  discoveredArtifacts: ParsedArtifactBlockDTO[];
  discoveredReferences: ParsedReferenceDTO[];
  issues: ValidationIssueDTO[];
};
```

```ts
type ParsedArtifactBlockDTO = {
  blockId: string;
  artifactKind: string;
  publicId?: string;
  title?: string;
  metadata: Record<string, unknown>;
  body: string;
  lineStart: number;
  lineEnd: number;
};
```

```ts
type ParsedReferenceDTO = {
  referenceKind: string;
  rawTarget: string;
  resolvedPublicId?: string;
  line: number;
};
```

### 14.3 Reconcile Document Request

```ts
type ReconcileStructuredDocumentRequest = {
  workspacePath: string;
  relativePath: string;
  content: string;
  mode: "validateOnly" | "reconcile";
};
```

### 14.4 Reconcile Document Result

```ts
type ReconcileStructuredDocumentResult = {
  artifacts: ArtifactDTO[];
  relationships: RelationshipDTO[];
  issues: ValidationIssueDTO[];
  normalizedContent?: string;
};
```

## 15. Validation DTOs

### 15.1 Validation Issue DTO

```ts
type ValidationIssueDTO = {
  issueId: string;
  severity: "info" | "warning" | "error";
  code: string;
  message: string;
  detail?: string;
  artifactNodeKey?: string;
  artifactPublicId?: string;
  sourcePath?: string;
  lineStart?: number;
  lineEnd?: number;
  suggestedActions?: SuggestedActionDTO[];
};
```

### 15.2 Suggested Action DTO

```ts
type SuggestedActionDTO = {
  actionId: string;
  label: string;
  actionKind:
    | "createRelationship"
    | "changeField"
    | "openArtifact"
    | "openSource"
    | "runImportRepair"
    | "ignoreByPolicy";
  payload?: Record<string, unknown>;
};
```

### 15.3 Validation Report Request

```ts
type ValidationReportRequest = {
  workspacePath: string;
  projectKey?: string;
  artifactKinds?: string[];
  scope?: "workspace" | "project" | "document" | "selection";
  relativePath?: string;
};
```

### 15.4 Validation Report State

```ts
type ValidationReportState = {
  issues: ValidationIssueDTO[];
  summary: ValidationSummaryDTO;
};
```

```ts
type ValidationSummaryDTO = {
  total: number;
  infos: number;
  warnings: number;
  errors: number;
  orphanCount?: number;
  unverifiedCount?: number;
};
```

## 16. Search DTOs

### 16.1 Search Request

```ts
type SearchArtifactsRequest = {
  workspacePath: string;
  projectKey?: string;
  query: string;
  artifactKinds?: string[];
  includeAliases?: boolean;
  limit?: number;
};
```

### 16.2 Search Hit DTO

```ts
type ArtifactSearchHitDTO = {
  kind: "artifact" | "relationship" | "document" | "issue";
  nodeKey?: string;
  publicId?: string;
  artifactKind?: string;
  title: string;
  snippet?: string;
  sourcePath?: string;
  line?: number;
  matchedAlias?: string;
};
```

## 17. Import DTOs

### 17.1 Probe Request

```ts
type ProbeSphinxProjectRequest = {
  sourcePath: string;
};
```

### 17.2 Probe Result

```ts
type ProbeSphinxProjectResult = {
  detected: boolean;
  sourceRoot?: string;
  hasConfPy: boolean;
  hasNeedsConfig: boolean;
  hasNeedsJson: boolean;
  warnings: WarningInfo[];
};
```

### 17.3 Import Request

```ts
type ImportSphinxProjectRequest = {
  workspacePath: string;
  projectKey: string;
  sourcePath: string;
  identityPolicy: "preserveLegacyPrimary" | "safeCorePrimaryWithAliases";
  dryRun?: boolean;
};
```

### 17.4 Import Result

```ts
type ImportProjectResult = {
  createdArtifacts: ArtifactDTO[];
  updatedArtifacts: ArtifactDTO[];
  createdRelationships: RelationshipDTO[];
  diagnostics: ImportDiagnosticDTO[];
  identityMappings: IdentityMappingDTO[];
};
```

### 17.5 Import Diagnostic DTO

```ts
type ImportDiagnosticDTO = {
  severity: "info" | "warning" | "error";
  code: string;
  message: string;
  sourcePath?: string;
  sourceExternalId?: string;
  targetNodeKey?: string;
  detail?: string;
};
```

### 17.6 Identity Mapping DTO

```ts
type IdentityMappingDTO = {
  nodeKey: string;
  publicId: string;
  legacyId?: string;
  mappedAs: "primary" | "alias";
};
```

## 18. Export DTOs

### 18.1 Export Request

```ts
type ExportTraceDocumentRequest = {
  workspacePath: string;
  projectKey: string;
  format: "html" | "pdf";
  rootPublicIds?: string[];
  includeLinkedAssets?: boolean;
  includeTraceSummary?: boolean;
  includeAliasAppendix?: boolean;
  templateId?: string;
  outputPath?: string;
};
```

### 18.2 Export Result

```ts
type ExportTraceDocumentResult = {
  outputPath: string;
  format: "html" | "pdf";
  exportedArtifactCount: number;
  exportedRelationshipCount: number;
  warnings: WarningInfo[];
};
```

## 19. ID and Governance DTOs

### 19.1 Resolve ID Request

```ts
type ResolveArtifactIdRequest = {
  workspacePath: string;
  projectKey?: string;
  publicIdOrAlias: string;
};
```

### 19.2 Resolve ID Result

```ts
type ResolveArtifactIdResult = {
  artifact?: ArtifactDTO;
  resolvedFromAlias?: boolean;
  matchedAlias?: string;
};
```

### 19.3 Identity Migration Request

```ts
type MigrateArtifactIdentityRequest = {
  workspacePath: string;
  nodeKey: string;
  newTypeCode?: string;
  preserveCurrentAsAlias: boolean;
  reason: string;
};
```

### 19.4 Identity Migration Result

```ts
type MigrateArtifactIdentityResult = {
  artifact: ArtifactDTO;
  previousPublicId: string;
  newPublicId: string;
  aliases: string[];
};
```

## 20. Workspace Graph State DTO

Useful for bootstrapping plugin views.

```ts
type GraphWorkspaceState = {
  workspacePath: string;
  projectKeys: string[];
  artifactCountsByKind: Record<string, number>;
  validationSummary: ValidationSummaryDTO;
  recentlyTouchedArtifacts: ArtifactDTO[];
};
```

## 21. Command Group Recommendation

Recommended backend command grouping:

- `GetGraphWorkspaceState`
- `CreateArtifact`
- `UpdateArtifact`
- `DeleteArtifact`
- `CreateRelationship`
- `DeleteRelationship`
- `SearchArtifacts`
- `QueryGraph`
- `ValidateGraph`
- `ParseStructuredDocument`
- `ReconcileStructuredDocument`
- `ProbeSphinxProject`
- `ImportSphinxProject`
- `ResolveArtifactId`
- `ExportTraceDocument`
- `MigrateArtifactIdentity`

## 22. Frontend Contract Rules

- frontend creates artifacts through request DTOs, never by fabricating canonical IDs
- frontend may cache DTOs locally for UI state, but backend remains source of truth
- DTO field names should stay camelCase in TypeScript-facing contracts
- if Go models use PascalCase internally, the bridge should still present a stable TypeScript-friendly contract

## 23. Compatibility With Current App Pattern

The current frontend already uses request and result types such as:

- `CreateWorkspaceRequest`
- `SaveDocumentRequest`
- `ExportPDFRequest`
- `ExportPDFResult`

The new workbench DTOs should follow the same readability pattern while adopting richer envelope and graph-aware payloads.

## 24. Final Rule Summary

- DTOs are explicit business contracts
- artifacts, relationships, validation, import, export, and identity flows each have dedicated request/result models
- canonical graph ownership stays in backend services
- frontend interacts through stable typed DTOs, not ad hoc plugin payloads

