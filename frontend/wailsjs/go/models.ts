export namespace api {
	
	export class ArtifactDTO {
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
	    fields: Record<string, any>;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ArtifactDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.nodeKey = source["nodeKey"];
	        this.publicId = source["publicId"];
	        this.aliases = source["aliases"];
	        this.workspacePath = source["workspacePath"];
	        this.projectKey = source["projectKey"];
	        this.artifactKind = source["artifactKind"];
	        this.typeCode = source["typeCode"];
	        this.title = source["title"];
	        this.status = source["status"];
	        this.tags = source["tags"];
	        this.fields = source["fields"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class BootstrapStatus {
	    appName: string;
	    desktopShell: string;
	    frontend: string;
	    backend: string;
	    phase: string;
	    phaseGoals: string[];
	    bridgeAvailable: boolean;
	
	    static createFrom(source: any = {}) {
	        return new BootstrapStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appName = source["appName"];
	        this.desktopShell = source["desktopShell"];
	        this.frontend = source["frontend"];
	        this.backend = source["backend"];
	        this.phase = source["phase"];
	        this.phaseGoals = source["phaseGoals"];
	        this.bridgeAvailable = source["bridgeAvailable"];
	    }
	}
	export class CommitWorkspaceRequest {
	    workspacePath: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new CommitWorkspaceRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.message = source["message"];
	    }
	}
	export class CreateArtifactRequest {
	    workspacePath: string;
	    projectKey: string;
	    artifactKind: string;
	    title: string;
	    status?: string;
	    tags?: string[];
	    fields?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new CreateArtifactRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.projectKey = source["projectKey"];
	        this.artifactKind = source["artifactKind"];
	        this.title = source["title"];
	        this.status = source["status"];
	        this.tags = source["tags"];
	        this.fields = source["fields"];
	    }
	}
	export class DocumentState {
	    workspacePath: string;
	    relativePath: string;
	    name: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new DocumentState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.relativePath = source["relativePath"];
	        this.name = source["name"];
	        this.content = source["content"];
	    }
	}
	export class SuggestedActionDTO {
	    actionId: string;
	    label: string;
	    actionKind: string;
	    payload?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new SuggestedActionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actionId = source["actionId"];
	        this.label = source["label"];
	        this.actionKind = source["actionKind"];
	        this.payload = source["payload"];
	    }
	}
	export class ValidationIssueDTO {
	    issueId: string;
	    severity: string;
	    code: string;
	    message: string;
	    artifactNodeKey?: string;
	    artifactPublicId?: string;
	    sourcePath?: string;
	    lineStart?: number;
	    lineEnd?: number;
	    suggestedActions?: SuggestedActionDTO[];
	
	    static createFrom(source: any = {}) {
	        return new ValidationIssueDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.issueId = source["issueId"];
	        this.severity = source["severity"];
	        this.code = source["code"];
	        this.message = source["message"];
	        this.artifactNodeKey = source["artifactNodeKey"];
	        this.artifactPublicId = source["artifactPublicId"];
	        this.sourcePath = source["sourcePath"];
	        this.lineStart = source["lineStart"];
	        this.lineEnd = source["lineEnd"];
	        this.suggestedActions = this.convertValues(source["suggestedActions"], SuggestedActionDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RelationshipDTO {
	    edgeKey: string;
	    relationshipKind: string;
	    sourceNodeKey: string;
	    targetNodeKey: string;
	    sourcePublicId?: string;
	    targetPublicId?: string;
	    fields: Record<string, any>;
	    createdAt: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RelationshipDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.edgeKey = source["edgeKey"];
	        this.relationshipKind = source["relationshipKind"];
	        this.sourceNodeKey = source["sourceNodeKey"];
	        this.targetNodeKey = source["targetNodeKey"];
	        this.sourcePublicId = source["sourcePublicId"];
	        this.targetPublicId = source["targetPublicId"];
	        this.fields = source["fields"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class CreateArtifactResult {
	    artifact: ArtifactDTO;
	    createdRelationships: RelationshipDTO[];
	    validationIssues: ValidationIssueDTO[];
	    document?: DocumentState;
	
	    static createFrom(source: any = {}) {
	        return new CreateArtifactResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.artifact = this.convertValues(source["artifact"], ArtifactDTO);
	        this.createdRelationships = this.convertValues(source["createdRelationships"], RelationshipDTO);
	        this.validationIssues = this.convertValues(source["validationIssues"], ValidationIssueDTO);
	        this.document = this.convertValues(source["document"], DocumentState);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CreatePathRequest {
	    workspacePath: string;
	    parentPath: string;
	    name: string;
	    nodeType: string;
	
	    static createFrom(source: any = {}) {
	        return new CreatePathRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.parentPath = source["parentPath"];
	        this.name = source["name"];
	        this.nodeType = source["nodeType"];
	    }
	}
	export class CreateRelationshipRequest {
	    workspacePath: string;
	    relationshipKind: string;
	    sourcePublicId: string;
	    targetPublicId: string;
	    fields?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new CreateRelationshipRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.relationshipKind = source["relationshipKind"];
	        this.sourcePublicId = source["sourcePublicId"];
	        this.targetPublicId = source["targetPublicId"];
	        this.fields = source["fields"];
	    }
	}
	export class CreateRelationshipResult {
	    relationship: RelationshipDTO;
	    validationIssues: ValidationIssueDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CreateRelationshipResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relationship = this.convertValues(source["relationship"], RelationshipDTO);
	        this.validationIssues = this.convertValues(source["validationIssues"], ValidationIssueDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CreateWorkspaceRequest {
	    name: string;
	    path: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateWorkspaceRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	    }
	}
	export class DeletePathRequest {
	    workspacePath: string;
	    relativePath: string;
	
	    static createFrom(source: any = {}) {
	        return new DeletePathRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.relativePath = source["relativePath"];
	    }
	}
	
	export class ExportDocumentOverride {
	    relativePath: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new ExportDocumentOverride(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relativePath = source["relativePath"];
	        this.content = source["content"];
	    }
	}
	export class ExportPDFRequest {
	    workspacePath: string;
	    relativePath: string;
	    includeChildPages: boolean;
	    documentOverrides?: ExportDocumentOverride[];
	
	    static createFrom(source: any = {}) {
	        return new ExportPDFRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.relativePath = source["relativePath"];
	        this.includeChildPages = source["includeChildPages"];
	        this.documentOverrides = this.convertValues(source["documentOverrides"], ExportDocumentOverride);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ExportPDFResult {
	    outputPath: string;
	    documentCount: number;
	
	    static createFrom(source: any = {}) {
	        return new ExportPDFResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.outputPath = source["outputPath"];
	        this.documentCount = source["documentCount"];
	    }
	}
	export class ValidationSummaryDTO {
	    total: number;
	    infos: number;
	    warnings: number;
	    errors: number;
	    orphanCount?: number;
	    unsatisfiedCount?: number;
	    unverifiedCount?: number;
	
	    static createFrom(source: any = {}) {
	        return new ValidationSummaryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.infos = source["infos"];
	        this.warnings = source["warnings"];
	        this.errors = source["errors"];
	        this.orphanCount = source["orphanCount"];
	        this.unsatisfiedCount = source["unsatisfiedCount"];
	        this.unverifiedCount = source["unverifiedCount"];
	    }
	}
	export class GraphWorkspaceState {
	    workspacePath: string;
	    projectKeys: string[];
	    artifactCountsByKind: Record<string, number>;
	    validationSummary: ValidationSummaryDTO;
	    recentlyTouchedArtifacts?: ArtifactDTO[];
	    relationships?: RelationshipDTO[];
	
	    static createFrom(source: any = {}) {
	        return new GraphWorkspaceState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.projectKeys = source["projectKeys"];
	        this.artifactCountsByKind = source["artifactCountsByKind"];
	        this.validationSummary = this.convertValues(source["validationSummary"], ValidationSummaryDTO);
	        this.recentlyTouchedArtifacts = this.convertValues(source["recentlyTouchedArtifacts"], ArtifactDTO);
	        this.relationships = this.convertValues(source["relationships"], RelationshipDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GraphWorkspaceStateRequest {
	    workspacePath: string;
	
	    static createFrom(source: any = {}) {
	        return new GraphWorkspaceStateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	    }
	}
	export class IndexedDocument {
	    relativePath: string;
	    title: string;
	    requirementIds: string[];
	
	    static createFrom(source: any = {}) {
	        return new IndexedDocument(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relativePath = source["relativePath"];
	        this.title = source["title"];
	        this.requirementIds = source["requirementIds"];
	    }
	}
	export class MovePathRequest {
	    workspacePath: string;
	    sourceRelative: string;
	    targetParentPath: string;
	
	    static createFrom(source: any = {}) {
	        return new MovePathRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.sourceRelative = source["sourceRelative"];
	        this.targetParentPath = source["targetParentPath"];
	    }
	}
	export class ReferenceOccurrence {
	    kind: string;
	    sourcePath: string;
	    target: string;
	    label: string;
	    valid: boolean;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new ReferenceOccurrence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.sourcePath = source["sourcePath"];
	        this.target = source["target"];
	        this.label = source["label"];
	        this.valid = source["valid"];
	        this.line = source["line"];
	    }
	}
	
	export class RenamePathRequest {
	    workspacePath: string;
	    relativePath: string;
	    newName: string;
	
	    static createFrom(source: any = {}) {
	        return new RenamePathRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.relativePath = source["relativePath"];
	        this.newName = source["newName"];
	    }
	}
	export class RequirementOccurrence {
	    id: string;
	    title: string;
	    relativePath: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new RequirementOccurrence(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.relativePath = source["relativePath"];
	        this.line = source["line"];
	    }
	}
	export class RequirementsFilterPreset {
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
	
	    static createFrom(source: any = {}) {
	        return new RequirementsFilterPreset(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.description = source["description"];
	        this.defaultPreset = source["defaultPreset"];
	        this.userScope = source["userScope"];
	        this.artifactKinds = source["artifactKinds"];
	        this.statuses = source["statuses"];
	        this.tags = source["tags"];
	        this.variants = source["variants"];
	        this.targetedFors = source["targetedFors"];
	    }
	}
	export class RequirementsGapRow {
	    gapKey: string;
	    gapKind: string;
	    severity: string;
	    summary: string;
	    details?: string;
	    validationCode?: string;
	    artifact: ArtifactDTO;
	    sourcePath?: string;
	    incomingCount?: number;
	    outgoingCount?: number;
	
	    static createFrom(source: any = {}) {
	        return new RequirementsGapRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gapKey = source["gapKey"];
	        this.gapKind = source["gapKind"];
	        this.severity = source["severity"];
	        this.summary = source["summary"];
	        this.details = source["details"];
	        this.validationCode = source["validationCode"];
	        this.artifact = this.convertValues(source["artifact"], ArtifactDTO);
	        this.sourcePath = source["sourcePath"];
	        this.incomingCount = source["incomingCount"];
	        this.outgoingCount = source["outgoingCount"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RequirementsQueryRequest {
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
	
	    static createFrom(source: any = {}) {
	        return new RequirementsQueryRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.projectKey = source["projectKey"];
	        this.preset = source["preset"];
	        this.savedFilterKey = source["savedFilterKey"];
	        this.userScope = source["userScope"];
	        this.ownerScopes = source["ownerScopes"];
	        this.artifactKinds = source["artifactKinds"];
	        this.statuses = source["statuses"];
	        this.tags = source["tags"];
	        this.variants = source["variants"];
	        this.targetedFors = source["targetedFors"];
	        this.maxResults = source["maxResults"];
	    }
	}
	export class RequirementsQueryResult {
	    preset: string;
	    availablePresets?: string[];
	    appliedSavedFilterKey?: string;
	    appliedUserScope?: string;
	    filterPresets?: RequirementsFilterPreset[];
	    total: number;
	    countsByGapKind: Record<string, number>;
	    rows: RequirementsGapRow[];
	    validationSummary: ValidationSummaryDTO;
	
	    static createFrom(source: any = {}) {
	        return new RequirementsQueryResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.preset = source["preset"];
	        this.availablePresets = source["availablePresets"];
	        this.appliedSavedFilterKey = source["appliedSavedFilterKey"];
	        this.appliedUserScope = source["appliedUserScope"];
	        this.filterPresets = this.convertValues(source["filterPresets"], RequirementsFilterPreset);
	        this.total = source["total"];
	        this.countsByGapKind = source["countsByGapKind"];
	        this.rows = this.convertValues(source["rows"], RequirementsGapRow);
	        this.validationSummary = this.convertValues(source["validationSummary"], ValidationSummaryDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RequirementsTraceMatrixRequest {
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
	
	    static createFrom(source: any = {}) {
	        return new RequirementsTraceMatrixRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.projectKey = source["projectKey"];
	        this.savedFilterKey = source["savedFilterKey"];
	        this.userScope = source["userScope"];
	        this.ownerScopes = source["ownerScopes"];
	        this.artifactKinds = source["artifactKinds"];
	        this.statuses = source["statuses"];
	        this.tags = source["tags"];
	        this.variants = source["variants"];
	        this.targetedFors = source["targetedFors"];
	    }
	}
	export class RequirementsTraceMatrixRow {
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
	
	    static createFrom(source: any = {}) {
	        return new RequirementsTraceMatrixRow(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.relationshipKinds = source["relationshipKinds"];
	        this.sourceKinds = source["sourceKinds"];
	        this.targetKinds = source["targetKinds"];
	        this.sourceArtifactCount = source["sourceArtifactCount"];
	        this.targetArtifactCount = source["targetArtifactCount"];
	        this.linkedRelationshipCount = source["linkedRelationshipCount"];
	        this.coveredSourceCount = source["coveredSourceCount"];
	        this.uncoveredSourceCount = source["uncoveredSourceCount"];
	    }
	}
	export class RequirementsTraceMatrixResult {
	    appliedSavedFilterKey?: string;
	    appliedUserScope?: string;
	    filterPresets?: RequirementsFilterPreset[];
	    rows: RequirementsTraceMatrixRow[];
	
	    static createFrom(source: any = {}) {
	        return new RequirementsTraceMatrixResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appliedSavedFilterKey = source["appliedSavedFilterKey"];
	        this.appliedUserScope = source["appliedUserScope"];
	        this.filterPresets = this.convertValues(source["filterPresets"], RequirementsFilterPreset);
	        this.rows = this.convertValues(source["rows"], RequirementsTraceMatrixRow);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ResolveArtifactIdRequest {
	    workspacePath: string;
	    projectKey?: string;
	    publicIdOrAlias: string;
	
	    static createFrom(source: any = {}) {
	        return new ResolveArtifactIdRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.projectKey = source["projectKey"];
	        this.publicIdOrAlias = source["publicIdOrAlias"];
	    }
	}
	export class ResolveArtifactIdResult {
	    found: boolean;
	    artifact?: ArtifactDTO;
	    resolvedFromAlias?: boolean;
	    matchedAlias?: string;
	
	    static createFrom(source: any = {}) {
	        return new ResolveArtifactIdResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.found = source["found"];
	        this.artifact = this.convertValues(source["artifact"], ArtifactDTO);
	        this.resolvedFromAlias = source["resolvedFromAlias"];
	        this.matchedAlias = source["matchedAlias"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RestorePathRequest {
	    workspacePath: string;
	    relativePath: string;
	
	    static createFrom(source: any = {}) {
	        return new RestorePathRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.relativePath = source["relativePath"];
	    }
	}
	export class SaveDocumentRequest {
	    workspacePath: string;
	    relativePath: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new SaveDocumentRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.relativePath = source["relativePath"];
	        this.content = source["content"];
	    }
	}
	export class SearchHit {
	    kind: string;
	    relativePath: string;
	    title: string;
	    snippet: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new SearchHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.relativePath = source["relativePath"];
	        this.title = source["title"];
	        this.snippet = source["snippet"];
	        this.line = source["line"];
	    }
	}
	export class SourceControlCommit {
	    hash: string;
	    shortHash: string;
	    author: string;
	    date: string;
	    summary: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceControlCommit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hash = source["hash"];
	        this.shortHash = source["shortHash"];
	        this.author = source["author"];
	        this.date = source["date"];
	        this.summary = source["summary"];
	    }
	}
	export class SourceControlDiff {
	    relativePath: string;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceControlDiff(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relativePath = source["relativePath"];
	        this.content = source["content"];
	    }
	}
	export class SourceControlFile {
	    relativePath: string;
	    stagedStatus: string;
	    worktreeStatus: string;
	    statusLabel: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceControlFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.relativePath = source["relativePath"];
	        this.stagedStatus = source["stagedStatus"];
	        this.worktreeStatus = source["worktreeStatus"];
	        this.statusLabel = source["statusLabel"];
	    }
	}
	export class SourceControlState {
	    workspacePath: string;
	    repositoryReady: boolean;
	    branch: string;
	    hasChanges: boolean;
	    changedFiles: SourceControlFile[];
	    history: SourceControlCommit[];
	
	    static createFrom(source: any = {}) {
	        return new SourceControlState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.repositoryReady = source["repositoryReady"];
	        this.branch = source["branch"];
	        this.hasChanges = source["hasChanges"];
	        this.changedFiles = this.convertValues(source["changedFiles"], SourceControlFile);
	        this.history = this.convertValues(source["history"], SourceControlCommit);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ThemeOption {
	    key: string;
	    label: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new ThemeOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	        this.description = source["description"];
	    }
	}
	export class WorkspaceSummary {
	    name: string;
	    path: string;
	    hasConfig: boolean;
	    orgCount: number;
	    lastOpened?: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.hasConfig = source["hasConfig"];
	        this.orgCount = source["orgCount"];
	        this.lastOpened = source["lastOpened"];
	    }
	}
	export class StartupState {
	    status: BootstrapStatus;
	    recentWorkspaces: WorkspaceSummary[];
	    themeOptions: ThemeOption[];
	    firstLaunch: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StartupState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = this.convertValues(source["status"], BootstrapStatus);
	        this.recentWorkspaces = this.convertValues(source["recentWorkspaces"], WorkspaceSummary);
	        this.themeOptions = this.convertValues(source["themeOptions"], ThemeOption);
	        this.firstLaunch = source["firstLaunch"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	export class WorkbenchView {
	    key: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkbenchView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.label = source["label"];
	    }
	}
	export class WorkspaceTreeNode {
	    name: string;
	    relativePath: string;
	    nodeType: string;
	    children?: WorkspaceTreeNode[];
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceTreeNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.relativePath = source["relativePath"];
	        this.nodeType = source["nodeType"];
	        this.children = this.convertValues(source["children"], WorkspaceTreeNode);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WorkbenchState {
	    workspace: WorkspaceSummary;
	    tree?: WorkspaceTreeNode;
	    modelTree?: WorkspaceTreeNode;
	    views: WorkbenchView[];
	
	    static createFrom(source: any = {}) {
	        return new WorkbenchState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspace = this.convertValues(source["workspace"], WorkspaceSummary);
	        this.tree = this.convertValues(source["tree"], WorkspaceTreeNode);
	        this.modelTree = this.convertValues(source["modelTree"], WorkspaceTreeNode);
	        this.views = this.convertValues(source["views"], WorkbenchView);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class WorkspaceActionResult {
	    cancelled: boolean;
	    created: boolean;
	    workspace: WorkspaceSummary;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceActionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cancelled = source["cancelled"];
	        this.created = source["created"];
	        this.workspace = this.convertValues(source["workspace"], WorkspaceSummary);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WorkspaceIssue {
	    level: string;
	    message: string;
	    relativePath: string;
	    line: number;
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceIssue(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.level = source["level"];
	        this.message = source["message"];
	        this.relativePath = source["relativePath"];
	        this.line = source["line"];
	    }
	}
	export class WorkspaceIndexState {
	    workspacePath: string;
	    documents: IndexedDocument[];
	    requirements: RequirementOccurrence[];
	    references: ReferenceOccurrence[];
	    issues: WorkspaceIssue[];
	
	    static createFrom(source: any = {}) {
	        return new WorkspaceIndexState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workspacePath = source["workspacePath"];
	        this.documents = this.convertValues(source["documents"], IndexedDocument);
	        this.requirements = this.convertValues(source["requirements"], RequirementOccurrence);
	        this.references = this.convertValues(source["references"], ReferenceOccurrence);
	        this.issues = this.convertValues(source["issues"], WorkspaceIssue);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

