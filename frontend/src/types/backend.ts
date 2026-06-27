export interface BootstrapStatus {
  appName: string;
  desktopShell: string;
  frontend: string;
  backend: string;
  phase: string;
  phaseGoals: string[];
  bridgeAvailable: boolean;
}

export interface ThemeOption {
  key: string;
  label: string;
  description: string;
}

export interface WorkspaceSummary {
  name: string;
  path: string;
  hasConfig: boolean;
  orgCount: number;
  lastOpened?: string;
}

export interface StartupState {
  status: BootstrapStatus;
  recentWorkspaces: WorkspaceSummary[];
  themeOptions: ThemeOption[];
  firstLaunch: boolean;
}

export interface CreateWorkspaceRequest {
  name: string;
  path: string;
}

export interface WorkspaceActionResult {
  cancelled: boolean;
  created: boolean;
  workspace: WorkspaceSummary;
}

export interface WorkbenchView {
  key: string;
  label: string;
}

export interface WorkspaceTreeNode {
  name: string;
  relativePath: string;
  nodeType: string;
  children?: WorkspaceTreeNode[];
}

export interface WorkbenchState {
  workspace: WorkspaceSummary;
  tree: WorkspaceTreeNode | null;
  modelTree?: WorkspaceTreeNode | null;
  views: WorkbenchView[];
}

export interface CreatePathRequest {
  workspacePath: string;
  parentPath: string;
  name: string;
  nodeType: string;
}

export interface RenamePathRequest {
  workspacePath: string;
  relativePath: string;
  newName: string;
}

export interface MovePathRequest {
  workspacePath: string;
  sourceRelative: string;
  targetParentPath: string;
}

export interface DeletePathRequest {
  workspacePath: string;
  relativePath: string;
}

export interface DocumentState {
  workspacePath: string;
  relativePath: string;
  name: string;
  content: string;
}

export interface SaveDocumentRequest {
  workspacePath: string;
  relativePath: string;
  content: string;
}

export interface IndexedDocument {
  relativePath: string;
  title: string;
  requirementIds: string[];
}

export interface RequirementOccurrence {
  id: string;
  title: string;
  relativePath: string;
  line: number;
}

export interface ReferenceOccurrence {
  kind: string;
  sourcePath: string;
  target: string;
  label: string;
  valid: boolean;
  line: number;
}

export interface WorkspaceIssue {
  level: string;
  message: string;
  relativePath: string;
  line: number;
}

export interface WorkspaceIndexState {
  workspacePath: string;
  documents: IndexedDocument[];
  requirements: RequirementOccurrence[];
  references: ReferenceOccurrence[];
  issues: WorkspaceIssue[];
}

export interface SearchHit {
  kind: string;
  relativePath: string;
  title: string;
  snippet: string;
  line: number;
}

export interface SourceControlState {
  workspacePath: string;
  repositoryReady: boolean;
  branch: string;
  hasChanges: boolean;
  changedFiles: SourceControlFile[];
  history: SourceControlCommit[];
}

export interface SourceControlFile {
  relativePath: string;
  stagedStatus: string;
  worktreeStatus: string;
  statusLabel: string;
}

export interface SourceControlCommit {
  hash: string;
  shortHash: string;
  author: string;
  date: string;
  summary: string;
}

export interface SourceControlDiff {
  relativePath: string;
  content: string;
}

export interface CommitWorkspaceRequest {
  workspacePath: string;
  message: string;
}

export interface RestorePathRequest {
  workspacePath: string;
  relativePath: string;
}

export interface WorkspaceFileChange {
  workspacePath: string;
  relativePath: string;
  kind: string;
  isDirectory: boolean;
  exists: boolean;
}

export interface ExportDocumentOverride {
  relativePath: string;
  content: string;
}

export interface ExportPDFRequest {
  workspacePath: string;
  relativePath: string;
  includeChildPages: boolean;
  documentOverrides?: ExportDocumentOverride[];
}

export interface ExportPDFResult {
  outputPath: string;
  documentCount: number;
}

export interface SuggestedAction {
  actionId: string;
  label: string;
  actionKind: string;
  payload?: Record<string, unknown>;
}

export interface ValidationIssue {
  issueId: string;
  severity: string;
  code: string;
  message: string;
  artifactNodeKey?: string;
  artifactPublicId?: string;
  sourcePath?: string;
  lineStart?: number;
  lineEnd?: number;
  suggestedActions?: SuggestedAction[];
}

export interface ValidationSummary {
  total: number;
  infos: number;
  warnings: number;
  errors: number;
  orphanCount?: number;
  unsatisfiedCount?: number;
  unverifiedCount?: number;
}

export interface Artifact {
  nodeKey: string;
  publicId: string;
  aliases: string[];
  workspacePath: string;
  projectKey: string;
  artifactKind: string;
  typeCode: string;
  title: string;
  status?: string;
  tags: string[];
  fields: Record<string, unknown>;
  createdAt: string;
  updatedAt: string;
}

export interface Relationship {
  edgeKey: string;
  relationshipKind: string;
  sourceNodeKey: string;
  targetNodeKey: string;
  sourcePublicId?: string;
  targetPublicId?: string;
  fields: Record<string, unknown>;
  createdAt: string;
  updatedAt: string;
}

export interface GraphWorkspaceStateRequest {
  workspacePath: string;
}

export interface GraphWorkspaceState {
  workspacePath: string;
  projectKeys: string[];
  artifactCountsByKind: Record<string, number>;
  validationSummary: ValidationSummary;
  recentlyTouchedArtifacts?: Artifact[];
  relationships?: Relationship[];
}

export interface CreateArtifactRequest {
  workspacePath: string;
  projectKey: string;
  artifactKind: string;
  title: string;
  status?: string;
  tags?: string[];
  fields?: Record<string, unknown>;
}

export interface CreateArtifactResult {
  artifact: Artifact;
  createdRelationships: Relationship[];
  validationIssues: ValidationIssue[];
  document?: DocumentState;
}

export interface CreateRelationshipRequest {
  workspacePath: string;
  relationshipKind: string;
  sourcePublicId: string;
  targetPublicId: string;
  fields?: Record<string, unknown>;
}

export interface CreateRelationshipResult {
  relationship?: Relationship;
  validationIssues: ValidationIssue[];
}

export interface ResolveArtifactIdRequest {
  workspacePath: string;
  projectKey?: string;
  publicIdOrAlias: string;
}

export interface ResolveArtifactIdResult {
  found: boolean;
  artifact?: Artifact;
  resolvedFromAlias?: boolean;
  matchedAlias?: string;
}

export interface RequirementsQueryRequest {
  workspacePath: string;
  projectKey?: string;
  preset: string;
  savedFilterKey?: string;
  userScope?: string;
  ownerScopes?: string[];
  artifactKinds?: string[];
  statuses?: string[];
  tags?: string[];
  variants?: string[];
  targetedFors?: string[];
  maxResults?: number;
}

export interface RequirementsFilterPreset {
  key: string;
  label: string;
  description?: string;
  defaultPreset?: string;
  userScope?: string;
  artifactKinds?: string[];
  statuses?: string[];
  tags?: string[];
  variants?: string[];
  targetedFors?: string[];
}

export interface RequirementsGapRow {
  gapKey: string;
  gapKind: string;
  severity: string;
  summary: string;
  details?: string;
  validationCode?: string;
  artifact: Artifact;
  sourcePath?: string;
  incomingCount?: number;
  outgoingCount?: number;
}

export interface RequirementsQueryResult {
  preset: string;
  availablePresets?: string[];
  appliedSavedFilterKey?: string;
  appliedUserScope?: string;
  filterPresets?: RequirementsFilterPreset[];
  total: number;
  countsByGapKind: Record<string, number>;
  rows: RequirementsGapRow[];
  validationSummary: ValidationSummary;
}

export interface RequirementsTraceMatrixRequest {
  workspacePath: string;
  projectKey?: string;
  savedFilterKey?: string;
  userScope?: string;
  ownerScopes?: string[];
  artifactKinds?: string[];
  statuses?: string[];
  tags?: string[];
  variants?: string[];
  targetedFors?: string[];
}

export interface RequirementsTraceMatrixRow {
  key: string;
  label: string;
  relationshipKinds?: string[];
  sourceKinds?: string[];
  targetKinds?: string[];
  sourceArtifactCount: number;
  targetArtifactCount: number;
  linkedRelationshipCount: number;
  coveredSourceCount: number;
  uncoveredSourceCount: number;
}

export interface RequirementsTraceMatrixResult {
  appliedSavedFilterKey?: string;
  appliedUserScope?: string;
  filterPresets?: RequirementsFilterPreset[];
  rows: RequirementsTraceMatrixRow[];
}
