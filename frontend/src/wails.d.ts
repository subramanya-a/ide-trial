import type {
  BootstrapStatus,
  CommitWorkspaceRequest,
  CreateArtifactRequest,
  CreateArtifactResult,
  CreatePathRequest,
  CreateRelationshipRequest,
  CreateRelationshipResult,
  CreateWorkspaceRequest,
  DeletePathRequest,
  DocumentState,
  ExportPDFRequest,
  ExportPDFResult,
  GraphWorkspaceState,
  GraphWorkspaceStateRequest,
  IndexedDocument,
  MovePathRequest,
  ReferenceOccurrence,
  RequirementsQueryRequest,
  RequirementsQueryResult,
  RequirementsTraceMatrixRequest,
  RequirementsTraceMatrixResult,
  RequirementsQueryRequest,
  ResolveArtifactIdRequest,
  ResolveArtifactIdResult,
  RestorePathRequest,
  RenamePathRequest,
  SaveDocumentRequest,
  SearchHit,
  SourceControlDiff,
  SourceControlState,
  StartupState,
  WorkbenchState,
  WorkspaceIndexState,
  WorkspaceIssue,
  WorkspaceActionResult,
} from "./types/backend";

declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          BootstrapStatus: () => Promise<BootstrapStatus>;
          CreateArtifact: (req: CreateArtifactRequest) => Promise<CreateArtifactResult>;
          GetStartupState: () => Promise<StartupState>;
          PickWorkspaceRoot: () => Promise<WorkspaceActionResult>;
          CreateWorkspaceRoot: (req: CreateWorkspaceRequest) => Promise<WorkspaceActionResult>;
          OpenRecentWorkspace: (path: string) => Promise<WorkspaceActionResult>;
          GetWorkbenchState: (workspacePath: string) => Promise<WorkbenchState>;
          CreateRelationship: (req: CreateRelationshipRequest) => Promise<CreateRelationshipResult>;
          CreatePath: (req: CreatePathRequest) => Promise<WorkbenchState>;
          RenamePath: (req: RenamePathRequest) => Promise<WorkbenchState>;
          MovePath: (req: MovePathRequest) => Promise<WorkbenchState>;
          DeletePath: (req: DeletePathRequest) => Promise<WorkbenchState>;
          ReadDocument: (workspacePath: string, relativePath: string) => Promise<DocumentState>;
          SaveDocument: (req: SaveDocumentRequest) => Promise<DocumentState>;
          GetGraphWorkspaceState: (req: GraphWorkspaceStateRequest) => Promise<GraphWorkspaceState>;
          GetWorkspaceIndex: (workspacePath: string) => Promise<WorkspaceIndexState>;
          GetRequirementsTraceMatrix: (req: RequirementsTraceMatrixRequest) => Promise<RequirementsTraceMatrixResult>;
          QueryRequirements: (req: RequirementsQueryRequest) => Promise<RequirementsQueryResult>;
          ResolveArtifactId: (req: ResolveArtifactIdRequest) => Promise<ResolveArtifactIdResult>;
          SearchWorkspace: (workspacePath: string, query: string) => Promise<SearchHit[]>;
          GetSourceControlState: (workspacePath: string) => Promise<SourceControlState>;
          GetSourceControlDiff: (workspacePath: string, relativePath: string) => Promise<SourceControlDiff>;
          CommitWorkspace: (req: CommitWorkspaceRequest) => Promise<SourceControlState>;
          RestorePath: (req: RestorePathRequest) => Promise<SourceControlState>;
          StartWorkspaceWatch: (workspacePath: string) => Promise<void>;
          StopWorkspaceWatch: () => Promise<void>;
          ExportPDF: (req: ExportPDFRequest) => Promise<ExportPDFResult>;
        };
      };
    };
  }
}

export {};
