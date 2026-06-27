<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from "vue";
import { EventsOn } from "../wailsjs/runtime/runtime";
import AppIcon from "./components/AppIcon.vue";
import ExplorerTreeNode from "./components/ExplorerTreeNode.vue";
import MonacoEditor from "./components/MonacoEditor.vue";
import { registeredWorkbenchExtensions } from "./extensions/registry";
import { renderMarkdownPreview } from "./utils/markdownRenderer";
import type {
  Artifact,
  CommitWorkspaceRequest,
  CreatePathRequest,
  CreateWorkspaceRequest,
  DocumentState,
  ExportDocumentOverride,
  ExportPDFRequest,
  GraphWorkspaceState,
  GraphWorkspaceStateRequest,
  Relationship,
  RequirementsQueryRequest,
  RequirementsQueryResult,
  RequirementsTraceMatrixRow,
  RequirementsTraceMatrixRequest,
  RequirementsTraceMatrixResult,
  ResolveArtifactIdRequest,
  RestorePathRequest,
  SearchHit,
  SaveDocumentRequest,
  SourceControlCommit,
  SourceControlDiff,
  SourceControlFile,
  SourceControlState,
  StartupState,
  ValidationIssue,
  WorkbenchState,
  WorkspaceFileChange,
  WorkspaceIndexState,
  WorkspaceSummary,
  WorkspaceTreeNode,
} from "./types/backend";

const explorerSectionOrder = ["explorer", "outline", "model"] as const;

type CommandAction = {
  id: string;
  label: string;
  hint: string;
  run: () => void | Promise<void>;
};

type QuickOpenItem = {
  relativePath: string;
  label: string;
  detail: string;
};

type OutlineItem = {
  id: string;
  label: string;
  level: number;
  line: number;
};

type OutlineTreeItem = OutlineItem & {
  children: OutlineTreeItem[];
};

type OutlineVisibleItem = OutlineItem & {
  depth: number;
  expandable: boolean;
  expanded: boolean;
};

type ExplorerSectionKey = (typeof explorerSectionOrder)[number];

type ExplorerSectionState = {
  collapsed: boolean;
  size: number;
};

type ModelVisibleItem = {
  id: string;
  label: string;
  depth: number;
  expandable: boolean;
  expanded: boolean;
  nodeType: string;
  relativePath: string;
};

type MenuAction = {
  id: string;
  label: string;
  hint?: string;
  disabled?: boolean;
  run: () => void | Promise<void>;
};

type MenuGroup = {
  label: string;
  items: MenuAction[];
};

type ActivityBarItem = {
  key: string;
  label: string;
  icon: string;
};

type ToastState = {
  kind: "success" | "info";
  title: string;
  message: string;
  detail?: string;
};

type ContextMenuState = {
  visible: boolean;
  x: number;
  y: number;
  title: string;
  items: MenuAction[];
};

type OpenDocument = DocumentState & {
  draftContent: string;
  savedContent: string;
  isDirty: boolean;
  missingOnDisk: boolean;
};

type ExternalConflictState = {
  relativePath: string;
  diskContent: string;
  draftContent: string;
  diskDeleted: boolean;
};

const startup = ref<StartupState | null>(null);
const workbench = ref<WorkbenchState | null>(null);
const workspaceIndex = ref<WorkspaceIndexState | null>(null);
const graphWorkspace = ref<GraphWorkspaceState | null>(null);
const requirementsQuery = ref<RequirementsQueryResult | null>(null);
const requirementsTraceMatrix = ref<RequirementsTraceMatrixResult | null>(null);
const selectedWorkspace = ref<WorkspaceSummary | null>(null);
const selectedNodePath = ref("");
const activeDocumentPath = ref("");
const openDocuments = ref<OpenDocument[]>([]);
const error = ref("");
const busy = ref(false);
const toast = ref<ToastState | null>(null);
const activeTheme = ref("dark");
const activeView = ref("explorer");
const activeBottomTab = ref("problems");
const expandedPaths = ref<string[]>([]);
const previewVisible = ref(true);
const commandQuery = ref("");
const searchQuery = ref("");
const searchResults = ref<SearchHit[]>([]);
const searchBusy = ref(false);
const searchPanel = ref<"results" | "requirements" | "references" | "issues">("results");
const scmState = ref<SourceControlState | null>(null);
const scmBusy = ref(false);
const scmCommitMessage = ref("");
const scmSelectedPath = ref("");
const scmDiff = ref<SourceControlDiff | null>(null);
const externalConflict = ref<ExternalConflictState | null>(null);
const graphValidationIssues = ref<ValidationIssue[]>([]);
const exportBusy = ref(false);
const graphBusy = ref(false);
const requirementsQueryBusy = ref(false);
const selectedRequirementPublicId = ref("");
const requirementsActivitySearch = ref("");
const requirementsSearchWasDrilldown = ref(false);
const requirementsPreset = ref("all_gaps");
const requirementsSavedFilterKey = ref("all_items");
const requirementsUserScope = ref("all");
const requirementsFocusedArtifactKinds = ref<string[]>([]);
const requirementsFocusTitle = ref("");
const commandPaletteOpen = ref(false);
const quickOpenOpen = ref(false);
const quickOpenQuery = ref("");
const sidebarWidth = ref(280);
const previewWidth = ref(360);
const createDialogOpen = ref(false);
const createDialogType = ref<"document" | "folder">("document");
const createDialogParent = ref("");
const createDialogName = ref("");
const previewDetached = ref(false);
const requirementsPaneDetached = ref(false);
const activeMenu = ref("");
const contextMenu = ref<ContextMenuState>({
  visible: false,
  x: 0,
  y: 0,
  title: "",
  items: [],
});
const commandPaletteInputRef = ref<HTMLInputElement | null>(null);
const quickOpenInputRef = ref<HTMLInputElement | null>(null);
const commandPaletteSelectedIndex = ref(0);
const quickOpenSelectedIndex = ref(0);
const activeOutlineLine = ref(0);
const activeExplorerSection = ref<ExplorerSectionKey>("explorer");
const collapsedOutlineIds = ref<string[]>([]);
const collapsedModelIds = ref<string[]>([]);
const explorerSections = reactive<Record<ExplorerSectionKey, ExplorerSectionState>>({
  explorer: { collapsed: false, size: 0 },
  outline: { collapsed: true, size: 140 },
  model: { collapsed: true, size: 120 },
});
const editorRef = ref<{
  focus: () => void;
  revealLine: (lineNumber: number) => void;
  undo: () => void;
  redo: () => void;
  find: () => void;
  replace: () => void;
  selectAll: () => void;
  copy: () => void;
  cut: () => void;
  paste: () => Promise<void>;
} | null>(null);

const createForm = reactive<CreateWorkspaceRequest>({
  name: "",
  path: "",
});

const menuItems = ["File", "Edit", "View", "Go"];
const defaultWorkbenchViews: ActivityBarItem[] = [
  { key: "explorer", label: "Explorer", icon: "explorer" },
  { key: "search", label: "Search", icon: "search" },
  { key: "source-control", label: "Source Control", icon: "source-control" },
];
const phaseGoals = computed(() => startup.value?.status.phaseGoals ?? []);
const isWorkbenchOpen = computed(() => !!workbench.value?.workspace?.path);
const currentWorkspacePath = computed(() => workbench.value?.workspace.path ?? selectedWorkspace.value?.path ?? "");
const activeDocument = computed(() => openDocuments.value.find((item) => item.relativePath === activeDocumentPath.value) ?? null);
const currentNodeLabel = computed(() => activeDocument.value?.relativePath || selectedNodePath.value || "No file selected");
const editorTheme = computed(() => (activeTheme.value === "light" ? "vs" : "vs-dark"));
const dirtyDocuments = computed(() => openDocuments.value.filter((item) => item.isDirty));
const missingDocuments = computed(() => openDocuments.value.filter((item) => item.missingOnDisk));
const breadcrumbItems = computed(() => {
  if (!activeDocument.value?.relativePath) return ["workspace"];
  return ["workspace", ...activeDocument.value.relativePath.split("/")];
});
const quickOpenItems = computed<QuickOpenItem[]>(() => {
  const docs = workspaceIndex.value?.documents ?? [];
  return docs.map((doc) => ({
    relativePath: doc.relativePath,
    label: doc.title || doc.relativePath.split("/").pop() || doc.relativePath,
    detail: doc.relativePath,
  }));
});
const filteredQuickOpenItems = computed(() => {
  const query = quickOpenQuery.value.trim().toLowerCase();
  if (!query) return quickOpenItems.value;
  return quickOpenItems.value.filter((item) => {
    return item.label.toLowerCase().includes(query) || item.detail.toLowerCase().includes(query);
  });
});
const outlineItems = computed<OutlineItem[]>(() => buildMarkdownOutline(activeDocument.value?.draftContent ?? ""));
const outlineTree = computed(() => buildOutlineTree(outlineItems.value));
const outlineVisibleItems = computed(() => flattenOutlineTree(outlineTree.value, new Set(collapsedOutlineIds.value)));
const outlineBranchIds = computed(() => collectOutlineBranchIds(outlineTree.value));
const outlineAllExpanded = computed(() => outlineBranchIds.value.length > 0 && collapsedOutlineIds.value.length === 0);
const modelVisibleItems = computed(() => flattenModelTree(workbench.value?.modelTree ?? null, new Set(collapsedModelIds.value)));
const hasModelItems = computed(() => modelVisibleItems.value.length > 0);
const flexibleExplorerSection = computed<ExplorerSectionKey | "">(
  () => explorerSectionOrder.find((key) => !explorerSections[key].collapsed) ?? "",
);
const explorerActionTarget = computed(() => {
  const root = workbench.value?.tree ?? null;
  if (!root) return null;
  const selected = selectedNodePath.value ? findTreeNodeByPath(root, selectedNodePath.value) : null;
  if (selected && (selected.nodeType === "folder" || selected.nodeType === "workspace")) {
    return selected;
  }
  return root;
});
const renderedPreview = computed(() =>
  renderMarkdownPreview(activeDocument.value?.draftContent ?? "", workbench.value?.tree ?? null),
);
const previewHtml = computed(() => renderedPreview.value.html);
const previewValidations = computed(() => renderedPreview.value.validations);
const requirementIds = computed(() => renderedPreview.value.requirementIds);
const graphProjectKeys = computed(() => graphWorkspace.value?.projectKeys ?? []);
const graphArtifactCountRows = computed(() =>
  Object.entries(graphWorkspace.value?.artifactCountsByKind ?? {}).sort((left, right) => right[1] - left[1]),
);
const graphRecentArtifacts = computed(() => graphWorkspace.value?.recentlyTouchedArtifacts ?? []);
const graphRelationships = computed(() => graphWorkspace.value?.relationships ?? []);
const graphValidationSummary = computed(() => graphWorkspace.value?.validationSummary ?? null);
const totalGraphArtifacts = computed(() =>
  Object.values(graphWorkspace.value?.artifactCountsByKind ?? {}).reduce((total, count) => total + count, 0),
);
const requirementsGapRows = computed(() => requirementsQuery.value?.rows ?? []);
const requirementsGapCounts = computed(() => requirementsQuery.value?.countsByGapKind ?? {});
const requirementsAvailablePresets = computed(() => requirementsQuery.value?.availablePresets ?? ["all_gaps"]);
const requirementsFilterPresets = computed(
  () => requirementsQuery.value?.filterPresets ?? requirementsTraceMatrix.value?.filterPresets ?? [],
);
const requirementsAppliedUserScope = computed(
  () => requirementsQuery.value?.appliedUserScope ?? requirementsTraceMatrix.value?.appliedUserScope ?? "all",
);
const requirementsAppliedSavedFilterKey = computed(
  () => requirementsQuery.value?.appliedSavedFilterKey ?? requirementsTraceMatrix.value?.appliedSavedFilterKey ?? "",
);
const requirementsTraceMatrixRows = computed(() => requirementsTraceMatrix.value?.rows ?? []);
const activityItems = computed<ActivityBarItem[]>(() => {
  const coreItems = (workbench.value?.views?.length
    ? workbench.value.views.map((view) => ({
        key: view.key,
        label: view.label,
        icon: viewIconName(view.key),
      }))
    : defaultWorkbenchViews
  ).filter((item, index, items) => items.findIndex((entry) => entry.key === item.key) === index);

  const extensionItems = registeredWorkbenchExtensions
    .filter((extension) => extension.activity)
    .sort((left, right) => (left.activity?.order ?? 0) - (right.activity?.order ?? 0))
    .map((extension) => ({
      key: extension.id,
      label: extension.displayName,
      icon: extension.activity?.icon ?? "panel-right",
    }));

  return [...coreItems, ...extensionItems];
});
const activeActivityContribution = computed(() =>
  registeredWorkbenchExtensions.find((extension) => extension.id === activeView.value)?.activity ?? null,
);
const activeSidebarTitle = computed(() => activityItems.value.find((item) => item.key === activeView.value)?.label ?? activeView.value);
const isExtensionActivity = computed(() => !!activeActivityContribution.value);
const selectedRequirementArtifact = computed(() => {
  const artifactById = new Map<string, Artifact>();
  graphRecentArtifacts.value.forEach((artifact) => {
    artifactById.set(artifact.publicId, artifact);
  });
  requirementsGapRows.value.forEach((row) => {
    if (row.artifact?.publicId) {
      artifactById.set(row.artifact.publicId, row.artifact);
    }
  });
  const artifacts = Array.from(artifactById.values());
  if (selectedRequirementPublicId.value) {
    return artifacts.find((artifact) => artifact.publicId === selectedRequirementPublicId.value) ?? null;
  }
  if (activeDocument.value?.relativePath) {
    return (
      artifacts.find((artifact) => {
        const sourcePath = artifact.fields?.source_path;
        return typeof sourcePath === "string" && sourcePath === activeDocument.value?.relativePath;
      }) ?? null
    );
  }
  return artifacts[0] ?? null;
});
const showDockedPreview = computed(() => !isExtensionActivity.value && previewVisible.value && !previewDetached.value);
const showDockedRequirementsPane = computed(
  () => isExtensionActivity.value && !!activeActivityContribution.value?.rightSidebar && !requirementsPaneDetached.value,
);
const requirementsActivityGridStyle = computed(() =>
  showDockedRequirementsPane.value
    ? { gridTemplateColumns: `minmax(0, 1fr) 4px ${previewWidth.value}px` }
    : { gridTemplateColumns: "minmax(0, 1fr)" },
);
const createWorkspaceValidationMessage = computed(() => {
  const path = createForm.path.trim();
  const name = createForm.name.trim();
  if (!path) return "Choose a workspace root folder path.";
  if (name.includes("/") || name.includes("\\")) {
    return "Workspace name must not contain path separators.";
  }
  return "";
});
const selectedScmFile = computed(
  () => scmState.value?.changedFiles.find((item) => item.relativePath === scmSelectedPath.value) ?? null,
);
const scmCommits = computed<SourceControlCommit[]>(() => scmState.value?.history ?? []);
let workspaceRefreshTimer = 0;
let toastTimer = 0;
let disposeWorkspaceWatcherListener: (() => void) | null = null;
let previewWindow: Window | null = null;
let requirementsPaneWindow: Window | null = null;

function cloneExplorerSections() {
  return {
    explorer: { ...explorerSections.explorer },
    outline: { ...explorerSections.outline },
    model: { ...explorerSections.model },
  };
}

function escapeHtml(value: unknown) {
  return String(value)
    .split("&")
    .join("&amp;")
    .split("<")
    .join("&lt;")
    .split(">")
    .join("&gt;")
    .split('"')
    .join("&quot;")
    .split("'")
    .join("&#39;");
}

function buildMarkdownOutline(content: string): OutlineItem[] {
  const lines = content.split(/\r?\n/);
  const items: OutlineItem[] = [];
  let activeFence = "";

  lines.forEach((line, index) => {
    const trimmed = line.trim();
    const fenceMatch = trimmed.match(/^(```+|~~~+)/);
    if (fenceMatch) {
      const marker = fenceMatch[1][0];
      if (!activeFence) {
        activeFence = marker;
        return;
      }
      if (activeFence === marker) {
        activeFence = "";
        return;
      }
    }

    if (activeFence) return;

    const headingMatch = line.match(/^(#{1,6})\s+(.+?)\s*#*\s*$/);
    if (!headingMatch) return;

    items.push({
      id: `outline-${index + 1}`,
      label: headingMatch[2].trim(),
      level: headingMatch[1].length,
      line: index + 1,
    });
  });

  return items;
}

function buildOutlineTree(items: OutlineItem[]): OutlineTreeItem[] {
  const roots: OutlineTreeItem[] = [];
  const stack: OutlineTreeItem[] = [];

  items.forEach((item) => {
    const node: OutlineTreeItem = {
      ...item,
      children: [],
    };

    while (stack.length && stack[stack.length - 1].level >= item.level) {
      stack.pop();
    }

    if (stack.length) {
      stack[stack.length - 1].children.push(node);
    } else {
      roots.push(node);
    }

    stack.push(node);
  });

  return roots;
}

function flattenOutlineTree(nodes: OutlineTreeItem[], collapsedIds: Set<string>, depth = 0): OutlineVisibleItem[] {
  const rows: OutlineVisibleItem[] = [];

  nodes.forEach((node) => {
    const expandable = node.children.length > 0;
    const expanded = expandable && !collapsedIds.has(node.id);
    rows.push({
      id: node.id,
      label: node.label,
      level: node.level,
      line: node.line,
      depth,
      expandable,
      expanded,
    });
    if (expandable && expanded) {
      rows.push(...flattenOutlineTree(node.children, collapsedIds, depth + 1));
    }
  });

  return rows;
}

function collectOutlineBranchIds(nodes: OutlineTreeItem[]): string[] {
  const ids: string[] = [];
  nodes.forEach((node) => {
    if (node.children.length) {
      ids.push(node.id);
      ids.push(...collectOutlineBranchIds(node.children));
    }
  });
  return ids;
}

function flattenModelTree(tree: WorkspaceTreeNode | null, collapsedIds: Set<string>, depth = 0): ModelVisibleItem[] {
  if (!tree?.children?.length) return [];

  const rows: ModelVisibleItem[] = [];
  const visit = (node: WorkspaceTreeNode, nextDepth: number) => {
    const expandable = !!node.children?.length;
    const expanded = expandable && !collapsedIds.has(node.relativePath);
    rows.push({
      id: node.relativePath,
      label: node.name,
      depth: nextDepth,
      expandable,
      expanded,
      nodeType: node.nodeType,
      relativePath: node.relativePath,
    });

    if (expandable && expanded) {
      node.children?.forEach((child) => visit(child, nextDepth + 1));
    }
  };

  tree.children.forEach((child) => visit(child, depth));
  return rows;
}

function findTreeNodeByPath(node: WorkspaceTreeNode | null, relativePath: string): WorkspaceTreeNode | null {
  if (!node) return null;
  if (node.relativePath === relativePath) return node;
  for (const child of node.children ?? []) {
    const found = findTreeNodeByPath(child, relativePath);
    if (found) return found;
  }
  return null;
}

function storageKey(suffix: string) {
  return `${currentWorkspacePath.value || "global"}:${suffix}`;
}

function clearError() {
  error.value = "";
}

function dismissToast() {
  if (toastTimer) {
    window.clearTimeout(toastTimer);
    toastTimer = 0;
  }
  toast.value = null;
}

function showToast(kind: ToastState["kind"], title: string, message: string, detail = "") {
  dismissToast();
  toast.value = { kind, title, message, detail };
  toastTimer = window.setTimeout(() => {
    toast.value = null;
    toastTimer = 0;
  }, 4200);
}

function describeError(action: string, err: unknown) {
  const fallback = `${action} failed.`;
  const message = err instanceof Error ? err.message.trim() : "";
  if (!message) return fallback;

  const normalized = message.toLowerCase();
  if (normalized.includes("desktop runtime is not ready")) {
    return "The desktop shell is still starting. Wait a moment and try again.";
  }
  if (normalized.includes("choose a workspace root folder first")) {
    return "Choose a workspace root folder before continuing.";
  }
  if (normalized.includes("was not found")) {
    return `${action} failed because the selected folder or file no longer exists.`;
  }
  if (normalized.includes("cannot be opened because access is denied")) {
    return `${action} failed because Windows denied access to the selected folder.`;
  }
  if (normalized.includes("workspace root path points to a file")) {
    return "Choose a folder path for the workspace root, not a file.";
  }
  if (normalized.includes("workspace root must be a folder")) {
    return "Choose a folder as the workspace root.";
  }
  if (normalized.includes("workspace name must not contain path separators")) {
    return "Workspace name must not contain slash or backslash characters.";
  }
  if (normalized.includes("path escapes workspace")) {
    return `${action} failed because the target path is outside the workspace root.`;
  }
  if (normalized.includes("export cancelled")) {
    return "";
  }
  return message || fallback;
}

function showError(action: string, err: unknown) {
  error.value = describeError(action, err);
}

function formatGraphLabel(value: string) {
  return value
    .split("_")
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

function normalizeValidationSeverity(severity?: string) {
  const normalized = (severity ?? "info").trim().toLowerCase();
  if (normalized === "warning" || normalized === "error" || normalized === "info") {
    return normalized;
  }
  return "info";
}

function validationIssueKey(issue: ValidationIssue, index: number) {
  return issue.issueId || `${issue.code}-${issue.artifactPublicId || issue.artifactNodeKey || issue.sourcePath || index}`;
}

function selectRequirementArtifact(publicId: string) {
  selectedRequirementPublicId.value = publicId;
}

async function openRequirementArtifactSource(artifact: Artifact) {
  const sourcePath = typeof artifact.fields?.source_path === "string" ? artifact.fields.source_path : "";
  if (!sourcePath) {
    showToast("info", "No source document", artifact.publicId, "This artifact is not yet linked to a source document path.");
    return;
  }
  selectRequirementArtifact(artifact.publicId);
  await setActiveView("explorer");
  await openDocumentByPath(sourcePath);
}

function requirementOccurrencesForPath(relativePath: string) {
  return (workspaceIndex.value?.requirements ?? []).filter((item) => item.relativePath === relativePath);
}

function isRequirementBearingPath(relativePath: string) {
  return requirementOccurrencesForPath(relativePath).length > 0;
}

function knownRequirementArtifacts() {
  const artifactById = new Map<string, Artifact>();
  graphRecentArtifacts.value.forEach((artifact) => {
    artifactById.set(artifact.publicId, artifact);
  });
  requirementsGapRows.value.forEach((row) => {
    if (row.artifact?.publicId) {
      artifactById.set(row.artifact.publicId, row.artifact);
    }
  });
  return Array.from(artifactById.values());
}

function artifactMatchesRequirementId(artifact: Artifact, requirementId: string) {
  if (artifact.publicId === requirementId) return true;
  return (artifact.aliases ?? []).includes(requirementId);
}

function cachedRequirementArtifactForPath(relativePath: string) {
  const requirementIds = new Set(requirementOccurrencesForPath(relativePath).map((item) => item.id));
  return (
    knownRequirementArtifacts().find((artifact) => {
      const sourcePath = artifact.fields?.source_path;
      if (typeof sourcePath === "string" && sourcePath === relativePath) {
        return true;
      }
      for (const requirementId of requirementIds) {
        if (artifactMatchesRequirementId(artifact, requirementId)) {
          return true;
        }
      }
      return false;
    }) ?? null
  );
}

async function resolveRequirementArtifactForPath(relativePath: string) {
  const cached = cachedRequirementArtifactForPath(relativePath);
  if (cached || !currentWorkspacePath.value) {
    return cached;
  }

  for (const occurrence of requirementOccurrencesForPath(relativePath)) {
    try {
      const request: ResolveArtifactIdRequest = {
        workspacePath: currentWorkspacePath.value,
        publicIdOrAlias: occurrence.id,
      };
      const result = await window.go?.main?.App?.ResolveArtifactId?.(request);
      if (result?.artifact) {
        return result.artifact;
      }
    } catch {
      // Keep the command resilient; the requirements view still opens even if lookup fails.
    }
  }
  return null;
}

async function openPreviewForPath(relativePath: string) {
  await setActiveView("explorer");
  await openDocumentByPath(relativePath);
  previewVisible.value = true;
  persistLayout();
}

async function openRequirementViewForPath(relativePath: string) {
  await openDocumentByPath(relativePath);
  const artifact = await resolveRequirementArtifactForPath(relativePath);
  await setActiveView("requirements");
  if (artifact?.publicId) {
    selectRequirementArtifact(artifact.publicId);
    return;
  }

  const occurrences = requirementOccurrencesForPath(relativePath);
  if (occurrences.length) {
    showToast(
      "info",
      "Requirements view opened",
      relativePath,
      "Indexed requirement IDs were found, but no materialized artifact could be resolved yet.",
    );
  }
}

function persistJson(key: string, value: unknown) {
  try {
    localStorage.setItem(storageKey(key), JSON.stringify(value));
  } catch {
    // Ignore storage errors in desktop shell.
  }
}

function readJson<T>(key: string, fallback: T): T {
  try {
    const raw = localStorage.getItem(storageKey(key));
    return raw ? (JSON.parse(raw) as T) : fallback;
  } catch {
    return fallback;
  }
}

function persistExpandedPaths() {
  if (!currentWorkspacePath.value) return;
  persistJson("expandedPaths", expandedPaths.value);
}

function restoreExpandedPaths() {
  if (!currentWorkspacePath.value) return;
  expandedPaths.value = readJson("expandedPaths", [] as string[]);
}

function persistLayout() {
  if (!currentWorkspacePath.value) return;
  persistJson("layout", {
    sidebarWidth: sidebarWidth.value,
    previewWidth: previewWidth.value,
    previewVisible: previewVisible.value,
    previewDetached: previewDetached.value,
    requirementsPaneDetached: requirementsPaneDetached.value,
    explorerSections: cloneExplorerSections(),
  });
}

function restoreLayout() {
  if (!currentWorkspacePath.value) return;
  const layout = readJson("layout", {
    sidebarWidth: 280,
    previewWidth: 360,
    previewVisible: true,
    previewDetached: false,
    requirementsPaneDetached: false,
    explorerSections: {
      explorer: { collapsed: false, size: 0 },
      outline: { collapsed: true, size: 140 },
      model: { collapsed: true, size: 120 },
    },
  });
  sidebarWidth.value = layout.sidebarWidth ?? 280;
  previewWidth.value = layout.previewWidth ?? 360;
  previewVisible.value = layout.previewVisible ?? true;
  previewDetached.value = layout.previewDetached ?? false;
  requirementsPaneDetached.value = layout.requirementsPaneDetached ?? false;
  const sections = layout.explorerSections ?? {};
  explorerSections.explorer.collapsed = sections.explorer?.collapsed ?? false;
  explorerSections.explorer.size = sections.explorer?.size ?? 0;
  explorerSections.outline.collapsed = sections.outline?.collapsed ?? true;
  explorerSections.outline.size = sections.outline?.size ?? 140;
  explorerSections.model.collapsed = sections.model?.collapsed ?? true;
  explorerSections.model.size = sections.model?.size ?? 120;
}

function persistActiveView() {
  if (!currentWorkspacePath.value) return;
  try {
    localStorage.setItem(storageKey("activeView"), activeView.value);
  } catch {
    // Ignore storage errors in desktop shell.
  }
}

function restoreActiveView() {
  if (!currentWorkspacePath.value) return;
  try {
    activeView.value = localStorage.getItem(storageKey("activeView")) || "explorer";
  } catch {
    activeView.value = "explorer";
  }
}

function applyTheme(theme: string) {
  activeTheme.value = theme;
  document.documentElement.dataset.theme = theme;
  try {
    localStorage.setItem("sc_theme", theme);
  } catch {
    // Ignore storage errors in desktop shell.
  }
}

function restoreTheme() {
  try {
    const saved = localStorage.getItem("sc_theme");
    if (saved) {
      applyTheme(saved);
      return;
    }
  } catch {
    // Ignore storage errors in desktop shell.
  }
  applyTheme("dark");
}

async function loadStartupState() {
  try {
    const result = await window.go?.main?.App?.GetStartupState?.();
    if (!result) {
      error.value = "Wails bridge is not available yet. Run this screen inside the desktop shell.";
      return;
    }
    startup.value = result;
  } catch (err) {
    showError("Load startup state", err);
  }
}

async function loadWorkbench(path: string) {
  const result = await window.go?.main?.App?.GetWorkbenchState?.(path);
  if (!result) {
    throw new Error("Failed to load workbench state.");
  }
  workbench.value = result;
  selectedWorkspace.value = result.workspace;
  selectedNodePath.value = "";
  activeDocumentPath.value = "";
  openDocuments.value = [];
  requirementsPreset.value = "all_gaps";
  requirementsSavedFilterKey.value = "all_items";
  requirementsUserScope.value = "all";
  restoreActiveView();
  restoreExpandedPaths();
  restoreLayout();
  await loadWorkspaceIndex(path);
  await loadGraphWorkspaceState(path);
  await startWorkspaceWatch(path);
  if (activeView.value === "source-control" || scmState.value?.repositoryReady) {
    await loadSourceControlState(path);
  }
}

async function loadWorkspaceIndex(path: string) {
  const result = await window.go?.main?.App?.GetWorkspaceIndex?.(path);
  workspaceIndex.value = result ?? null;
}

async function loadGraphWorkspaceState(path: string) {
  graphBusy.value = true;
  try {
    const request: GraphWorkspaceStateRequest = {
      workspacePath: path,
    };
    const result = await window.go?.main?.App?.GetGraphWorkspaceState?.(request);
    graphWorkspace.value = result ?? null;
    if (!selectedRequirementPublicId.value && result?.recentlyTouchedArtifacts?.length) {
      selectedRequirementPublicId.value = result.recentlyTouchedArtifacts[0].publicId;
    }
  } catch (err) {
    showError("Load requirements workspace state", err);
  } finally {
    graphBusy.value = false;
  }

  await loadRequirementsQuery(path);
}

async function loadRequirementsQuery(path: string) {
  requirementsQueryBusy.value = true;
  try {
    const request: RequirementsQueryRequest = {
      workspacePath: path,
      preset: requirementsPreset.value,
      savedFilterKey: requirementsSavedFilterKey.value,
      userScope: requirementsUserScope.value,
      maxResults: 50,
    };
    const result = await window.go?.main?.App?.QueryRequirements?.(request);
    requirementsQuery.value = result ?? null;
    if (result) {
      requirementsPreset.value = result.preset || requirementsPreset.value;
      requirementsSavedFilterKey.value = result.appliedSavedFilterKey || requirementsSavedFilterKey.value;
      requirementsUserScope.value = result.appliedUserScope || requirementsUserScope.value;
    }
  } catch (err) {
    showError("Load requirements dashboard", err);
  } finally {
    requirementsQueryBusy.value = false;
  }

  await loadRequirementsTraceMatrix(path);
}

async function loadRequirementsTraceMatrix(path: string) {
  try {
    const request: RequirementsTraceMatrixRequest = {
      workspacePath: path,
      savedFilterKey: requirementsSavedFilterKey.value,
      userScope: requirementsUserScope.value,
    };
    const result = await window.go?.main?.App?.GetRequirementsTraceMatrix?.(request);
    requirementsTraceMatrix.value = result ?? null;
  } catch (err) {
    showError("Load requirements trace matrix", err);
  }
}

async function loadSourceControlState(path: string) {
  scmBusy.value = true;
  try {
    const result = await window.go?.main?.App?.GetSourceControlState?.(path);
    scmState.value = result ?? null;

    const selectedStillExists = !!result?.changedFiles?.some((item) => item.relativePath === scmSelectedPath.value);
    if (!selectedStillExists) {
      scmSelectedPath.value = result?.changedFiles?.[0]?.relativePath ?? "";
      scmDiff.value = null;
    }
    if (!result?.changedFiles?.length) {
      scmSelectedPath.value = "";
      scmDiff.value = null;
    }
  } catch (err) {
    showError("Load source control state", err);
  } finally {
    scmBusy.value = false;
  }
}

async function refreshSourceControlState() {
  if (!currentWorkspacePath.value) return;
  if (activeView.value !== "source-control" && !scmState.value?.repositoryReady) return;
  await loadSourceControlState(currentWorkspacePath.value);
}

async function startWorkspaceWatch(path: string) {
  try {
    await window.go?.main?.App?.StartWorkspaceWatch?.(path);
  } catch (err) {
    showError("Start workspace watch", err);
  }
}

async function stopWorkspaceWatch() {
  try {
    await window.go?.main?.App?.StopWorkspaceWatch?.();
  } catch {
    // Ignore watcher stop errors during workspace teardown.
  }
}

async function refreshWorkspaceStructureState() {
  if (!currentWorkspacePath.value) return;
  try {
    const result = await window.go?.main?.App?.GetWorkbenchState?.(currentWorkspacePath.value);
    if (result) {
      workbench.value = result;
      selectedWorkspace.value = result.workspace;
    }
  } catch (err) {
    showError("Refresh workspace structure", err);
  }

  await loadWorkspaceIndex(currentWorkspacePath.value);
  await loadGraphWorkspaceState(currentWorkspacePath.value);
  reconcileOpenDocumentsWithWorkspaceState();
  await refreshSourceControlState();
}

function scheduleWorkspaceRefresh() {
  if (!currentWorkspacePath.value) return;
  if (workspaceRefreshTimer) {
    window.clearTimeout(workspaceRefreshTimer);
  }
  workspaceRefreshTimer = window.setTimeout(() => {
    workspaceRefreshTimer = 0;
    void refreshWorkspaceStructureState();
  }, 180);
}

function rememberWorkspace(result?: { workspace: WorkspaceSummary }) {
  if (!result?.workspace?.path) return;
  selectedWorkspace.value = result.workspace;
}

function closeWorkspace() {
  void stopWorkspaceWatch();
  dockPreview();
  dockRequirementsPane();
  workbench.value = null;
  workspaceIndex.value = null;
  graphWorkspace.value = null;
  requirementsQuery.value = null;
  requirementsTraceMatrix.value = null;
  scmState.value = null;
  scmCommitMessage.value = "";
  scmSelectedPath.value = "";
  scmDiff.value = null;
  externalConflict.value = null;
  graphValidationIssues.value = [];
  requirementsQueryBusy.value = false;
  selectedRequirementPublicId.value = "";
  requirementsActivitySearch.value = "";
  requirementsSearchWasDrilldown.value = false;
  requirementsPreset.value = "all_gaps";
  requirementsSavedFilterKey.value = "all_items";
  requirementsUserScope.value = "all";
  requirementsFocusedArtifactKinds.value = [];
  requirementsFocusTitle.value = "";
  selectedNodePath.value = "";
  activeDocumentPath.value = "";
  openDocuments.value = [];
  commandPaletteOpen.value = false;
  quickOpenOpen.value = false;
  activeMenu.value = "";
  searchQuery.value = "";
  searchResults.value = [];
}

function startWelcomeNewFile() {
  error.value = "Create or open a workspace root first, then use New File inside the workbench.";
}

async function openWorkspacePicker() {
  busy.value = true;
  clearError();
  try {
    const result = await window.go?.main?.App?.PickWorkspaceRoot?.();
    if (result?.cancelled) return;
    rememberWorkspace(result);
    await loadStartupState();
    if (result?.workspace?.path) {
      await loadWorkbench(result.workspace.path);
    }
  } catch (err) {
    showError("Open workspace", err);
  } finally {
    busy.value = false;
  }
}

async function createWorkspace() {
  if (createWorkspaceValidationMessage.value) {
    error.value = createWorkspaceValidationMessage.value;
    return;
  }

  busy.value = true;
  clearError();
  try {
    const result = await window.go?.main?.App?.CreateWorkspaceRoot?.({
      name: createForm.name.trim(),
      path: createForm.path.trim(),
    });
    rememberWorkspace(result);
    createForm.name = "";
    createForm.path = "";
    await loadStartupState();
    if (result?.workspace?.path) {
      await loadWorkbench(result.workspace.path);
    }
  } catch (err) {
    showError("Create workspace", err);
  } finally {
    busy.value = false;
  }
}

async function useRecent(workspace: WorkspaceSummary) {
  busy.value = true;
  clearError();
  try {
    const result = await window.go?.main?.App?.OpenRecentWorkspace?.(workspace.path);
    rememberWorkspace(result);
    await loadStartupState();
    if (result?.workspace?.path) {
      await loadWorkbench(result.workspace.path);
    }
  } catch (err) {
    await loadStartupState();
    showError("Open recent workspace", err);
  } finally {
    busy.value = false;
  }
}

async function setActiveView(view: string) {
  activeView.value = view;
  persistActiveView();
  if (view === "source-control" && currentWorkspacePath.value) {
    await loadSourceControlState(currentWorkspacePath.value);
  }
}

function cycleTabs(direction: 1 | -1) {
  if (!openDocuments.value.length) return;
  const currentIndex = openDocuments.value.findIndex((item) => item.relativePath === activeDocumentPath.value);
  const baseIndex = currentIndex >= 0 ? currentIndex : 0;
  const nextIndex = (baseIndex + direction + openDocuments.value.length) % openDocuments.value.length;
  focusTab(openDocuments.value[nextIndex].relativePath);
}

function viewIconName(view: string) {
  if (view === "search") return "search";
  if (view === "source-control") return "source-control";
  if (view === "requirements") return "branch";
  return "explorer";
}

function toggleMenu(label: string) {
  activeMenu.value = activeMenu.value === label ? "" : label;
  hideContextMenu();
}

function switchMenuOnHover(label: string) {
  if (activeMenu.value) {
    activeMenu.value = label;
  }
}

function closeMenus() {
  activeMenu.value = "";
}

function openQuickOpen(initial = "") {
  quickOpenQuery.value = initial;
  quickOpenOpen.value = true;
  commandPaletteOpen.value = false;
  closeMenus();
}

function closeQuickOpen() {
  quickOpenOpen.value = false;
  quickOpenQuery.value = "";
}

async function openQuickOpenSelection(item: QuickOpenItem) {
  closeQuickOpen();
  await openDocumentByPath(item.relativePath);
}

function runFirstQuickOpenResult() {
  const selected = filteredQuickOpenItems.value[quickOpenSelectedIndex.value] ?? filteredQuickOpenItems.value[0];
  if (selected) {
    void openQuickOpenSelection(selected);
  }
}

function moveQuickOpenSelection(direction: 1 | -1) {
  const items = filteredQuickOpenItems.value;
  if (!items.length) return;
  quickOpenSelectedIndex.value = (quickOpenSelectedIndex.value + direction + items.length) % items.length;
}

function jumpToOutlineItem(item: OutlineItem) {
  activeOutlineLine.value = item.line;
  editorRef.value?.revealLine(item.line);
}

function toggleOutlineNode(id: string) {
  collapsedOutlineIds.value = collapsedOutlineIds.value.includes(id)
    ? collapsedOutlineIds.value.filter((item) => item !== id)
    : [...collapsedOutlineIds.value, id];
}

function toggleOutlineBranches() {
  collapsedOutlineIds.value = outlineAllExpanded.value ? [...outlineBranchIds.value] : [];
}

function toggleModelNode(id: string) {
  collapsedModelIds.value = collapsedModelIds.value.includes(id)
    ? collapsedModelIds.value.filter((item) => item !== id)
    : [...collapsedModelIds.value, id];
}

function toggleExplorerSection(key: ExplorerSectionKey) {
  explorerSections[key].collapsed = !explorerSections[key].collapsed;
  activeExplorerSection.value = key;
  persistLayout();
}

function explorerSectionBodyStyle(key: ExplorerSectionKey) {
  if (explorerSections[key].collapsed || flexibleExplorerSection.value === key) {
    return undefined;
  }
  return {
    height: `${explorerSections[key].size}px`,
  };
}

function startExplorerSectionResize(upper: ExplorerSectionKey, lower: ExplorerSectionKey, event: MouseEvent) {
  if (explorerSections[upper].collapsed || explorerSections[lower].collapsed) return;

  const minimums: Record<ExplorerSectionKey, number> = {
    explorer: 160,
    model: 96,
    outline: 110,
  };
  const startY = event.clientY;
  const startUpper = explorerSections[upper].size;
  const startLower = explorerSections[lower].size;
  const flexible = flexibleExplorerSection.value;

  const onMove = (moveEvent: MouseEvent) => {
    const delta = moveEvent.clientY - startY;
    if (flexible === upper) {
      explorerSections[lower].size = Math.max(minimums[lower], startLower - delta);
      return;
    }
    if (flexible === lower) {
      explorerSections[upper].size = Math.max(minimums[upper], startUpper + delta);
      return;
    }

    const total = startUpper + startLower;
    const nextUpper = Math.min(total - minimums[lower], Math.max(minimums[upper], startUpper + delta));
    explorerSections[upper].size = nextUpper;
    explorerSections[lower].size = total - nextUpper;
  };

  const onUp = () => {
    window.removeEventListener("mousemove", onMove);
    window.removeEventListener("mouseup", onUp);
    persistLayout();
  };

  window.addEventListener("mousemove", onMove);
  window.addEventListener("mouseup", onUp);
}

function activateModelItem(item: ModelVisibleItem) {
  activeExplorerSection.value = "model";
  if (item.expandable) {
    toggleModelNode(item.id);
    return;
  }

  if (item.nodeType === "document") {
    void openDocumentByPath(item.relativePath);
    return;
  }

  selectedNodePath.value = item.relativePath;
}

function focusEditor() {
  editorRef.value?.focus();
}

function runEditorEditAction(action: "undo" | "redo" | "find" | "replace" | "selectAll" | "copy" | "cut" | "paste") {
  switch (action) {
    case "undo":
      editorRef.value?.undo();
      break;
    case "redo":
      editorRef.value?.redo();
      break;
    case "find":
      editorRef.value?.find();
      break;
    case "replace":
      editorRef.value?.replace();
      break;
    case "selectAll":
      editorRef.value?.selectAll();
      break;
    case "copy":
      editorRef.value?.copy();
      break;
    case "cut":
      editorRef.value?.cut();
      break;
    case "paste":
      void editorRef.value?.paste();
      break;
  }
}

function togglePreviewDock() {
  previewVisible.value = !previewVisible.value;
  if (!previewVisible.value && previewDetached.value) {
    dockPreview();
  }
  persistLayout();
}

function missingGovernanceMarkers(artifact: Artifact | null) {
  if (!artifact) return [];
  const tags = new Set((artifact.tags ?? []).map((tag) => tag.trim().toLowerCase()).filter(Boolean));
  return ["safety", "security", "legal"].filter((tag) => !tags.has(tag));
}

function buildPreviewWindowMarkup() {
  const title = activeDocument.value?.name ?? "Preview";
  const themeClass = activeTheme.value === "light" ? "light" : "dark";
  return `<!DOCTYPE html>
<html lang="en" class="${themeClass}">
<head>
  <meta charset="utf-8" />
  <title>${title} - Preview</title>
  <style>
    :root {
      color-scheme: dark;
      --bg: #1e1e1e;
      --panel: #252526;
      --border: #2a2d2e;
      --text: #cccccc;
      --muted: #8f8f8f;
      --strong: #ffffff;
      --accent: #007acc;
    }
    html.light {
      color-scheme: light;
      --bg: #ffffff;
      --panel: #f6f6f6;
      --border: #d4d4d4;
      --text: #1f1f1f;
      --muted: #5f5f5f;
      --strong: #000000;
      --accent: #005fb8;
    }
    body {
      margin: 0;
      background: var(--bg);
      color: var(--text);
      font: 13px/1.6 "Segoe UI", Arial, sans-serif;
    }
    header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      min-height: 36px;
      padding: 0 12px;
      border-bottom: 1px solid var(--border);
      background: var(--panel);
      color: var(--muted);
    }
    main {
      padding: 18px;
    }
    .markdown-preview {
      color: var(--text);
    }
    .markdown-preview h1, .markdown-preview h2, .markdown-preview h3, .markdown-preview h4 {
      color: var(--strong);
    }
    .markdown-preview pre {
      overflow: auto;
      padding: 12px;
      border: 1px solid var(--border);
      background: var(--panel);
    }
    .markdown-preview code {
      background: var(--panel);
      padding: 0.1em 0.3em;
      border-radius: 4px;
    }
    .markdown-preview blockquote {
      padding-left: 12px;
      border-left: 3px solid var(--accent);
      color: var(--muted);
    }
  </style>
</head>
<body>
  <header>
    <span>SafeCore Preview</span>
    <span>${title}</span>
  </header>
  <main class="markdown-preview">${previewHtml.value || "<p>No preview content.</p>"}</main>
</body>
</html>`;
}

function buildRequirementsPaneWindowMarkup() {
  const artifact = selectedRequirementArtifact.value;
  const themeClass = activeTheme.value === "light" ? "light" : "dark";
  const fieldEntries = artifact ? Object.entries(artifact.fields ?? {}).filter(([key]) => key !== "source_path") : [];
  const artifactIssues = artifact
    ? requirementsGapRows.value.filter((row) => row.artifact?.publicId === artifact.publicId)
    : [];
  const missingTags = missingGovernanceMarkers(artifact);
  const title = activeActivityContribution.value?.rightSidebar?.title ?? "Correction";
  const noSelectionMarkup = "<p class=\"empty\">Select a requirement from the dashboard to inspect its properties here.</p>";
  const artifactMarkup = artifact
    ? `
      <section class="card">
        <div class="card__header">
          <strong>${escapeHtml(artifact.publicId)}</strong>
          <span>${escapeHtml(artifact.status || "draft")}</span>
        </div>
        <div class="grid">
          <div class="detail"><span>Kind</span><strong>${escapeHtml(formatGraphLabel(artifact.artifactKind))}</strong></div>
          <div class="detail"><span>Project</span><strong>${escapeHtml(artifact.projectKey)}</strong></div>
          <div class="detail"><span>Source</span><strong>${escapeHtml(String(artifact.fields?.source_path || "No linked source file yet"))}</strong></div>
          <div class="detail"><span>Title</span><strong>${escapeHtml(artifact.title)}</strong></div>
        </div>
      </section>
      <section class="card">
        <div class="card__header">
          <strong>Missing Tags</strong>
          <span>${missingTags.length} gap(s)</span>
        </div>
        ${
          missingTags.length
            ? `<div class="pill-row">${missingTags.map((tag) => `<span class="pill pill--warn">Missing ${escapeHtml(tag)}</span>`).join("")}</div>`
            : "<p class=\"muted\">Core governance tags are present for this artifact.</p>"
        }
      </section>
      <section class="card">
        <div class="card__header">
          <strong>Field Set</strong>
          <span>${fieldEntries.length} field(s)</span>
        </div>
        ${
          fieldEntries.length
            ? `<div class="list">${fieldEntries
                .map(
                  ([key, value]) =>
                    `<div class="list__item"><strong>${escapeHtml(key)}</strong><span>${escapeHtml(
                      typeof value === "string" ? value : JSON.stringify(value),
                    )}</span></div>`,
                )
                .join("")}</div>`
            : "<p class=\"muted\">No extension-defined fields are attached yet.</p>"
        }
      </section>
      <section class="card">
        <div class="card__header">
          <strong>Selected Artifact Issues</strong>
          <span>${artifactIssues.length} issue(s)</span>
        </div>
        ${
          artifactIssues.length
            ? `<div class="list">${artifactIssues
                .map(
                  (row) =>
                    `<div class="list__item"><strong>${escapeHtml(formatGraphLabel(row.gapKind))}</strong><span>${escapeHtml(
                      row.summary,
                    )}</span><span class="muted">${escapeHtml(row.sourcePath || "Use the linked source document for correction.")}</span></div>`,
                )
                .join("")}</div>`
            : "<p class=\"muted\">No selected-artifact gap rows are returned by the current dashboard query.</p>"
        }
      </section>`
    : noSelectionMarkup;

  return `<!DOCTYPE html>
<html lang="en" class="${themeClass}">
<head>
  <meta charset="utf-8" />
  <title>${escapeHtml(title)} - SafeCore</title>
  <style>
    :root {
      color-scheme: dark;
      --bg: #1e1e1e;
      --panel: #252526;
      --card: #202224;
      --border: #2a2d2e;
      --text: #cccccc;
      --muted: #8f8f8f;
      --strong: #ffffff;
      --accent: #007acc;
      --warn: #d7ba7d;
    }
    html.light {
      color-scheme: light;
      --bg: #ffffff;
      --panel: #f6f6f6;
      --card: #fafafa;
      --border: #d4d4d4;
      --text: #1f1f1f;
      --muted: #5f5f5f;
      --strong: #000000;
      --accent: #005fb8;
      --warn: #8a5d00;
    }
    body {
      margin: 0;
      background: var(--bg);
      color: var(--text);
      font: 13px/1.5 "Segoe UI", Arial, sans-serif;
    }
    header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      min-height: 36px;
      padding: 0 12px;
      border-bottom: 1px solid var(--border);
      background: var(--panel);
      color: var(--muted);
    }
    main {
      display: grid;
      gap: 12px;
      padding: 14px;
    }
    .card {
      border: 1px solid var(--border);
      background: var(--card);
      border-radius: 6px;
      padding: 12px;
    }
    .card__header, .list__item, .detail {
      display: flex;
      gap: 12px;
      justify-content: space-between;
    }
    .card__header {
      align-items: center;
      margin-bottom: 10px;
      color: var(--muted);
    }
    .grid {
      display: grid;
      gap: 8px;
    }
    .detail span {
      color: var(--muted);
    }
    .detail strong, .card strong, .list__item strong {
      color: var(--strong);
    }
    .pill-row, .list {
      display: grid;
      gap: 8px;
    }
    .pill {
      display: inline-flex;
      width: fit-content;
      padding: 2px 8px;
      border: 1px solid var(--border);
      border-radius: 999px;
      background: var(--panel);
    }
    .pill--warn {
      color: var(--warn);
      border-color: color-mix(in srgb, var(--warn) 40%, var(--border));
    }
    .list__item {
      align-items: flex-start;
      padding: 8px 0;
      border-top: 1px solid var(--border);
      flex-direction: column;
      gap: 4px;
    }
    .list__item:first-child {
      border-top: 0;
      padding-top: 0;
    }
    .muted, .empty {
      color: var(--muted);
    }
    .empty {
      padding: 6px 0;
    }
  </style>
</head>
<body>
  <header>
    <span>SafeCore ${escapeHtml(title)}</span>
    <span>${escapeHtml(artifact?.publicId || "No selection")}</span>
  </header>
  <main>
    ${artifactMarkup}
    <section class="card">
      <div class="card__header">
        <strong>Workspace Gap Summary</strong>
        <span>${graphValidationSummary.value?.total ?? 0} issue(s)</span>
      </div>
      <div class="grid">
        <div class="detail"><span>Errors</span><strong>${graphValidationSummary.value?.errors ?? 0}</strong></div>
        <div class="detail"><span>Warnings</span><strong>${graphValidationSummary.value?.warnings ?? 0}</strong></div>
        <div class="detail"><span>Orphans</span><strong>${graphValidationSummary.value?.orphanCount ?? 0}</strong></div>
        <div class="detail"><span>Unsatisfied</span><strong>${graphValidationSummary.value?.unsatisfiedCount ?? 0}</strong></div>
        <div class="detail"><span>Unverified</span><strong>${graphValidationSummary.value?.unverifiedCount ?? 0}</strong></div>
      </div>
    </section>
  </main>
</body>
</html>`;
}

function renderDetachedPreview() {
  if (!previewDetached.value || !previewWindow || previewWindow.closed) {
    previewDetached.value = false;
    previewWindow = null;
    persistLayout();
    return;
  }
  previewWindow.document.open();
  previewWindow.document.write(buildPreviewWindowMarkup());
  previewWindow.document.close();
}

function renderDetachedRequirementsPane() {
  if (!requirementsPaneDetached.value || !requirementsPaneWindow || requirementsPaneWindow.closed) {
    requirementsPaneDetached.value = false;
    requirementsPaneWindow = null;
    persistLayout();
    return;
  }
  requirementsPaneWindow.document.open();
  requirementsPaneWindow.document.write(buildRequirementsPaneWindowMarkup());
  requirementsPaneWindow.document.close();
}

function handlePreviewWindowClosed() {
  previewWindow = null;
  if (previewDetached.value) {
    previewDetached.value = false;
    previewVisible.value = true;
    persistLayout();
  }
}

function handleRequirementsPaneWindowClosed() {
  requirementsPaneWindow = null;
  if (requirementsPaneDetached.value) {
    requirementsPaneDetached.value = false;
    persistLayout();
  }
}

function undockPreview() {
  previewVisible.value = true;
  previewDetached.value = true;
  persistLayout();
  previewWindow = window.open("", "safecore-preview", "popup=yes,width=960,height=720,resizable=yes,scrollbars=yes");
  if (!previewWindow) {
    previewDetached.value = false;
    showError("Undock preview", new Error("Preview window could not be opened."));
    persistLayout();
    return;
  }
  previewWindow.onbeforeunload = () => {
    handlePreviewWindowClosed();
  };
  renderDetachedPreview();
}

function dockPreview() {
  previewDetached.value = false;
  if (previewWindow && !previewWindow.closed) {
    previewWindow.close();
  }
  previewWindow = null;
  previewVisible.value = true;
  persistLayout();
}

function undockRequirementsPane() {
  requirementsPaneDetached.value = true;
  persistLayout();
  requirementsPaneWindow = window.open(
    "",
    "safecore-requirements-pane",
    "popup=yes,width=560,height=780,resizable=yes,scrollbars=yes",
  );
  if (!requirementsPaneWindow) {
    requirementsPaneDetached.value = false;
    showError("Undock correction pane", new Error("Correction pane window could not be opened."));
    persistLayout();
    return;
  }
  requirementsPaneWindow.onbeforeunload = () => {
    handleRequirementsPaneWindowClosed();
  };
  renderDetachedRequirementsPane();
}

function dockRequirementsPane() {
  requirementsPaneDetached.value = false;
  if (requirementsPaneWindow && !requirementsPaneWindow.closed) {
    requirementsPaneWindow.close();
  }
  requirementsPaneWindow = null;
  persistLayout();
}

function makeAction(id: string, label: string, run: () => void | Promise<void>, hint = "", disabled = false): MenuAction {
  return { id, label, run, hint, disabled };
}

function showContextMenu(title: string, x: number, y: number, items: MenuAction[]) {
  contextMenu.value = {
    visible: true,
    x,
    y,
    title,
    items: items.filter((item) => !item.disabled),
  };
  closeMenus();
}

function hideContextMenu() {
  contextMenu.value.visible = false;
}

function toggleExpanded(path: string) {
  const idx = expandedPaths.value.indexOf(path);
  if (idx >= 0) expandedPaths.value.splice(idx, 1);
  else expandedPaths.value.push(path);
  persistExpandedPaths();
}

function upsertOpenDocument(doc: DocumentState) {
  const existing = openDocuments.value.find((item) => item.relativePath === doc.relativePath);
  if (existing) {
    existing.workspacePath = doc.workspacePath;
    existing.name = doc.name;
    existing.missingOnDisk = false;
    if (!existing.isDirty) {
      existing.content = doc.content;
      existing.savedContent = doc.content;
      existing.draftContent = doc.content;
    }
    activeDocumentPath.value = doc.relativePath;
    return;
  }

  const nextDoc: OpenDocument = {
    ...doc,
    draftContent: doc.content,
    savedContent: doc.content,
    isDirty: false,
    missingOnDisk: false,
  };
  openDocuments.value.push(nextDoc);
  activeDocumentPath.value = doc.relativePath;
}

async function openDocumentByPath(relativePath: string) {
  const name = relativePath.split("/").pop() || relativePath;
  await selectNode({
    name,
    relativePath,
    nodeType: "document",
  });
}

async function selectNode(node: WorkspaceTreeNode) {
  selectedNodePath.value = node.relativePath;
  if (node.nodeType !== "document" || !currentWorkspacePath.value) {
    return;
  }
  busy.value = true;
  error.value = "";
  try {
    const doc = await window.go?.main?.App?.ReadDocument?.(currentWorkspacePath.value, node.relativePath);
    if (!doc) {
      throw new Error("Failed to open document.");
    }
    upsertOpenDocument(doc);
  } catch (err) {
    showError("Open document", err);
  } finally {
    busy.value = false;
  }
}

function focusTab(path: string) {
  activeDocumentPath.value = path;
  selectedNodePath.value = path;
}

function closeTab(path: string) {
  const nextTabs = openDocuments.value.filter((item) => item.relativePath !== path);
  openDocuments.value = nextTabs;
  if (activeDocumentPath.value === path) {
    activeDocumentPath.value = nextTabs[nextTabs.length - 1]?.relativePath ?? "";
    selectedNodePath.value = activeDocumentPath.value;
  }
}

function updateDraftContent(value: string) {
  const doc = activeDocument.value;
  if (!doc) return;
  doc.draftContent = value;
  doc.isDirty = doc.draftContent !== doc.savedContent;
}

async function saveActiveDocument() {
  const doc = activeDocument.value;
  if (!doc || !currentWorkspacePath.value) return;
  busy.value = true;
  clearError();
  try {
    const payload: SaveDocumentRequest = {
      workspacePath: currentWorkspacePath.value,
      relativePath: doc.relativePath,
      content: doc.draftContent,
    };
    const saved = await window.go?.main?.App?.SaveDocument?.(payload);
    if (!saved) {
      throw new Error("Save failed.");
    }
    const target = openDocuments.value.find((item) => item.relativePath === saved.relativePath);
    if (target) {
      target.content = saved.content;
      target.savedContent = saved.content;
      target.draftContent = saved.content;
      target.isDirty = false;
      target.missingOnDisk = false;
    }
    await loadWorkspaceIndex(currentWorkspacePath.value);
    await refreshSourceControlState();
  } catch (err) {
    showError("Save document", err);
  } finally {
    busy.value = false;
  }
}

function currentExportOverrides(): ExportDocumentOverride[] {
  return openDocuments.value.map((doc) => ({
    relativePath: doc.relativePath,
    content: doc.draftContent,
  }));
}

async function exportPdf(includeChildPages: boolean) {
  if (!currentWorkspacePath.value || !activeDocument.value) return;

  exportBusy.value = true;
  clearError();
  try {
    const payload: ExportPDFRequest = {
      workspacePath: currentWorkspacePath.value,
      relativePath: activeDocument.value.relativePath,
      includeChildPages,
      documentOverrides: currentExportOverrides(),
    };
    const result = await window.go?.main?.App?.ExportPDF?.(payload);
    if (!result) {
      throw new Error("PDF export failed.");
    }
    showToast(
      "success",
      "PDF export completed",
      includeChildPages ? `Documents exported: ${result.documentCount}` : activeDocument.value?.name ?? "Current document",
      `Saved to: ${result.outputPath}`,
    );
  } catch (err) {
    const message = err instanceof Error ? err.message : "Failed to export PDF.";
    if (message.toLowerCase().includes("cancelled")) {
      return;
    }
    showError("Export PDF", err);
  } finally {
    exportBusy.value = false;
  }
}

function markDocumentMissing(relativePath: string) {
  const doc = openDocuments.value.find((item) => item.relativePath === relativePath);
  if (!doc) return;
  doc.missingOnDisk = true;
}

function reconcileOpenDocumentsWithWorkspaceState() {
  const indexedPaths = new Set((workspaceIndex.value?.documents ?? []).map((doc) => doc.relativePath));

  for (const doc of openDocuments.value) {
    doc.missingOnDisk = !indexedPaths.has(doc.relativePath);
  }

  if (activeDocumentPath.value && !openDocuments.value.some((doc) => doc.relativePath === activeDocumentPath.value)) {
    activeDocumentPath.value = openDocuments.value.find((doc) => !doc.missingOnDisk)?.relativePath ?? openDocuments.value[0]?.relativePath ?? "";
  }

  const selectedExistsInTree = workbench.value?.tree ? !!findTreeNodeByPath(workbench.value.tree, selectedNodePath.value) : false;
  const selectedExistsInTabs = openDocuments.value.some((doc) => doc.relativePath === selectedNodePath.value);
  if (selectedNodePath.value && !selectedExistsInTree && !selectedExistsInTabs) {
    selectedNodePath.value = activeDocumentPath.value;
  }
}

async function refreshWorkbench() {
  if (!currentWorkspacePath.value) return;
  await refreshWorkspaceStructureState();
}

async function refreshRequirementsDashboard() {
  if (!currentWorkspacePath.value) return;
  await loadRequirementsQuery(currentWorkspacePath.value);
}

function clearRequirementsFocus() {
  requirementsFocusedArtifactKinds.value = [];
  requirementsFocusTitle.value = "";
  if (requirementsSearchWasDrilldown.value) {
    requirementsActivitySearch.value = "";
    requirementsSearchWasDrilldown.value = false;
  }
}

function updateRequirementsSearchQuery(value: string) {
  requirementsActivitySearch.value = value;
  requirementsSearchWasDrilldown.value = false;
}

async function updateRequirementsPreset(value: string) {
  requirementsPreset.value = value.trim() || "all_gaps";
  clearRequirementsFocus();
  await refreshRequirementsDashboard();
}

async function updateRequirementsSavedFilter(value: string) {
  requirementsSavedFilterKey.value = value.trim();
  const selectedFilter = requirementsFilterPresets.value.find((preset) => preset.key === requirementsSavedFilterKey.value);
  if (selectedFilter?.defaultPreset) {
    requirementsPreset.value = selectedFilter.defaultPreset;
  }
  if (selectedFilter?.userScope) {
    requirementsUserScope.value = selectedFilter.userScope;
  }
  if (!requirementsSavedFilterKey.value) {
    requirementsPreset.value = requirementsPreset.value || "all_gaps";
    requirementsUserScope.value = requirementsUserScope.value || "all";
  }
  clearRequirementsFocus();
  await refreshRequirementsDashboard();
}

async function updateRequirementsUserScope(value: string) {
  requirementsUserScope.value = value.trim() || "all";
  clearRequirementsFocus();
  await refreshRequirementsDashboard();
}

async function drillIntoGapKind(gapKind: string) {
  requirementsPreset.value = gapKind.trim() || "all_gaps";
  clearRequirementsFocus();
  requirementsFocusTitle.value = `Focused review for ${formatGraphLabel(requirementsPreset.value)} gaps.`;
  await refreshRequirementsDashboard();
}

function drillIntoTraceMatrixRow(row: RequirementsTraceMatrixRow) {
  const focusedKinds = Array.from(new Set([...(row.sourceKinds ?? []), ...(row.targetKinds ?? [])])).filter(Boolean);
  requirementsFocusedArtifactKinds.value = focusedKinds;
  requirementsFocusTitle.value = `Focused review from trace matrix: ${row.label}`;
  const traceSearchTerms = [row.label, ...(row.relationshipKinds ?? []), ...(row.sourceKinds ?? []), ...(row.targetKinds ?? [])].filter(Boolean);
  requirementsActivitySearch.value = traceSearchTerms.join(" ");
  requirementsSearchWasDrilldown.value = true;
}

function openCreateDialog(nodeType: "folder" | "document", parentNode?: WorkspaceTreeNode) {
  createDialogType.value = nodeType;
  createDialogParent.value = parentNode?.relativePath ?? "";
  createDialogName.value = nodeType === "folder" ? "new-folder" : "new-document.md";
  createDialogOpen.value = true;
}

function closeCreateDialog() {
  createDialogOpen.value = false;
  createDialogName.value = "";
  createDialogParent.value = "";
}

function expectedCreatedPath() {
  const baseName =
    createDialogType.value === "document" && !createDialogName.value.toLowerCase().endsWith(".md")
      ? `${createDialogName.value}.md`
      : createDialogName.value;
  return [createDialogParent.value, baseName].filter(Boolean).join("/");
}

async function confirmCreateDialog() {
  if (!currentWorkspacePath.value || !createDialogName.value.trim()) return;
  busy.value = true;
  clearError();
  try {
    const payload: CreatePathRequest = {
      workspacePath: currentWorkspacePath.value,
      parentPath: createDialogParent.value,
      name: createDialogName.value.trim(),
      nodeType: createDialogType.value,
    };
    const result = await window.go?.main?.App?.CreatePath?.(payload);
    if (result) {
      workbench.value = result;
      expandedPaths.value = Array.from(new Set([...expandedPaths.value, createDialogParent.value].filter(Boolean)));
      persistExpandedPaths();
      const createdPath = expectedCreatedPath();
      await loadWorkspaceIndex(currentWorkspacePath.value);
      await refreshSourceControlState();
      closeCreateDialog();
      if (createDialogType.value === "document" && createdPath) {
        await openDocumentByPath(createdPath);
      }
    }
  } catch (err) {
    showError(`Create ${createDialogType.value}`, err);
  } finally {
    busy.value = false;
  }
}

async function renameNode(node: WorkspaceTreeNode) {
  if (!currentWorkspacePath.value) return;
  const nextName = window.prompt("Rename item", node.name);
  if (!nextName || nextName.trim() === node.name) return;
  busy.value = true;
  clearError();
  try {
    const result = await window.go?.main?.App?.RenamePath?.({
      workspacePath: currentWorkspacePath.value,
      relativePath: node.relativePath,
      newName: nextName.trim(),
    });
    if (result) {
      workbench.value = result;
      await loadWorkspaceIndex(currentWorkspacePath.value);
      await refreshSourceControlState();
      openDocuments.value = [];
      activeDocumentPath.value = "";
      selectedNodePath.value = "";
    }
  } catch (err) {
    showError("Rename item", err);
  } finally {
    busy.value = false;
  }
}

async function deleteNode(node: WorkspaceTreeNode) {
  if (!currentWorkspacePath.value) return;
  if (!window.confirm(`Delete "${node.name}"?`)) return;
  busy.value = true;
  clearError();
  try {
    const result = await window.go?.main?.App?.DeletePath?.({
      workspacePath: currentWorkspacePath.value,
      relativePath: node.relativePath,
    });
    if (result) {
      workbench.value = result;
      await loadWorkspaceIndex(currentWorkspacePath.value);
      await refreshSourceControlState();
      closeTab(node.relativePath);
      if (selectedNodePath.value === node.relativePath) {
        selectedNodePath.value = "";
      }
    }
  } catch (err) {
    showError("Delete item", err);
  } finally {
    busy.value = false;
  }
}

async function moveNode(payload: { sourceRelative: string; targetParentPath: string }) {
  if (!currentWorkspacePath.value) return;
  busy.value = true;
  clearError();
  try {
    const result = await window.go?.main?.App?.MovePath?.({
      workspacePath: currentWorkspacePath.value,
      sourceRelative: payload.sourceRelative,
      targetParentPath: payload.targetParentPath,
    });
    if (result) {
      workbench.value = result;
      await loadWorkspaceIndex(currentWorkspacePath.value);
      await refreshSourceControlState();
      openDocuments.value = [];
      activeDocumentPath.value = "";
      selectedNodePath.value = "";
      expandedPaths.value = Array.from(new Set([...expandedPaths.value, payload.targetParentPath].filter(Boolean)));
      persistExpandedPaths();
    }
  } catch (err) {
    showError("Move item", err);
  } finally {
    busy.value = false;
  }
}

async function runWorkspaceSearch() {
  if (!currentWorkspacePath.value) return;
  searchBusy.value = true;
  clearError();
  try {
    const hits = await window.go?.main?.App?.SearchWorkspace?.(currentWorkspacePath.value, searchQuery.value.trim());
    searchResults.value = hits ?? [];
  } catch (err) {
    showError("Search workspace", err);
  } finally {
    searchBusy.value = false;
  }
}

function fileExistsInWorktree(file: SourceControlFile | null) {
  if (!file) return false;
  return file.stagedStatus !== "D" && file.worktreeStatus !== "D";
}

async function reloadOpenDocumentFromDisk(relativePath: string) {
  if (!currentWorkspacePath.value) return;
  const doc = openDocuments.value.find((item) => item.relativePath === relativePath);
  if (!doc) return;

  const diskDoc = await window.go?.main?.App?.ReadDocument?.(currentWorkspacePath.value, relativePath);
  if (!diskDoc) return;

  doc.content = diskDoc.content;
  doc.savedContent = diskDoc.content;
  doc.draftContent = diskDoc.content;
  doc.isDirty = false;
  doc.missingOnDisk = false;
}

function dismissExternalConflict() {
  externalConflict.value = null;
}

async function reloadFromExternalConflict() {
  const conflict = externalConflict.value;
  if (!conflict) return;

  if (conflict.diskDeleted) {
    markDocumentMissing(conflict.relativePath);
  } else {
    const doc = openDocuments.value.find((item) => item.relativePath === conflict.relativePath);
    if (doc) {
      doc.content = conflict.diskContent;
      doc.savedContent = conflict.diskContent;
      doc.draftContent = conflict.diskContent;
      doc.isDirty = false;
      doc.missingOnDisk = false;
    }
  }

  externalConflict.value = null;
  await refreshWorkspaceStructureState();
}

function keepMineAfterExternalChange() {
  externalConflict.value = null;
}

async function handleWorkspaceFileChange(change: WorkspaceFileChange) {
  if (!currentWorkspacePath.value || change.workspacePath !== currentWorkspacePath.value) return;

  scheduleWorkspaceRefresh();

  if (change.isDirectory || !change.relativePath.toLowerCase().endsWith(".md")) {
    return;
  }

  const openDoc = openDocuments.value.find((item) => item.relativePath === change.relativePath);
  if (!openDoc) {
    return;
  }

  if (!change.exists) {
    if (openDoc.isDirty) {
      externalConflict.value = {
        relativePath: change.relativePath,
        diskContent: "",
        draftContent: openDoc.draftContent,
        diskDeleted: true,
      };
      return;
    }

    markDocumentMissing(change.relativePath);
    return;
  }

  try {
    const diskDoc = await window.go?.main?.App?.ReadDocument?.(currentWorkspacePath.value, change.relativePath);
    if (!diskDoc) return;
    openDoc.missingOnDisk = false;

    if (openDoc.isDirty) {
      if (diskDoc.content === openDoc.savedContent) {
        return;
      }
      externalConflict.value = {
        relativePath: change.relativePath,
        diskContent: diskDoc.content,
        draftContent: openDoc.draftContent,
        diskDeleted: false,
      };
      return;
    }

    if (diskDoc.content !== openDoc.savedContent) {
      await reloadOpenDocumentFromDisk(change.relativePath);
    }
  } catch {
    // Ignore transient reads during rename/write bursts; the refresh pass will reconcile.
  }
}

async function selectScmPath(file: SourceControlFile) {
  if (!currentWorkspacePath.value) return;
  scmSelectedPath.value = file.relativePath;
  activeBottomTab.value = "diff";
  scmBusy.value = true;
  clearError();
  try {
    const diff = await window.go?.main?.App?.GetSourceControlDiff?.(currentWorkspacePath.value, file.relativePath);
    scmDiff.value = diff ?? null;
    if (fileExistsInWorktree(file)) {
      await openDocumentByPath(file.relativePath);
    }
  } catch (err) {
    showError("Load diff", err);
  } finally {
    scmBusy.value = false;
  }
}

async function commitWorkspaceChanges() {
  if (!currentWorkspacePath.value) return;
  const message = scmCommitMessage.value.trim();
  if (!message) return;

  if (dirtyDocuments.value.length) {
    const proceed = window.confirm("There are unsaved editor changes. Commit only saved files?");
    if (!proceed) return;
  }

  scmBusy.value = true;
  clearError();
  try {
    const payload: CommitWorkspaceRequest = {
      workspacePath: currentWorkspacePath.value,
      message,
    };
    const result = await window.go?.main?.App?.CommitWorkspace?.(payload);
    scmState.value = result ?? null;
    scmCommitMessage.value = "";
    scmSelectedPath.value = "";
    scmDiff.value = null;
    activeBottomTab.value = "history";
  } catch (err) {
    showError("Commit workspace", err);
  } finally {
    scmBusy.value = false;
  }
}

async function restoreScmPath(file: SourceControlFile) {
  if (!currentWorkspacePath.value) return;
  const confirmed = window.confirm(`Restore "${file.relativePath}" to the last saved Git state?`);
  if (!confirmed) return;

  scmBusy.value = true;
  clearError();
  try {
    const payload: RestorePathRequest = {
      workspacePath: currentWorkspacePath.value,
      relativePath: file.relativePath,
    };
    const result = await window.go?.main?.App?.RestorePath?.(payload);
    scmState.value = result ?? null;
    scmDiff.value = null;
    if (scmSelectedPath.value === file.relativePath) {
      scmSelectedPath.value = "";
    }
    const nextWorkbench = await window.go?.main?.App?.GetWorkbenchState?.(currentWorkspacePath.value);
    if (nextWorkbench) {
      workbench.value = nextWorkbench;
    }
    await loadWorkspaceIndex(currentWorkspacePath.value);
  } catch (err) {
    showError("Restore path", err);
  } finally {
    scmBusy.value = false;
  }
}

function openCommandPalette(initial = "") {
  commandQuery.value = initial;
  commandPaletteOpen.value = true;
  quickOpenOpen.value = false;
  closeMenus();
}

function closeCommandPalette() {
  commandPaletteOpen.value = false;
  commandQuery.value = "";
}

const commandActions = computed<CommandAction[]>(() => [
  {
    id: "save",
    label: "Save Active Document",
    hint: "Ctrl+S",
    run: () => saveActiveDocument(),
  },
  {
    id: "new-doc",
    label: "Create New Document",
    hint: "Explorer",
    run: () => openCreateDialog("document", workbench.value?.tree ?? undefined),
  },
  {
    id: "new-folder",
    label: "Create New Folder",
    hint: "Explorer",
    run: () => openCreateDialog("folder", workbench.value?.tree ?? undefined),
  },
  {
    id: "quick-open",
    label: "Quick Open File",
    hint: "Ctrl+P",
    run: () => openQuickOpen(),
  },
  {
    id: "toggle-preview",
    label: showDockedPreview.value || previewDetached.value ? "Hide Preview" : "Show Preview",
    hint: "Layout",
    run: () => togglePreviewDock(),
  },
  {
    id: "refresh",
    label: "Refresh Workspace",
    hint: "F5",
    run: () => refreshWorkbench(),
  },
  {
    id: "source-control",
    label: "Refresh Source Control",
    hint: "SCM",
    run: () => refreshSourceControlState(),
  },
  {
    id: "export-page-pdf",
    label: "Export Current Page To PDF",
    hint: "PDF",
    run: () => exportPdf(false),
  },
  {
    id: "export-page-children-pdf",
    label: "Export Page And Child Pages To PDF",
    hint: "PDF Bundle",
    run: () => exportPdf(true),
  },
  {
    id: "theme",
    label: activeTheme.value === "dark" ? "Switch To Light Theme" : "Switch To Dark Theme",
    hint: "Appearance",
    run: () => applyTheme(activeTheme.value === "dark" ? "light" : "dark"),
  },
  {
    id: "open-workspace",
    label: "Open Workspace",
    hint: "Workspace",
    run: () => openWorkspacePicker(),
  },
  {
    id: "close-workspace",
    label: "Close Workspace",
    hint: "Workspace",
    run: () => closeWorkspace(),
  },
]);

const filteredCommands = computed(() => {
  const q = commandQuery.value.trim().toLowerCase();
  if (!q) return commandActions.value;
  return commandActions.value.filter((item) => item.label.toLowerCase().includes(q) || item.hint.toLowerCase().includes(q));
});

function closeActiveTab() {
  if (activeDocumentPath.value) {
    closeTab(activeDocumentPath.value);
  }
}

const menuGroups = computed<MenuGroup[]>(() => [
  {
    label: "File",
    items: [
      makeAction("file-new", "New File", () => openCreateDialog("document", workbench.value?.tree ?? undefined), "Ctrl+N", !isWorkbenchOpen.value),
      makeAction("file-new-folder", "New Folder", () => openCreateDialog("folder", workbench.value?.tree ?? undefined), "", !isWorkbenchOpen.value),
      makeAction("file-open-workspace", "Open Workspace...", () => openWorkspacePicker()),
      makeAction("file-save", "Save", () => saveActiveDocument(), "Ctrl+S", !activeDocument.value),
      makeAction("file-export", "Export PDF...", () => exportPdf(false), "", !activeDocument.value || exportBusy.value),
      makeAction(
        "file-export-children",
        "Export PDF + Children...",
        () => exportPdf(true),
        "",
        !activeDocument.value || exportBusy.value,
      ),
      makeAction("file-close-workspace", "Close Workspace", () => closeWorkspace(), "", !isWorkbenchOpen.value),
    ],
  },
  {
    label: "Edit",
    items: [
      makeAction("edit-undo", "Undo", () => runEditorEditAction("undo"), "Ctrl+Z", !activeDocument.value),
      makeAction("edit-redo", "Redo", () => runEditorEditAction("redo"), "Ctrl+Y", !activeDocument.value),
      makeAction("edit-cut", "Cut", () => runEditorEditAction("cut"), "Ctrl+X", !activeDocument.value),
      makeAction("edit-copy", "Copy", () => runEditorEditAction("copy"), "Ctrl+C", !activeDocument.value),
      makeAction("edit-paste", "Paste", () => runEditorEditAction("paste"), "Ctrl+V", !activeDocument.value),
      makeAction("edit-select-all", "Select All", () => runEditorEditAction("selectAll"), "Ctrl+A", !activeDocument.value),
      makeAction("edit-find", "Find", () => runEditorEditAction("find"), "Ctrl+F", !activeDocument.value),
    ],
  },
  {
    label: "View",
    items: [
      makeAction("view-preview", showDockedPreview.value || previewDetached.value ? "Hide Preview" : "Show Preview", () => togglePreviewDock(), "Ctrl+Shift+V"),
      makeAction("view-explorer", "Show Explorer", () => void setActiveView("explorer")),
      makeAction("view-search", "Show Search", () => void setActiveView("search")),
      makeAction("view-source-control", "Show Source Control", () => void setActiveView("source-control")),
      makeAction("view-requirements", "Show Requirements", () => void setActiveView("requirements")),
      makeAction("view-undock-preview", previewDetached.value ? "Restore Preview To Dock" : "Undock Preview", () => {
        if (previewDetached.value) dockPreview();
        else undockPreview();
      }),
    ],
  },
  {
    label: "Go",
    items: [
      makeAction("go-explorer", "Go To Explorer", () => void setActiveView("explorer")),
      makeAction("go-search", "Go To Search", () => void setActiveView("search")),
      makeAction("go-source-control", "Go To Source Control", () => void setActiveView("source-control")),
      makeAction("go-requirements", "Go To Requirements", () => void setActiveView("requirements")),
      makeAction("go-next-tab", "Next Tab", () => cycleTabs(1), "Ctrl+Tab", openDocuments.value.length < 2),
      makeAction("go-prev-tab", "Previous Tab", () => cycleTabs(-1), "Ctrl+Shift+Tab", openDocuments.value.length < 2),
    ],
  },
]);

function runMenuAction(action: MenuAction) {
  closeMenus();
  hideContextMenu();
  void action.run();
}

function handleExplorerContextMenu(payload: { node: WorkspaceTreeNode; x: number; y: number }) {
  const node = payload.node;
  const isFolderLike = node.nodeType === "folder" || node.nodeType === "workspace";
  const isDocument = node.nodeType === "document";
  const isRequirementFile = isDocument && isRequirementBearingPath(node.relativePath);
  const items = [
    makeAction("explorer-open", node.nodeType === "document" ? "Open" : "Reveal", () => {
      if (node.nodeType === "document") {
        void selectNode(node);
      } else {
        toggleExpanded(node.relativePath);
      }
    }),
    makeAction("explorer-open-preview", "Open Preview", () => openPreviewForPath(node.relativePath), "", !isDocument),
    makeAction(
      "explorer-open-requirements",
      "Open In Requirements View",
      () => openRequirementViewForPath(node.relativePath),
      "",
      !isRequirementFile,
    ),
    makeAction("explorer-new-file", "New File", () => openCreateDialog("document", node), "", !isFolderLike),
    makeAction("explorer-new-folder", "New Folder", () => openCreateDialog("folder", node), "", !isFolderLike),
    makeAction("explorer-rename", "Rename", () => renameNode(node), "", node.nodeType === "workspace"),
    makeAction("explorer-delete", "Delete", () => deleteNode(node), "", node.nodeType === "workspace"),
    makeAction("explorer-refresh", "Refresh Here", () => refreshWorkbench(), "", !isFolderLike),
  ];
  showContextMenu(node.name, payload.x, payload.y, items);
}

function handleTabContextMenu(doc: OpenDocument, event: MouseEvent) {
  showContextMenu(doc.name, event.clientX, event.clientY, [
    makeAction("tab-save", "Save", () => saveActiveDocument(), "Ctrl+S", !doc.isDirty),
    makeAction("tab-close", "Close", () => closeTab(doc.relativePath), "Ctrl+W"),
    makeAction(
      "tab-close-others",
      "Close Others",
      () => {
        openDocuments.value = openDocuments.value.filter((item) => item.relativePath === doc.relativePath);
        focusTab(doc.relativePath);
      },
      "",
      openDocuments.value.length < 2,
    ),
  ]);
}

function handlePreviewContextMenu(event: MouseEvent) {
  showContextMenu("Preview", event.clientX, event.clientY, [
    makeAction("preview-toggle", showDockedPreview.value || previewDetached.value ? "Hide Preview" : "Show Preview", () => togglePreviewDock()),
    makeAction("preview-undock", previewDetached.value ? "Restore Preview To Dock" : "Undock Preview", () => {
      if (previewDetached.value) dockPreview();
      else undockPreview();
    }),
    makeAction("preview-export", "Export PDF", () => exportPdf(false), "", !activeDocument.value),
  ]);
}

function handleRightPaneHeaderContextMenu(event: MouseEvent, pane: "preview" | "requirements") {
  if (pane === "requirements") {
    showContextMenu("Correction", event.clientX, event.clientY, [
      makeAction("requirements-pane-undock", "Undock", () => undockRequirementsPane(), "", requirementsPaneDetached.value),
      makeAction("requirements-pane-dock", "Dock", () => dockRequirementsPane(), "", !requirementsPaneDetached.value),
    ]);
    return;
  }

  showContextMenu("Preview", event.clientX, event.clientY, [
    makeAction("preview-pane-undock", "Undock", () => undockPreview(), "", previewDetached.value),
    makeAction("preview-pane-dock", "Dock", () => dockPreview(), "", !previewDetached.value),
    makeAction("preview-pane-export", "Export PDF", () => exportPdf(false), "", !activeDocument.value),
  ]);
}

function handleWelcomeRecentContextMenu(workspace: WorkspaceSummary, event: MouseEvent) {
  showContextMenu(workspace.name, event.clientX, event.clientY, [
    makeAction("welcome-open", "Open Workspace", () => useRecent(workspace)),
    makeAction("welcome-browse", "Browse For Another Workspace", () => openWorkspacePicker()),
  ]);
}

function handleRootContextMenu(event: MouseEvent) {
  const target = event.target as HTMLElement | null;
  if (!target) return;
  if (
    target.closest(".tree-node__row") ||
    target.closest(".sidebar-tree__row") ||
    target.closest(".ide-tab") ||
    target.closest(".ide-pane-header") ||
    target.closest(".preview-surface") ||
    target.closest(".welcome-recent-item")
  ) {
    return;
  }
  if (target.closest(".monaco-editor-root") || target.closest(".monaco-editor")) {
    showContextMenu("Editor", event.clientX, event.clientY, [
      makeAction("editor-cut", "Cut", () => runEditorEditAction("cut"), "", !activeDocument.value),
      makeAction("editor-copy", "Copy", () => runEditorEditAction("copy"), "", !activeDocument.value),
      makeAction("editor-paste", "Paste", () => runEditorEditAction("paste"), "", !activeDocument.value),
      makeAction("editor-find", "Find", () => runEditorEditAction("find"), "Ctrl+F", !activeDocument.value),
    ]);
    return;
  }
  if (target.closest("input, textarea")) {
    showContextMenu("Input", event.clientX, event.clientY, [
      makeAction("input-cut", "Cut", () => {
        document.execCommand("cut");
      }),
      makeAction("input-copy", "Copy", () => {
        document.execCommand("copy");
      }),
      makeAction("input-paste", "Paste", () => {
        document.execCommand("paste");
      }),
      makeAction("input-select-all", "Select All", () => {
        document.execCommand("selectAll");
      }),
    ]);
    return;
  }

  showContextMenu("Workbench", event.clientX, event.clientY, [
    makeAction("root-palette", "Command Palette", () => openCommandPalette(), "Ctrl+Shift+P"),
    makeAction("root-quick-open", "Quick Open", () => openQuickOpen(), "Ctrl+P", !isWorkbenchOpen.value),
    makeAction("root-preview", showDockedPreview.value || previewDetached.value ? "Hide Preview" : "Show Preview", () => togglePreviewDock()),
  ]);
}

async function runCommand(action: CommandAction) {
  closeCommandPalette();
  await action.run();
}

function runFirstCommand() {
  const selected = filteredCommands.value[commandPaletteSelectedIndex.value] ?? filteredCommands.value[0];
  if (selected) {
    void runCommand(selected);
  }
}

function moveCommandSelection(direction: 1 | -1) {
  const items = filteredCommands.value;
  if (!items.length) return;
  commandPaletteSelectedIndex.value = (commandPaletteSelectedIndex.value + direction + items.length) % items.length;
}

function startResize(kind: "sidebar" | "preview", event: MouseEvent) {
  const startX = event.clientX;
  const startSidebar = sidebarWidth.value;
  const startPreview = previewWidth.value;
  const onMove = (moveEvent: MouseEvent) => {
    const totalWidth = window.innerWidth;
    const sidebarMax = Math.max(320, totalWidth - (showDockedPreview.value ? previewWidth.value : 0) - 360);
    const previewMax = Math.max(380, totalWidth - sidebarWidth.value - 320);
    if (kind === "sidebar") {
      sidebarWidth.value = Math.min(sidebarMax, Math.max(220, startSidebar + (moveEvent.clientX - startX)));
    } else {
      previewWidth.value = Math.min(previewMax, Math.max(280, startPreview - (moveEvent.clientX - startX)));
    }
  };
  const onUp = () => {
    window.removeEventListener("mousemove", onMove);
    window.removeEventListener("mouseup", onUp);
    persistLayout();
  };
  window.addEventListener("mousemove", onMove);
  window.addEventListener("mouseup", onUp);
}

function handleKeydown(event: KeyboardEvent) {
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
    event.preventDefault();
    void saveActiveDocument();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "p" && !event.shiftKey) {
    event.preventDefault();
    openQuickOpen();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.shiftKey && event.key.toLowerCase() === "p") {
    event.preventDefault();
    openCommandPalette();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.shiftKey && event.key.toLowerCase() === "v") {
    event.preventDefault();
    togglePreviewDock();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "f") {
    event.preventDefault();
    runEditorEditAction("find");
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "w") {
    event.preventDefault();
    closeActiveTab();
    return;
  }
  if ((event.ctrlKey || event.metaKey) && event.key === "Tab") {
    event.preventDefault();
    cycleTabs(event.shiftKey ? -1 : 1);
    return;
  }
  if (event.key === "Escape") {
    closeCommandPalette();
    closeQuickOpen();
    closeCreateDialog();
    closeMenus();
    hideContextMenu();
  }
}

function handleGlobalMouseDown(event: MouseEvent) {
  const target = event.target as HTMLElement | null;
  if (!target?.closest(".ide-titlebar__left")) {
    closeMenus();
  }
  if (!target?.closest(".context-menu")) {
    hideContextMenu();
  }
}

watch(activeDocumentPath, () => {
  activeOutlineLine.value = 0;
  collapsedOutlineIds.value = [];
});

watch(commandQuery, () => {
  commandPaletteSelectedIndex.value = 0;
});

watch(quickOpenQuery, () => {
  quickOpenSelectedIndex.value = 0;
});

watch(
  () => filteredCommands.value.length,
  (length) => {
    if (!length) {
      commandPaletteSelectedIndex.value = 0;
      return;
    }
    if (commandPaletteSelectedIndex.value >= length) {
      commandPaletteSelectedIndex.value = length - 1;
    }
  },
);

watch(
  () => filteredQuickOpenItems.value.length,
  (length) => {
    if (!length) {
      quickOpenSelectedIndex.value = 0;
      return;
    }
    if (quickOpenSelectedIndex.value >= length) {
      quickOpenSelectedIndex.value = length - 1;
    }
  },
);

watch(
  () => outlineBranchIds.value,
  (ids) => {
    const valid = new Set(ids);
    collapsedOutlineIds.value = collapsedOutlineIds.value.filter((id) => valid.has(id));
  },
  { deep: true },
);

watch(
  () => workbench.value?.modelTree,
  (tree) => {
    if (!tree?.children?.length) {
      collapsedModelIds.value = [];
      return;
    }

    const validIds = new Set<string>();
    const collect = (node: WorkspaceTreeNode) => {
      if (node.children?.length) {
        validIds.add(node.relativePath);
        node.children.forEach(collect);
      }
    };
    tree.children.forEach(collect);
    collapsedModelIds.value = collapsedModelIds.value.filter((id) => validIds.has(id));
  },
  { deep: true },
);

watch(commandPaletteOpen, async (isOpen) => {
  if (!isOpen) return;
  commandPaletteSelectedIndex.value = 0;
  await nextTick();
  commandPaletteInputRef.value?.focus();
  commandPaletteInputRef.value?.select();
});

watch(quickOpenOpen, async (isOpen) => {
  if (!isOpen) return;
  quickOpenSelectedIndex.value = 0;
  await nextTick();
  quickOpenInputRef.value?.focus();
  quickOpenInputRef.value?.select();
});

watch([previewHtml, activeTheme, activeDocumentPath, previewDetached], () => {
  renderDetachedPreview();
});

watch([selectedRequirementArtifact, graphValidationSummary, requirementsGapRows, activeTheme, requirementsPaneDetached], () => {
  renderDetachedRequirementsPane();
});

watch(requirementsGapRows, (rows) => {
  const selectedExists = rows.some((row) => row.artifact?.publicId === selectedRequirementPublicId.value);
  if (!selectedExists) {
    selectedRequirementPublicId.value = rows[0]?.artifact?.publicId ?? "";
  }
});

onMounted(() => {
  restoreTheme();
  window.addEventListener("keydown", handleKeydown);
  window.addEventListener("mousedown", handleGlobalMouseDown);
  disposeWorkspaceWatcherListener = EventsOn("workspace:file-changed", (payload: WorkspaceFileChange) => {
    void handleWorkspaceFileChange(payload);
  });
  void loadStartupState();
});

onBeforeUnmount(() => {
  window.removeEventListener("keydown", handleKeydown);
  window.removeEventListener("mousedown", handleGlobalMouseDown);
  if (workspaceRefreshTimer) {
    window.clearTimeout(workspaceRefreshTimer);
    workspaceRefreshTimer = 0;
  }
  if (disposeWorkspaceWatcherListener) {
    disposeWorkspaceWatcherListener();
    disposeWorkspaceWatcherListener = null;
  }
  dismissToast();
  dockPreview();
  dockRequirementsPane();
  void stopWorkspaceWatch();
});
</script>

<template>
  <main class="shell" @contextmenu.prevent="handleRootContextMenu">
    <aside class="activity-bar">
      <div class="activity-bar__brand">SC</div>
      <button
        v-for="view in activityItems"
        :key="view.key"
        class="activity-button"
        :class="{ 'activity-button--active': activeView === view.key }"
        type="button"
        :title="view.label"
        @click="setActiveView(view.key)"
      >
        <AppIcon :name="view.icon" :size="18" />
      </button>
      <div class="activity-bar__spacer"></div>
      <button class="activity-button" type="button" title="Theme" @click="applyTheme(activeTheme === 'dark' ? 'light' : 'dark')">
        <AppIcon name="theme" :size="18" />
      </button>
    </aside>

    <template v-if="!isWorkbenchOpen">
      <section class="welcome-shell">
        <div class="welcome-tabbar">
          <button class="welcome-tab welcome-tab--active" type="button">
            <AppIcon name="file" :size="16" />
            <span>Welcome</span>
          </button>
        </div>

        <div class="welcome">
          <div class="welcome-page">
            <section class="welcome-column welcome-column--start">
              <header class="welcome-heading">
                <h1>SafeCore Desktop</h1>
                <p>Editing evolved</p>
              </header>

              <div class="welcome-section">
                <h2>Start</h2>
                <div class="welcome-links">
                  <button class="welcome-link" type="button" :disabled="busy" @click="startWelcomeNewFile">
                    <AppIcon name="new-file" :size="16" />
                    <span>New File...</span>
                  </button>
                  <button class="welcome-link" type="button" :disabled="busy" @click="openWorkspacePicker">
                    <AppIcon name="file" :size="16" />
                    <span>Open File...</span>
                  </button>
                  <button class="welcome-link" type="button" :disabled="busy" @click="openWorkspacePicker">
                    <AppIcon name="open" :size="16" />
                    <span>Open Folder...</span>
                  </button>
                  <button class="welcome-link" type="button" :disabled="busy" @click="openWorkspacePicker">
                    <AppIcon name="source-control" :size="16" />
                    <span>Clone Git Repository...</span>
                  </button>
                </div>
              </div>

              <div class="welcome-section">
                <div class="welcome-section__head">
                  <h2>Recent</h2>
                  <button class="welcome-inline-button" type="button" :disabled="busy" @click="openWorkspacePicker">Browse</button>
                </div>
                <div v-if="startup?.recentWorkspaces?.length" class="welcome-recent-list">
                  <button
                    v-for="workspace in startup.recentWorkspaces"
                    :key="workspace.path"
                    class="welcome-recent-item"
                    type="button"
                    @click="useRecent(workspace)"
                    @contextmenu.prevent="handleWelcomeRecentContextMenu(workspace, $event)"
                  >
                    <strong>{{ workspace.name }}</strong>
                    <span>{{ workspace.path }}</span>
                  </button>
                </div>
                <p v-else class="muted">You have no recent folders, open a folder to start.</p>
              </div>

              <div class="welcome-section">
                <h2>Create Workspace Root</h2>
                <form class="form" @submit.prevent="createWorkspace">
                  <label class="field">
                    <span class="field__label">Workspace Name</span>
                    <input v-model="createForm.name" class="input" placeholder="Example: Platform Knowledge Base" />
                  </label>
                  <label class="field">
                    <span class="field__label">Root Path</span>
                    <input v-model="createForm.path" class="input" placeholder="D:\Docs\SafeCore\KnowledgeBase" required />
                  </label>
                  <p v-if="createWorkspaceValidationMessage" class="alert form__hint">{{ createWorkspaceValidationMessage }}</p>
                  <div class="form__actions">
                    <button class="button button--primary" type="submit" :disabled="busy || !!createWorkspaceValidationMessage">
                      Create Workspace Root
                    </button>
                  </div>
                </form>
              </div>
            </section>

            <section class="welcome-column welcome-column--walkthroughs">
              <div class="welcome-section">
                <h2>Walkthroughs</h2>
                <div class="walkthrough-list">
                  <article class="walkthrough-card walkthrough-card--active">
                    <div>
                      <strong>Get Started with SafeCore</strong>
                      <p>Open a workspace, edit markdown with Monaco, and keep preview and history aligned.</p>
                    </div>
                  </article>
                  <article class="walkthrough-card">
                    <div>
                      <strong>Understand Traceability</strong>
                      <p>Use the Search view to inspect requirements, references, and broken links across the workspace.</p>
                    </div>
                  </article>
                  <article class="walkthrough-card">
                    <div>
                      <strong>Use Source Control</strong>
                      <p>Save files first, then review Git changes, diffs, and manual commits from the SCM activity view.</p>
                    </div>
                  </article>
                  <article class="walkthrough-card">
                    <div>
                      <strong>Export for Review</strong>
                      <p>Export the active page or a page plus child pages to PDF without leaving the workbench.</p>
                    </div>
                  </article>
                  <article class="walkthrough-card">
                    <div>
                      <strong>Release Readiness</strong>
                      <p>Current phase: {{ startup?.status.phase ?? "Phase 11" }}. Theme and workspace settings persist locally per desktop user.</p>
                    </div>
                  </article>
                </div>
              </div>

              <div class="welcome-section">
                <h2>First-Launch Theme</h2>
                <div class="theme-grid">
                  <button
                    v-for="option in startup?.themeOptions ?? []"
                    :key="option.key"
                    class="theme-card"
                    :class="{ 'theme-card--active': activeTheme === option.key }"
                    type="button"
                    @click="applyTheme(option.key)"
                  >
                    <strong>{{ option.label }}</strong>
                    <span>{{ option.description }}</span>
                  </button>
                </div>
              </div>

              <div class="welcome-section">
                <h2>Current Exit Criteria</h2>
                <ul class="goals">
                  <li v-for="goal in phaseGoals" :key="goal">{{ goal }}</li>
                </ul>
              </div>
            </section>
          </div>
        </div>
        <div v-if="error" class="status-alert">
          <span class="alert">{{ error }}</span>
          <button class="status-alert__dismiss" type="button" @click="clearError">Dismiss</button>
        </div>
      </section>
    </template>

    <template v-else>
      <section class="workbench workbench--ide">
        <header class="ide-titlebar">
          <div class="ide-titlebar__left">
            <div class="ide-titlebar__logo">SC</div>
            <nav class="ide-menus">
              <div
                v-for="item in menuItems"
                :key="item"
                class="ide-menu"
                @mouseenter="switchMenuOnHover(item)"
              >
                <button class="ide-menu-button" type="button" :class="{ 'ide-menu-button--active': activeMenu === item }" @click.stop="toggleMenu(item)">
                  {{ item }}
                </button>
                <div v-if="activeMenu === item" class="ide-menu__dropdown">
                  <button
                    v-for="action in menuGroups.find((group) => group.label === item)?.items ?? []"
                    :key="action.id"
                    class="ide-menu__item"
                    type="button"
                    :disabled="action.disabled"
                    @click.stop="runMenuAction(action)"
                  >
                    <span>{{ action.label }}</span>
                    <span class="ide-menu__hint">{{ action.hint }}</span>
                  </button>
                </div>
              </div>
            </nav>
          </div>
          <div class="ide-titlebar__center">
            <span class="ide-title">{{ workbench?.workspace.name }}</span>
            <div class="ide-command">
              <span class="ide-command__icon"><AppIcon name="palette" :size="14" /></span>
              <input
                v-model="commandQuery"
                class="ide-command__input"
                placeholder="Search files, symbols, and commands"
                @focus="openCommandPalette(commandQuery)"
                @input="commandPaletteOpen = true"
                @keydown.enter.prevent="runFirstCommand"
              />
            </div>
          </div>
          <div class="ide-titlebar__right">
            <button class="ide-icon-button" type="button" title="Quick Open" @click="openQuickOpen()">
              <AppIcon name="open" :size="16" />
            </button>
            <button class="ide-icon-button" type="button" title="Command Palette" @click="openCommandPalette()">
              <AppIcon name="palette" :size="16" />
            </button>
            <button
              class="ide-icon-button"
              type="button"
              :title="
                activeView === 'requirements'
                  ? requirementsPaneDetached
                    ? 'Restore Correction Pane To Dock'
                    : 'Undock Correction Pane'
                  : previewDetached
                    ? 'Restore Preview To Dock'
                    : 'Undock Preview'
              "
              @click="
                activeView === 'requirements'
                  ? requirementsPaneDetached
                    ? dockRequirementsPane()
                    : undockRequirementsPane()
                  : previewDetached
                    ? dockPreview()
                    : undockPreview()
              "
            >
              <AppIcon :name="activeView === 'requirements' ? (requirementsPaneDetached ? 'panel-right' : 'panel') : previewDetached ? 'panel-right' : 'panel'" :size="16" />
            </button>
          </div>
        </header>

        <div class="ide-body" :style="{ gridTemplateColumns: `${sidebarWidth}px 4px minmax(0, 1fr)` }">
          <aside class="ide-sidebar">
            <div class="ide-sidebar__header">
              <span class="ide-sidebar__title">{{ activeSidebarTitle.toUpperCase() }}</span>
            </div>

            <template v-if="activeView === 'explorer'">
              <div class="explorer-sidebar">
                <section
                  class="explorer-pane"
                  :class="{ 'explorer-pane--active': activeExplorerSection === 'explorer' }"
                  @mouseenter="activeExplorerSection = 'explorer'"
                  @focusin="activeExplorerSection = 'explorer'"
                >
                  <header class="explorer-pane__header">
                    <button class="explorer-pane__toggle" type="button" @click="toggleExplorerSection('explorer')">
                      <AppIcon :name="explorerSections.explorer.collapsed ? 'chevron-right' : 'chevron-down'" :size="14" />
                      <span>Explorer</span>
                    </button>
                    <div class="explorer-pane__actions">
                      <button
                        class="ide-icon-button ide-icon-button--small"
                        type="button"
                        title="New file"
                        :disabled="!explorerActionTarget"
                        @click="explorerActionTarget && openCreateDialog('document', explorerActionTarget)"
                      >
                        <AppIcon name="new-file" :size="14" />
                      </button>
                      <button
                        class="ide-icon-button ide-icon-button--small"
                        type="button"
                        title="New folder"
                        :disabled="!explorerActionTarget"
                        @click="explorerActionTarget && openCreateDialog('folder', explorerActionTarget)"
                      >
                        <AppIcon name="new-folder" :size="14" />
                      </button>
                      <button class="ide-icon-button ide-icon-button--small" type="button" title="Refresh" @click="refreshWorkbench">
                        <AppIcon name="refresh" :size="14" />
                      </button>
                    </div>
                  </header>
                  <div
                    v-if="!explorerSections.explorer.collapsed"
                    class="explorer-pane__body"
                    :class="{ 'explorer-pane__body--flex': flexibleExplorerSection === 'explorer' }"
                    :style="explorerSectionBodyStyle('explorer')"
                  >
                    <div class="tree tree--ide">
                      <ExplorerTreeNode
                        v-if="workbench?.tree"
                        :node="workbench.tree"
                        :expanded-paths="expandedPaths"
                        :selected-path="selectedNodePath"
                        @toggle="toggleExpanded"
                        @select="selectNode"
                        @create-folder="(node) => openCreateDialog('folder', node)"
                        @create-doc="(node) => openCreateDialog('document', node)"
                        @rename="renameNode"
                        @delete="deleteNode"
                        @move="moveNode"
                        @contextmenu="handleExplorerContextMenu"
                      />
                    </div>
                  </div>
                </section>

                <div
                  v-if="!explorerSections.explorer.collapsed && !explorerSections.outline.collapsed"
                  class="ide-splitter ide-splitter--horizontal"
                  @mousedown="startExplorerSectionResize('explorer', 'outline', $event)"
                ></div>

                <section
                  class="explorer-pane"
                  :class="{ 'explorer-pane--active': activeExplorerSection === 'outline' }"
                  @mouseenter="activeExplorerSection = 'outline'"
                  @focusin="activeExplorerSection = 'outline'"
                >
                  <header class="explorer-pane__header">
                    <button class="explorer-pane__toggle" type="button" @click="toggleExplorerSection('outline')">
                      <AppIcon :name="explorerSections.outline.collapsed ? 'chevron-right' : 'chevron-down'" :size="14" />
                      <span>Outline</span>
                    </button>
                    <div class="explorer-pane__actions">
                      <button
                        v-if="outlineBranchIds.length"
                        class="ide-icon-button ide-icon-button--small"
                        type="button"
                        :title="outlineAllExpanded ? 'Collapse Outline' : 'Expand Outline'"
                        @click="toggleOutlineBranches"
                      >
                        <AppIcon :name="outlineAllExpanded ? 'chevron-down' : 'chevron-right'" :size="14" />
                      </button>
                    </div>
                  </header>
                  <div
                    v-if="!explorerSections.outline.collapsed"
                    class="explorer-pane__body"
                    :class="{ 'explorer-pane__body--flex': flexibleExplorerSection === 'outline' }"
                    :style="explorerSectionBodyStyle('outline')"
                  >
                    <div v-if="outlineVisibleItems.length" class="sidebar-tree">
                      <div
                        v-for="item in outlineVisibleItems"
                        :key="item.id"
                        class="sidebar-tree__row sidebar-tree__row--outline"
                        :class="{ 'sidebar-tree__row--selected': activeOutlineLine === item.line }"
                        :style="{ paddingLeft: `${8 + item.depth * 14}px` }"
                      >
                        <button
                          class="sidebar-tree__toggle"
                          :class="{ 'sidebar-tree__toggle--empty': !item.expandable }"
                          type="button"
                          :disabled="!item.expandable"
                          @click.stop="item.expandable && toggleOutlineNode(item.id)"
                        >
                          <AppIcon v-if="item.expandable" :name="item.expanded ? 'chevron-down' : 'chevron-right'" :size="14" />
                        </button>
                        <button class="sidebar-tree__label" type="button" @click="jumpToOutlineItem(item)">
                          <AppIcon class="tree-node__icon" name="file" :size="13" />
                          <span>{{ item.label }}</span>
                        </button>
                        <span class="sidebar-tree__meta">H{{ item.level }}</span>
                      </div>
                    </div>
                    <div v-else class="ide-placeholder ide-placeholder--sidebar">
                      <p>{{ activeDocument ? "No headings in the current document." : "Select a document to see its outline." }}</p>
                      <p class="muted">Markdown headings from `#` to `######` appear here for fast chapter navigation.</p>
                    </div>
                  </div>
                </section>

                <div
                  v-if="!explorerSections.outline.collapsed && !explorerSections.model.collapsed"
                  class="ide-splitter ide-splitter--horizontal"
                  @mousedown="startExplorerSectionResize('outline', 'model', $event)"
                ></div>

                <section
                  class="explorer-pane explorer-pane--bottom"
                  :class="{ 'explorer-pane--active': activeExplorerSection === 'model' }"
                  @mouseenter="activeExplorerSection = 'model'"
                  @focusin="activeExplorerSection = 'model'"
                >
                  <header class="explorer-pane__header">
                    <button class="explorer-pane__toggle" type="button" @click="toggleExplorerSection('model')">
                      <AppIcon :name="explorerSections.model.collapsed ? 'chevron-right' : 'chevron-down'" :size="14" />
                      <span>Model</span>
                    </button>
                    <div class="explorer-pane__actions">
                      <button class="ide-icon-button ide-icon-button--small" type="button" title="Refresh" @click="refreshWorkbench">
                        <AppIcon name="refresh" :size="14" />
                      </button>
                    </div>
                  </header>
                  <div
                    v-if="!explorerSections.model.collapsed"
                    class="explorer-pane__body"
                    :class="{ 'explorer-pane__body--flex': flexibleExplorerSection === 'model' }"
                    :style="explorerSectionBodyStyle('model')"
                  >
                    <div class="model-pane">
                      <section class="extension-card">
                        <div class="graph-card__header">
                          <strong>Workspace Model Files</strong>
                          <span class="muted">{{ hasModelItems ? `${modelVisibleItems.length} indexed item(s)` : "No indexed model files" }}</span>
                        </div>
                        <div v-if="hasModelItems" class="sidebar-tree">
                          <div
                            v-for="item in modelVisibleItems"
                            :key="item.id"
                            class="sidebar-tree__row"
                            :class="{ 'sidebar-tree__row--selected': !item.expandable && selectedNodePath === item.relativePath }"
                            :style="{ paddingLeft: `${8 + item.depth * 14}px` }"
                          >
                            <button
                              class="sidebar-tree__toggle"
                              :class="{ 'sidebar-tree__toggle--empty': !item.expandable }"
                              type="button"
                              :disabled="!item.expandable"
                              @click.stop="item.expandable && toggleModelNode(item.id)"
                            >
                              <AppIcon v-if="item.expandable" :name="item.expanded ? 'chevron-down' : 'chevron-right'" :size="14" />
                            </button>
                            <button class="sidebar-tree__label" type="button" :title="item.relativePath" @click="activateModelItem(item)">
                              <AppIcon class="tree-node__icon" :name="item.expandable ? 'folder' : 'file'" :size="14" />
                              <span>{{ item.label }}</span>
                            </button>
                          </div>
                        </div>
                        <p v-else class="muted">Add shared reference docs, images, or markdown config files under folders like `model`, `shared`, `refs`, or `config`.</p>
                      </section>
                    </div>
                  </div>
                </section>

              </div>
            </template>

            <template v-else-if="activeView === 'search'">
              <div class="ide-sidebar__section">SEARCH</div>
              <div class="search-panel">
                <div class="search-panel__controls">
                  <input
                    v-model="searchQuery"
                    class="input input--dense"
                    placeholder="Search docs, requirement IDs, and references"
                    @keydown.enter.prevent="runWorkspaceSearch"
                  />
                  <button class="button button--small" type="button" :disabled="searchBusy" @click="runWorkspaceSearch">Go</button>
                </div>
                <div class="search-panel__tabs">
                  <button
                    v-for="panel in ['results', 'requirements', 'references', 'issues']"
                    :key="panel"
                    class="search-panel__tab"
                    :class="{ 'search-panel__tab--active': searchPanel === panel }"
                    type="button"
                    @click="searchPanel = panel as typeof searchPanel"
                  >
                    {{ panel }}
                  </button>
                </div>

                <div v-if="searchPanel === 'results'" class="search-list">
                  <button
                    v-for="hit in searchResults"
                    :key="`${hit.kind}-${hit.relativePath}-${hit.line}`"
                    class="search-item"
                    type="button"
                    @click="openDocumentByPath(hit.relativePath)"
                  >
                    <strong>{{ hit.title || hit.relativePath }}</strong>
                    <span>{{ hit.kind }} - {{ hit.relativePath }}</span>
                    <span>{{ hit.snippet }}</span>
                  </button>
                  <div v-if="!searchResults.length" class="ide-placeholder ide-placeholder--sidebar">
                    <p>No search results yet.</p>
                    <p class="muted">Run a workspace search to see document, requirement, and reference hits.</p>
                  </div>
                </div>

                <div v-else-if="searchPanel === 'requirements'" class="search-list">
                  <button
                    v-for="req in workspaceIndex?.requirements ?? []"
                    :key="`${req.id}-${req.relativePath}-${req.line}`"
                    class="search-item"
                    type="button"
                    @click="openDocumentByPath(req.relativePath)"
                  >
                    <strong>{{ req.id }}</strong>
                    <span>{{ req.title }}</span>
                    <span>{{ req.relativePath }} : line {{ req.line }}</span>
                  </button>
                </div>

                <div v-else-if="searchPanel === 'references'" class="search-list">
                  <button
                    v-for="refItem in workspaceIndex?.references ?? []"
                    :key="`${refItem.kind}-${refItem.sourcePath}-${refItem.line}-${refItem.target}`"
                    class="search-item"
                    type="button"
                    @click="openDocumentByPath(refItem.sourcePath)"
                  >
                    <strong>{{ refItem.label }}</strong>
                    <span>{{ refItem.kind }} - {{ refItem.sourcePath }}</span>
                    <span>{{ refItem.target }}</span>
                  </button>
                </div>

                <div v-else class="search-list">
                  <button
                    v-for="issue in workspaceIndex?.issues ?? []"
                    :key="`${issue.relativePath}-${issue.line}-${issue.message}`"
                    class="search-item"
                    type="button"
                    @click="openDocumentByPath(issue.relativePath)"
                  >
                    <strong>{{ issue.level.toUpperCase() }}</strong>
                    <span>{{ issue.relativePath }}{{ issue.line ? ` : line ${issue.line}` : "" }}</span>
                    <span>{{ issue.message }}</span>
                  </button>
                </div>
              </div>
            </template>

            <template v-else-if="activeView === 'requirements' && activeActivityContribution">
              <component
                :is="activeActivityContribution.leftSidebar.component"
                :graph-busy="graphBusy"
                :query-busy="requirementsQueryBusy"
                :search-query="requirementsActivitySearch"
                :active-preset="requirementsPreset"
                :available-presets="requirementsAvailablePresets"
                :total-artifacts="totalGraphArtifacts"
                :project-keys="graphProjectKeys"
                :artifact-count-rows="graphArtifactCountRows"
                :validation-summary="graphValidationSummary"
                :gap-rows="requirementsGapRows"
                :gap-counts="requirementsGapCounts"
                :filter-presets="requirementsFilterPresets"
                :applied-user-scope="requirementsAppliedUserScope"
                :applied-saved-filter-key="requirementsAppliedSavedFilterKey"
                :trace-matrix-rows="requirementsTraceMatrixRows"
                :recent-artifacts="graphRecentArtifacts"
                :relationships="graphRelationships"
                :selected-artifact-public-id="selectedRequirementArtifact?.publicId ?? ''"
                @select-artifact="selectRequirementArtifact"
                @open-artifact="openRequirementArtifactSource"
                @update:search-query="updateRequirementsSearchQuery"
                @update:preset="updateRequirementsPreset"
                @update:saved-filter-key="updateRequirementsSavedFilter"
                @update:user-scope="updateRequirementsUserScope"
                @refresh-dashboard="refreshRequirementsDashboard"
                @drilldown-gap-kind="drillIntoGapKind"
                @drilldown-trace-row="drillIntoTraceMatrixRow"
              />
            </template>

            <template v-else>
              <div class="ide-sidebar__section">SOURCE CONTROL</div>
              <div class="scm-panel">
                <label class="field">
                  <span class="field__label">Commit Message</span>
                  <textarea
                    v-model="scmCommitMessage"
                    class="input scm-panel__message"
                    placeholder="Describe the saved changes to commit"
                  ></textarea>
                </label>
                <div class="form__actions">
                  <button
                    class="button button--primary button--small"
                    type="button"
                    :disabled="scmBusy || !scmCommitMessage.trim() || !scmState?.hasChanges"
                    @click="commitWorkspaceChanges"
                  >
                    Commit All
                  </button>
                  <button class="button button--small" type="button" :disabled="scmBusy" @click="refreshSourceControlState">Refresh</button>
                </div>
                <p v-if="dirtyDocuments.length" class="muted">
                  Unsaved editor tabs are not part of Git commits until you save them to disk.
                </p>

                <div class="ide-sidebar__section">CHANGES</div>
                <div v-if="scmState?.changedFiles?.length" class="scm-list">
                  <div v-for="file in scmState.changedFiles" :key="file.relativePath" class="scm-item">
                    <button
                      class="search-item search-item--compact"
                      :class="{ 'search-item--active': scmSelectedPath === file.relativePath }"
                      type="button"
                      @click="selectScmPath(file)"
                    >
                      <strong>{{ file.relativePath.split("/").pop() }}</strong>
                      <span>{{ file.statusLabel }}</span>
                      <span>{{ file.relativePath }}</span>
                    </button>
                    <button class="button button--small" type="button" :disabled="scmBusy" @click="restoreScmPath(file)">Restore</button>
                  </div>
                </div>
                <div v-else class="ide-placeholder ide-placeholder--sidebar">
                  <p>No Git changes detected.</p>
                  <p class="muted">Save files, then review and commit them here.</p>
                </div>

                <div class="ide-sidebar__section">HISTORY</div>
                <div v-if="scmCommits.length" class="search-list">
                  <div v-for="commit in scmCommits" :key="commit.hash" class="search-item search-item--static">
                    <strong>{{ commit.summary }}</strong>
                    <span>{{ commit.shortHash }} - {{ commit.author }}</span>
                    <span>{{ commit.date }}</span>
                  </div>
                </div>
                <div v-else class="ide-placeholder ide-placeholder--sidebar">
                  <p>No commits yet.</p>
                  <p class="muted">Your first manual commit will appear here.</p>
                </div>
              </div>
            </template>
          </aside>

          <div class="ide-splitter ide-splitter--vertical" @mousedown="startResize('sidebar', $event)"></div>

          <section class="ide-main" :class="{ 'ide-main--activity': activeView === 'requirements' }">
            <template v-if="activeView === 'requirements' && activeActivityContribution">
              <div class="requirements-activity-shell" :style="requirementsActivityGridStyle">
                <section class="requirements-activity-main">
                  <div class="ide-pane-header">
                    <span class="ide-pane-header__title">
                      <AppIcon :name="activeActivityContribution.icon" :size="14" />
                      <span>{{ activeActivityContribution.center.title }}</span>
                    </span>
                    <div class="ide-pane-header__actions">
                      <span>{{ requirementsGapRows.length }} gap row(s)</span>
                      <span v-if="selectedRequirementArtifact" class="status-pill">{{ selectedRequirementArtifact.publicId }}</span>
                    </div>
                  </div>
                  <div class="requirements-activity-main__body">
                    <component
                      :is="activeActivityContribution.center.component"
                      :query-busy="requirementsQueryBusy"
                      :search-query="requirementsActivitySearch"
                      :gap-rows="requirementsGapRows"
                      :selected-artifact-public-id="selectedRequirementArtifact?.publicId ?? ''"
                      :focused-artifact-kinds="requirementsFocusedArtifactKinds"
                      :focus-title="requirementsFocusTitle"
                      @select-artifact="selectRequirementArtifact"
                      @clear-focus="clearRequirementsFocus"
                    />
                  </div>
                </section>

                <div
                  v-if="showDockedRequirementsPane"
                  class="ide-splitter ide-splitter--vertical"
                  @mousedown="startResize('preview', $event)"
                ></div>

                <aside v-if="showDockedRequirementsPane && activeActivityContribution.rightSidebar" class="ide-preview-pane">
                  <div class="ide-pane-header" @contextmenu.prevent="handleRightPaneHeaderContextMenu($event, 'requirements')">
                    <span class="ide-pane-header__title">
                      <AppIcon name="panel-right" :size="14" />
                      <span>{{ activeActivityContribution.rightSidebar.title }}</span>
                    </span>
                    <div class="ide-pane-header__actions">
                      <span>{{ selectedRequirementArtifact?.publicId || "No selection" }}</span>
                      <button class="ide-icon-button ide-icon-button--small" type="button" title="Undock Correction Pane" @click="undockRequirementsPane">
                        <AppIcon name="panel" :size="14" />
                      </button>
                    </div>
                  </div>
                  <div class="preview-surface extension-host-surface">
                    <component
                      :is="activeActivityContribution.rightSidebar.component"
                      :selected-artifact="selectedRequirementArtifact"
                      :validation-summary="graphValidationSummary"
                      :gap-rows="requirementsGapRows"
                      @open-source="openRequirementArtifactSource"
                      @navigate-artifact="selectRequirementArtifact"
                    />
                  </div>
                </aside>
              </div>
            </template>

            <template v-else>
              <div class="ide-tabs">
                <div
                  v-for="doc in openDocuments"
                  :key="doc.relativePath"
                  class="ide-tab"
                  :class="{ 'ide-tab--active': activeDocumentPath === doc.relativePath, 'ide-tab--missing': doc.missingOnDisk }"
                  role="button"
                  tabindex="0"
                  :aria-pressed="activeDocumentPath === doc.relativePath"
                  :title="doc.missingOnDisk ? `${doc.relativePath} (missing on disk)` : doc.relativePath"
                  @click="focusTab(doc.relativePath)"
                  @keydown.enter.prevent="focusTab(doc.relativePath)"
                  @keydown.space.prevent="focusTab(doc.relativePath)"
                  @contextmenu.prevent="handleTabContextMenu(doc, $event)"
                >
                  <AppIcon class="ide-tab__icon" name="file" :size="14" />
                  <span class="ide-tab__name">{{ doc.name }}</span>
                  <span v-if="doc.isDirty" class="ide-tab__dirty" :class="{ 'ide-tab__dirty--active': doc.isDirty }"></span>
                  <span v-if="doc.missingOnDisk" class="ide-tab__missing">Missing</span>
                  <button class="ide-tab__close" type="button" @click.stop="closeTab(doc.relativePath)">
                    <AppIcon name="close" :size="12" />
                  </button>
                </div>
                <div v-if="!openDocuments.length" class="ide-tab ide-tab--placeholder">
                  <AppIcon class="ide-tab__icon" name="file" :size="14" />
                  <span>Welcome</span>
                </div>
              </div>

              <div class="ide-breadcrumbs">
                <span v-for="item in breadcrumbItems" :key="item" class="ide-breadcrumbs__item">
                  <AppIcon name="chevron-right" :size="12" />
                  <span>{{ item }}</span>
                </span>
              </div>

              <div class="ide-content" :style="showDockedPreview ? { gridTemplateColumns: `minmax(0, 1fr) 4px ${previewWidth}px` } : { gridTemplateColumns: 'minmax(0, 1fr)' }">
                <section class="ide-editor-pane">
                  <div class="ide-pane-header">
                    <span class="ide-pane-header__title">
                      <AppIcon :name="activeDocument ? 'file' : 'explorer'" :size="14" />
                      <span>{{ activeDocument?.name ?? "Workspace Overview" }}</span>
                    </span>
                    <div class="ide-pane-header__actions">
                      <span>{{ activeDocument ? "Markdown" : "No file" }}</span>
                      <span v-if="activeDocument?.isDirty" class="status-pill">Unsaved</span>
                      <span v-if="activeDocument?.missingOnDisk" class="status-pill status-pill--missing">Missing on disk</span>
                    </div>
                  </div>
                  <div class="editor-surface">
                    <MonacoEditor
                      v-if="activeDocument"
                      ref="editorRef"
                      :model-value="activeDocument.draftContent"
                      language="markdown"
                      :theme="editorTheme"
                      @update:model-value="updateDraftContent"
                    />
                    <div v-else class="editor-empty">
                      <h3>Select a markdown file from the explorer</h3>
                      <p>The workbench now supports real editing, save flow, dirty tracking, live preview, and tab state.</p>
                    </div>
                  </div>
                </section>

                <div v-if="showDockedPreview" class="ide-splitter ide-splitter--vertical" @mousedown="startResize('preview', $event)"></div>

                <aside v-if="showDockedPreview" class="ide-preview-pane">
                  <div class="ide-pane-header" @contextmenu.prevent="handleRightPaneHeaderContextMenu($event, 'preview')">
                    <span class="ide-pane-header__title">
                      <AppIcon name="panel-right" :size="14" />
                      <span>Preview</span>
                    </span>
                    <div class="ide-pane-header__actions">
                      <span>{{ activeDocument ? activeDocument.name : "No file" }}</span>
                      <button class="ide-icon-button ide-icon-button--small" type="button" title="Undock Preview" @click="undockPreview">
                        <AppIcon name="panel" :size="14" />
                      </button>
                    </div>
                  </div>
                  <div class="preview-surface markdown-preview" @contextmenu.prevent="handlePreviewContextMenu" v-html="previewHtml"></div>
                </aside>
              </div>

              <div class="ide-bottom-panel">
                <div class="ide-bottom-tabs">
                  <button
                    v-for="panel in ['problems', 'output', 'history', 'diff']"
                    :key="panel"
                    class="ide-bottom-tab"
                    :class="{ 'ide-bottom-tab--active': activeBottomTab === panel }"
                    type="button"
                    @click="activeBottomTab = panel"
                  >
                    {{ panel }}
                  </button>
                </div>
                <div class="ide-bottom-content">
                  <template v-if="activeBottomTab === 'problems'">
                    <div v-if="dirtyDocuments.length" class="bottom-section">
                      <strong class="bottom-section__title">Unsaved Documents</strong>
                      <div class="bottom-list">
                        <span v-for="doc in dirtyDocuments" :key="doc.relativePath">{{ doc.name }} has unsaved changes.</span>
                      </div>
                    </div>
                    <div v-if="previewValidations.length" class="bottom-section">
                      <strong class="bottom-section__title">Preview Validations</strong>
                      <div class="bottom-list">
                        <span
                          v-for="(validation, index) in previewValidations"
                          :key="`${validation.level}-${index}`"
                          :class="`validation validation--${validation.level}`"
                        >
                          {{ validation.level.toUpperCase() }}: {{ validation.message }}
                        </span>
                      </div>
                    </div>
                    <div v-if="graphValidationIssues.length" class="bottom-section">
                      <strong class="bottom-section__title">Requirements Graph Validations</strong>
                      <div class="bottom-list">
                        <span
                          v-for="(issue, index) in graphValidationIssues"
                          :key="validationIssueKey(issue, index)"
                          :class="`validation validation--${normalizeValidationSeverity(issue.severity)}`"
                        >
                          {{ normalizeValidationSeverity(issue.severity).toUpperCase() }} {{ issue.code }}: {{ issue.message }}
                        </span>
                      </div>
                    </div>
                    <span v-if="!dirtyDocuments.length && !previewValidations.length && !graphValidationIssues.length">
                      {{ error || "No problems detected." }}
                    </span>
                  </template>
                  <template v-else-if="activeBottomTab === 'output'">
                    <div class="bottom-list">
                      <span>Workspace root: {{ workbench?.workspace.path }}</span>
                      <span>Open tabs: {{ openDocuments.length }}</span>
                      <span>Missing tabs: {{ missingDocuments.length }}</span>
                      <span>Right pane: {{ previewVisible ? "preview" : "hidden" }}</span>
                      <span>Requirement IDs: {{ requirementIds.length ? requirementIds.join(", ") : "none" }}</span>
                      <span>Graph artifacts: {{ totalGraphArtifacts }}</span>
                      <span>Graph relationships: {{ graphRelationships.length }}</span>
                      <span>Graph validation summary: {{ graphValidationSummary?.errors ?? 0 }} errors / {{ graphValidationSummary?.warnings ?? 0 }} warnings</span>
                      <span>SCM branch: {{ scmState?.branch || "not loaded" }}</span>
                    </div>
                  </template>
                  <template v-else-if="activeBottomTab === 'history'">
                    <div v-if="scmCommits.length" class="bottom-list">
                      <span v-for="commit in scmCommits" :key="commit.hash">
                        {{ commit.shortHash }} {{ commit.summary }} by {{ commit.author }} on {{ commit.date }}
                      </span>
                    </div>
                    <span v-else>History is empty until the first manual commit.</span>
                  </template>
                  <template v-else>
                    <div v-if="scmDiff?.content" class="scm-diff-view">{{ scmDiff.content }}</div>
                    <span v-else>{{ selectedScmFile ? "Select a changed file to inspect its diff." : "No diff selected." }}</span>
                  </template>
                </div>
              </div>
            </template>
          </section>
        </div>

        <footer class="status-bar">
          <span>{{ workbench?.workspace.name }}</span>
          <span>{{ currentNodeLabel }}</span>
          <span>{{ dirtyDocuments.length }} dirty</span>
          <span>{{ totalGraphArtifacts }} artifacts</span>
          <span>{{ graphValidationSummary?.errors ?? 0 }} graph errors</span>
          <span>{{
            activeView === "requirements"
              ? requirementsPaneDetached
                ? "Correction Pane Undocked"
                : "Requirements Activity"
              : previewDetached
                ? "Preview Undocked"
                : previewVisible
                  ? "Preview Docked"
                  : "Preview Off"
          }}</span>
        </footer>
        <div v-if="error" class="status-alert">
          <span class="alert">{{ error }}</span>
          <button class="status-alert__dismiss" type="button" @click="clearError">Dismiss</button>
        </div>
        <div v-if="toast" class="app-toast" :class="`app-toast--${toast.kind}`">
          <div class="app-toast__body">
            <strong>{{ toast.title }}</strong>
            <span>{{ toast.message }}</span>
            <span v-if="toast.detail" class="app-toast__detail">{{ toast.detail }}</span>
          </div>
          <button class="app-toast__dismiss" type="button" @click="dismissToast">Dismiss</button>
        </div>
      </section>
    </template>

    <div v-if="commandPaletteOpen" class="overlay overlay--picker" @click.self="closeCommandPalette">
      <div class="command-palette">
        <input
          ref="commandPaletteInputRef"
          v-model="commandQuery"
          class="command-palette__input"
          placeholder="Type a command"
          @keydown.enter.prevent="runFirstCommand"
          @keydown.down.prevent="moveCommandSelection(1)"
          @keydown.up.prevent="moveCommandSelection(-1)"
        />
        <div class="command-palette__list">
          <button
            v-for="(action, index) in filteredCommands"
            :key="action.id"
            class="command-palette__item"
            :class="{ 'command-palette__item--active': commandPaletteSelectedIndex === index }"
            type="button"
            @click="runCommand(action)"
            @mouseenter="commandPaletteSelectedIndex = index"
          >
            <span>{{ action.label }}</span>
            <span class="command-palette__hint">{{ action.hint }}</span>
          </button>
        </div>
      </div>
    </div>

    <div v-if="quickOpenOpen" class="overlay overlay--picker" @click.self="closeQuickOpen">
      <div class="command-palette">
        <input
          ref="quickOpenInputRef"
          v-model="quickOpenQuery"
          class="command-palette__input"
          placeholder="Type to open a file"
          @keydown.enter.prevent="runFirstQuickOpenResult"
          @keydown.down.prevent="moveQuickOpenSelection(1)"
          @keydown.up.prevent="moveQuickOpenSelection(-1)"
        />
        <div class="command-palette__list">
          <button
            v-for="(item, index) in filteredQuickOpenItems"
            :key="item.relativePath"
            class="command-palette__item"
            :class="{ 'command-palette__item--active': quickOpenSelectedIndex === index }"
            type="button"
            @click="openQuickOpenSelection(item)"
            @mouseenter="quickOpenSelectedIndex = index"
          >
            <span>{{ item.label }}</span>
            <span class="command-palette__hint">{{ item.detail }}</span>
          </button>
          <div v-if="!filteredQuickOpenItems.length" class="command-palette__empty">No files match the current query.</div>
        </div>
      </div>
    </div>

    <div v-if="createDialogOpen" class="overlay" @click.self="closeCreateDialog">
      <div class="create-dialog">
        <h3>Create {{ createDialogType }}</h3>
        <p class="muted">Parent: {{ createDialogParent || "/" }}</p>
        <label class="field">
          <span class="field__label">Name</span>
          <input v-model="createDialogName" class="input" />
        </label>
        <div class="form__actions">
          <button class="button button--primary" type="button" @click="confirmCreateDialog">Create</button>
          <button class="button" type="button" @click="closeCreateDialog">Cancel</button>
        </div>
      </div>
    </div>

    <div v-if="externalConflict" class="overlay" @click.self="dismissExternalConflict">
      <div class="conflict-dialog">
        <h3>External Change Detected</h3>
        <p class="muted">
          <span v-if="externalConflict.diskDeleted">
            `{{ externalConflict.relativePath }}` was deleted on disk while you still have unsaved edits.
          </span>
          <span v-else>
            `{{ externalConflict.relativePath }}` changed on disk while you still have unsaved edits.
          </span>
        </p>
        <div class="conflict-dialog__compare">
          <div class="conflict-dialog__panel">
            <strong>Your Unsaved Draft</strong>
            <pre>{{ externalConflict.draftContent }}</pre>
          </div>
          <div class="conflict-dialog__panel">
            <strong>{{ externalConflict.diskDeleted ? "Disk State" : "Disk Version" }}</strong>
            <pre>{{ externalConflict.diskDeleted ? "File was deleted externally." : externalConflict.diskContent }}</pre>
          </div>
        </div>
        <div class="form__actions">
          <button class="button button--primary" type="button" @click="reloadFromExternalConflict">
            {{ externalConflict.diskDeleted ? "Accept Disk Delete" : "Reload From Disk" }}
          </button>
          <button class="button" type="button" @click="keepMineAfterExternalChange">Keep My Draft</button>
        </div>
      </div>
    </div>

    <div
      v-if="contextMenu.visible"
      class="context-menu"
      :style="{ left: `${contextMenu.x}px`, top: `${contextMenu.y}px` }"
      @click.stop
    >
      <div v-if="contextMenu.title" class="context-menu__title">{{ contextMenu.title }}</div>
      <button
        v-for="item in contextMenu.items"
        :key="item.id"
        class="context-menu__item"
        type="button"
        @click="runMenuAction(item)"
      >
        <span>{{ item.label }}</span>
        <span class="context-menu__hint">{{ item.hint }}</span>
      </button>
    </div>
  </main>
</template>
