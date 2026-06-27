# Markdown Knowledge Base Development Plan

## 1. Purpose

This document converts the approved product definition into a phase-by-phase technical implementation plan for development.

It is intended to be used as the execution document for building the standalone desktop application.

This plan assumes the agreed product direction:

- Desktop delivery as standalone Windows `.exe`
- `Wails` desktop shell
- `Go` application/backend layer
- `Vue 3 + TypeScript` SPA frontend
- `Monaco Editor` for authoring
- Filesystem as source of truth
- Git-backed workspace history with manual commit flow
- VS Code-like desktop workbench UX

For the expanded engineering-documentation and governed publishing direction, use [rst-md-sphinx-authoring-and-export-grill.md](file:///d:/POC/Safecore/golang/docs/rst-md-sphinx-authoring-and-export-grill.md) together with [requirements-workbench-development-plan.md](file:///d:/POC/Safecore/golang/docs/requirements-workbench-development-plan.md) as the controlling planning references before implementation of mixed `rst` and `md` support, Sphinx-like web output, or governed PDF export begins. The locked planning baseline now assumes first-class `rst` editing, SafeCore-native export, and near-exact accepted PDF parity for scoped legacy patterns.

## 2. Solution Overview

The application will be a local-first desktop knowledge-base editor with one selected workspace root per window.

Each workspace root:

- is chosen from a startup picker
- contains one or more organizations
- stores documents under `org/workspace/project/docs/...`
- stores hidden app metadata inside the workspace root
- can be initialized with workspace-scoped Git history

The application will support:

- browse and edit of markdown content
- file tree navigation
- Monaco editor
- collapsible live preview
- guided create flows
- source-control panel
- local filesystem scan search
- PDF export for current page or page plus child pages

## 3. Technical Stack

### 3.1 Desktop Shell

- `Wails`
- Native window lifecycle
- Native file/folder picker integration
- Windows `.exe` packaging
- Desktop menu and open-file handling

### 3.2 Backend

- `Go 1.22+`
- Service-oriented application layer
- Workspace file service
- Markdown rendering service
- Search service
- Git service
- Export service
- Workspace config service

### 3.3 Frontend

- `Vue 3`
- `TypeScript`
- `Vite`
- `Pinia` or equivalent state store
- `Vue Router`
- `Monaco Editor`
- Split-pane/resizable panel library or equivalent in-house implementation
- Component-driven design system

### 3.4 Markdown and Rendering

- `goldmark` for markdown parsing and rendering
- Custom directives for Docusaurus-style blocks
- Macro resolver for cross-doc and section references
- Validation layer for requirement IDs and links
- Shared render rules between editor preview and read mode

### 3.5 History and Diff

- Native Git executable integration or Go Git library integration
- Manual commit workflow
- Diff view for changed files
- Restore/revert workflows at file level

### 3.6 Export

- HTML-to-PDF pipeline suitable for desktop generation
- Print-oriented render mode
- Tree-ordered child page aggregation
- Generated table of contents for export bundles

## 4. Proposed Repository Structure

Recommended target structure:

```text
golang/
  app/
    backend/
      cmd/
      internal/
        app/
        workspace/
        documents/
        markdown/
        directives/
        macros/
        traceability/
        search/
        gitops/
        export/
        config/
        desktop/
        validation/
        api/
    frontend/
      src/
        app/
        router/
        stores/
        layouts/
        views/
        components/
        panels/
        editor/
        preview/
        tree/
        source-control/
        export/
        styles/
        types/
      public/
    wails.json
  docs/
    product-doc.md
    development-plan.md
```

Notes:

- Keep backend and frontend clearly separated
- Keep product docs under `docs/`
- Avoid mixing the existing prototype server templates with the new desktop workbench code

## 5. Application Architecture

### 5.1 Desktop Flow

1. User launches the `.exe`
2. Startup picker opens
3. User chooses recent workspace, browses existing root, or creates new root
4. App loads workspace metadata and validates structure
5. Main workbench window opens
6. File tree, editor, preview, and source-control state are hydrated

### 5.2 Main Runtime Modules

#### Desktop Module

Responsibilities:

- startup picker
- file association handling
- open-folder and open-file integration
- window creation and workspace-per-window lifecycle

#### Workspace Module

Responsibilities:

- validate workspace root
- discover organizations, workspaces, and projects
- create workspace root structure
- manage hidden workspace metadata

#### Document Module

Responsibilities:

- create, read, update, rename, move, delete markdown files
- path safety
- file watcher integration
- filesystem conflict detection

#### Tree Module

Responsibilities:

- build sidebar tree from filesystem
- keep expansion state
- support tree order for export
- support active-file resolution from file-open events

#### Editor Module

Responsibilities:

- Monaco initialization
- open/save flow
- dirty tracking
- keyboard shortcuts
- external file change handling

#### Preview Module

Responsibilities:

- debounced render requests
- shared markdown render pipeline
- directive and macro rendering
- error display for invalid content

#### Markdown Module

Responsibilities:

- CommonMark/GFM rendering
- directive parsing
- macro expansion
- TOC generation
- sanitized HTML output

#### Traceability Module

Responsibilities:

- parse requirement blocks
- enforce project-scoped ID rules
- validate duplicates and malformed IDs
- index requirement references for search

#### Search Module

Responsibilities:

- filesystem scan search
- title/path/body/metadata search
- snippet generation
- requirement ID search

#### Source Control Module

Responsibilities:

- workspace Git initialization
- status collection
- diff generation
- commit execution
- history browsing
- restore actions

#### Export Module

Responsibilities:

- export current page to PDF
- export page plus child pages to PDF
- tree-order aggregation
- export TOC generation
- export styling

## 6. Workspace Filesystem Model

### 6.1 Workspace Root

Each app window opens one selected workspace root:

```text
<workspace-root>/
  .safecore/
    workspace.json
    recent.json
    cache/
  <org-a>/
    <workspace-a>/
      <project-a>/
        docs/
          intro.md
          section/
            topic.md
  <org-b>/
    ...
```

### 6.2 Hidden Workspace Metadata

Suggested hidden metadata folder:

- `.safecore/workspace.json`
- `.safecore/recent.json`
- `.safecore/cache/...`

Suggested metadata contents:

- last opened files
- expanded tree state
- selected theme
- source-control preferences
- search preferences
- export preferences

## 7. API and Backend Contract Direction

The desktop app still benefits from explicit backend contracts.

Recommended backend command groups:

- workspace commands
- document commands
- tree commands
- preview/render commands
- search commands
- git/source-control commands
- export commands
- configuration commands

Example contract areas:

- `OpenWorkspace`
- `CreateWorkspaceRoot`
- `ListTree`
- `OpenDocument`
- `SaveDocument`
- `RenamePath`
- `MovePath`
- `DeletePath`
- `RenderPreview`
- `SearchWorkspace`
- `GitStatus`
- `GitDiff`
- `GitCommit`
- `GitHistory`
- `ExportPdf`

## 8. Frontend Workbench Design

### 8.1 Main Layout

The main window should use a desktop-workbench layout:

- top title/toolbar area with compact command-oriented controls
- left activity bar
- left tree/navigation panel
- center editor panel
- right collapsible preview panel
- bottom panel for problems, output, and history details
- compact status bar

The workbench shell should explicitly follow the confirmed UX model:

- full VS Code-like shell
- activity bar views for Explorer, Search, Source Control, and Requirements
- normal editor tabs with dirty indicators
- right preview dock as the default preview location
- resizable and collapsible side and preview panels
- per-workspace memory for panel layout and UI state
- VS Code-like codicon-style iconography
- core command palette support
- context menus plus inline explorer actions
- basic drag-and-drop move behavior in the explorer
- VS Code-like welcome screen for startup picker
- near 1:1 VS Code-like title and menu chrome inside the desktop shell
- IDE-dense spacing and flatter surfaces rather than dashboard cards
- real VS Code-style explorer header and tree presentation
- visible editor tab strip and right preview shell during shell-correction work
- tab strip and breadcrumb bar corrected toward near-exact VS Code styling
- wider resize limits for left sidebar and right preview surfaces
- preview undock and restore workflow as a desktop-window refinement
- preview and requirement-analysis opening invoked explicitly from file context menus where relevant
- dock and undock actions available from the active right-panel header context menu
- frameless custom window chrome with top-only drag region and standard window controls
- explorer actions shifted away from per-row buttons toward context menus and a compact explorer header
- save feedback rewritten as native desktop toast and activity text with no browser-style runtime URLs in user-facing UI

### 8.2 Primary Views

- startup picker view
- workspace workbench view
- compare/diff view
- export configuration view
- settings view

### 8.3 Key Components

- welcome/start screen
- activity bar
- workspace picker
- file tree
- breadcrumb/path bar
- editor tab strip
- Monaco editor host
- preview pane
- bottom problems/output/history panel
- status bar
- validation panel
- source-control panel
- command palette
- guided creation wizard
- export wizard
- compare dialog

## 9. Phase-by-Phase Implementation Plan

### Phase 0: Bootstrap and Cleanup

Goal:

- establish the new application structure and avoid being trapped by the current prototype layout

Tasks:

- create the new `Wails` application skeleton
- set up `Vue 3 + TypeScript` frontend
- establish backend module folders
- define shared TypeScript models and Go DTOs
- decide whether to keep the current prototype in place or archive it as reference

Deliverables:

- runnable desktop shell
- basic frontend build pipeline
- backend/frontend communication working
- Wails-native dev/build entrypoints

Exit criteria:

- app launches as native window through `Wails`
- frontend renders in desktop shell
- backend command call succeeds from UI

### Phase 1: Workspace Bootstrap and Startup Picker

Goal:

- make workspace opening/creation the entry point to the app

Tasks:

- implement startup picker with recent, browse, and create actions
- implement VS Code-like welcome screen styling for the startup experience
- implement first-launch theme selection
- implement workspace root validation
- implement workspace root creation wizard
- implement hidden `.safecore` config generation
- implement one-workspace-per-window handling
- implement file-open routing from desktop shell into workspace context

Deliverables:

- startup picker
- welcome screen shell
- workspace root create/open flow
- persisted recent workspace list

Exit criteria:

- user can launch app and open a workspace root
- user can create a new workspace root from the app
- app restores into the selected workspace window

### Phase 2: Filesystem Core and Tree Navigation

Goal:

- make the filesystem the reliable product backbone

Tasks:

- implement safe path utilities
- implement activity bar shell with Explorer, Search, and Source Control entries
- implement tree discovery from filesystem
- implement doc and folder CRUD services
- implement rename/move operations
- implement context menu and inline explorer actions
- implement basic drag-and-drop move support
- implement tree state persistence
- implement file launch resolution into tree focus

Deliverables:

- activity bar and explorer shell
- stable tree navigation
- full file/folder CRUD backend
- active-file resolution from direct file-open

Exit criteria:

- user can browse, create, rename, move, and delete within allowed workspace structure
- tree remains accurate after file operations

### Phase 3: Editor Workbench

Goal:

- deliver the core VS Code-like authoring experience

Tasks:

- integrate Monaco editor
- implement normal workbench tab strip with dirty indicators
- implement document open/save flow
- implement dirty-state tracking
- implement keyboard shortcuts
- implement resizable panel layout
- implement compact top toolbar actions
- implement command palette for core actions
- implement docked right preview panel behavior
- implement bottom problems/output/history panel
- implement compact status bar
- implement guided creation wizard from workbench
- preserve the corrected VS Code-like chrome and dense layout while integrating Monaco

Deliverables:

- editable Monaco-based workbench
- tabbed editor shell
- docked preview and utility panels
- save flow with file persistence
- creation flow integrated into UI

Exit criteria:

- user can open and edit documents comfortably in the desktop workbench
- save works reliably without Git commit side effects
- the workbench visually reads as an IDE shell rather than a dashboard UI

### Phase 4: Live Preview, Directives, and Macros

Goal:

- ensure the authored markdown is rendered with product-grade fidelity

Tasks:

- implement shared markdown renderer service
- implement debounced preview rendering
- implement Docusaurus-style block directives
- implement macro resolver for doc/section references
- implement validation for broken macro targets
- align preview and read-mode rendering

Deliverables:

- live preview pane
- directive rendering
- cross-reference macro rendering

Exit criteria:

- preview updates smoothly
- custom blocks and macro references render consistently

### Phase 5: Traceability and Validation

Goal:

- add structured authoring support for requirement content

Tasks:

- define project-scoped requirement ID rules
- implement requirement block parsing
- validate malformed or duplicate IDs
- surface validation errors in UI
- enable requirement ID search support

Deliverables:

- requirement block support
- validation feedback loop
- searchable requirement identifiers

Exit criteria:

- users can author and validate structured requirement content

### Phase 6: Search

Goal:

- make workspace content discoverable using the agreed local-first model

Tasks:

- implement filesystem scan search service
- search title/path/body/metadata
- implement snippet generation
- integrate Search as an activity bar view
- integrate top-bar search UX
- add requirement ID hits to results

Deliverables:

- search UI
- search results view
- backend scan search service

Exit criteria:

- users can search a workspace and open matching files quickly

### Phase 7: Source Control

Goal:

- provide manual Git history workflows inside the workbench

Tasks:

- initialize Git repository per workspace if needed
- integrate Source Control as an activity bar view
- implement changed-files status collection
- implement diff view
- implement commit message entry and manual commit action
- implement history browsing
- implement restore/revert operations

Deliverables:

- source-control panel
- manual commit flow
- history and restore view

Exit criteria:

- save remains separate from commit
- users can inspect changes and create commits manually

### Phase 8: External Change Handling

Goal:

- safely handle local filesystem edits made outside the app

Tasks:

- add file watchers
- auto reload clean files changed on disk
- detect dirty editor conflicts
- implement compare/reload/keep dialog

Deliverables:

- external change detection
- safe dirty-file conflict handling

Exit criteria:

- clean files auto refresh
- dirty files never lose user work silently

### Phase 9: PDF Export

Goal:

- deliver the agreed export capability early enough to validate document output quality

Tasks:

- implement current-page PDF export
- implement page-plus-child-pages export
- generate export table of contents
- enforce tree/sidebar ordering
- define export styles for print readability
- add export command UI

Deliverables:

- PDF export flow
- TOC-enabled child-page export
- export-ready styles

Exit criteria:

- users can export current page or page plus child pages to PDF with TOC
- if mixed `rst` and `md` publishing is in scope for the workspace, the implementation must follow the boundary and parity decisions in [rst-md-sphinx-authoring-and-export-grill.md](file:///d:/POC/Safecore/golang/docs/rst-md-sphinx-authoring-and-export-grill.md) rather than assuming markdown-only export behavior

### Phase 10: Hardening and Release Preparation

Goal:

- make the product stable enough for real use

Tasks:

- improve error reporting
- improve startup and workspace validation errors
- add telemetry only if explicitly desired later
- validate large-workspace behavior
- test packaging and installer flow
- test file association behavior
- verify Windows desktop UX polish

Deliverables:

- release candidate build
- packaging documentation
- validated `.exe` workflow

Exit criteria:

- app installs and runs reliably as a desktop editor
- core product flows are stable on Windows

### Phase 11: UX Parity Corrections

Goal:

- bring the startup shell, menus, iconography, context menus, center chrome, native window behavior, and editor layout closer to the approved VS Code-like desktop reference

Tasks:

- refactor the startup screen into a near-exact VS Code-like welcome composition while keeping SafeCore branding and content
- replace inconsistent icon usage with a unified VS Code-like codicon-style icon set across activity bar, explorer, menus, tabs, and welcome screen
- eliminate browser-default context menus and replace them with native-feeling app context menus on explorer, tabs, editor, preview, and welcome surfaces
- constrain the workbench shell height so Monaco scrolls internally and the bottom panel/status bar remain visible for long documents
- implement functional `File`, `Edit`, `View`, and `Go` menus for the confirmed first-pass command set
- move most current top-toolbar actions into the VS Code-style menu system and command palette
- keep the top chrome visually minimal after action migration
- correct the center tab strip and breadcrumb bar so they more closely match VS Code density, spacing, and active-state styling
- widen left-sidebar and right-preview resize ranges so the docks do not feel artificially capped
- convert the explorer sidebar into stacked `Explorer`, `Outline`, and `Model` sections with VS Code-like vertical split resizing
- persist explorer section heights and collapse state per workspace, with only `Explorer` expanded by default and `Outline` plus `Model` collapsed but still visible as closed section headers
- add a selected-document outline section directly below `Explorer` and above `Model` in the left sidebar using Markdown heading structure for first-pass navigation
- present the outline as an expandable and collapsible heading tree rather than a flat list
- add a `Model` section in the explorer sidebar for project-wide shared reference images, shared reference documents, and markdown configuration files
- keep `Model` anchored as the bottom-most stacked section and collapsed on first workspace open
- keep explorer section header actions minimal and reveal them only for the active section during hover or focus
- restyle `Explorer`, `Outline`, and `Model` headers so they move toward near 1:1 VS Code section-header bars rather than chip-like gray labels
- remove the remaining lighter gray stacked-section look so `Explorer`, `Outline`, and `Model` match VS Code dark workbench bars more closely
- implement preview-panel undock into a separate live-synced desktop window with restore back to the right dock
- add file context-menu actions so users explicitly choose `Open`, `Open Preview`, or requirement-analysis actions for requirement-bearing files
- add right-panel header context menu actions for `Dock` and `Undock`
- add a `Requirements` activity-bar entry after `Source Control`
- implement the `Requirements` activity as a three-region extension layout:
  left search/filter sidebar, center gap-result surface, right correction and hyperlink panel
- implement shortcut parity for the agreed first-pass VS Code-like key set, including command palette and quick open
- make `Ctrl+Shift+P` the primary command palette shortcut and `Ctrl+P` the primary workspace file quick-open shortcut
- reposition quick open and command palette so they open as compact top-centered overlays rather than in the middle of the editor body
- resolve conflicting existing shortcuts in favor of the approved VS Code-style bindings
- convert the main shell to a frameless custom window with custom minimize, maximize or restore, and close controls
- keep the draggable window region limited to the top chrome area
- remove most per-row explorer action buttons and move explorer actions into context menus plus a selected-folder-aware explorer header
- keep only `New File`, `New Folder`, and `Refresh` visible in the explorer header
- rewrite save feedback so user-facing UI shows native desktop toast and status activity rather than `wails.localhost` or browser-style runtime wording
- hide runtime URLs from normal application UI surfaces intended for end users
- replace browser-native success dialogs such as `window.alert` with SafeCore in-app toast notifications for flows like PDF export completion
- refactor explorer refresh so it reloads tree/index data without resetting the open-editor session
- preserve open tabs, unsaved drafts, active tab, and editor context during manual explorer refresh whenever the referenced files still exist
- mark tabs whose backing files disappeared during refresh with a missing-file state instead of closing them automatically
- ensure refresh updates `Explorer`, `Outline`, and `Model` without dropping unaffected in-memory work

Deliverables:

- corrected VS Code-style welcome screen
- unified icon system
- native-feeling context menu system
- fixed-height editor/workbench layout
- functional core top menus
- corrected tab strip and breadcrumb styling
- wider and more natural dock resize behavior
- explorer stacked panes with persistent section heights
- selected-document outline navigation
- explorer-side project model and reference configuration section
- VS Code-like explorer section header bars for `Explorer`, `Outline`, and `Model`
- preview undock and redock workflow
- VS Code-like shortcut parity for the essential first-pass key set
- top-centered quick open and command palette overlays
- frameless custom window chrome
- cleaner explorer action model
- native save feedback and output wording
- native export-completion feedback with no browser-host dialog
- refresh-safe editor session preservation across explorer reloads
- missing-file tab state for files that disappear during refresh

Exit criteria:

- startup screen closely matches the approved reference structure while using SafeCore-specific content
- browser context menus no longer appear on normal product surfaces
- long Monaco content never pushes the bottom shell off-screen
- `File`, `Edit`, `View`, and `Go` menus are functional for the agreed core command set
- the top chrome feels menu-driven rather than button-heavy
- the center tab strip and breadcrumb bar visually align with the approved VS Code-like styling direction
- left and right docked panels can be expanded much wider without breaking the editor shell
- the explorer activity view shows stacked `Explorer`, `Outline`, and `Model` sections with per-workspace persisted heights and collapse state
- only `Explorer` is expanded by default on first workspace open, while `Outline` and `Model` remain collapsed but visible as closed section headers
- the left sidebar shows an `Outline` section below `Explorer` and above `Model` for the selected document as an expandable heading tree and allows fast heading-based jumps
- the explorer activity view includes a bottom-most `Model` section for project-wide shared reference assets and markdown configuration content
- section header icons remain hidden by default and appear only for the active section during hover or focus
- the `Explorer`, `Outline`, and `Model` headers visually read like VS Code workbench section bars instead of rounded badge-like labels
- preview can undock to a separate live window and restore back to the right dock cleanly
- right-panel header context menus expose `Dock` and `Undock` for the active panel
- `Ctrl+Shift+P` opens the command palette and `Ctrl+P` opens workspace quick-open in the VS Code-like first pass
- quick open and command palette appear as compact overlays near the top center of the workbench rather than centered in the editor body
- the app runs with frameless custom window chrome and standard custom window controls
- explorer rows no longer feel cluttered by inline create, rename, and delete buttons
- file context menus let the user explicitly choose preview and requirement-analysis opening instead of auto-opening those modes
- the activity bar includes a `Requirements` entry after `Source Control`
- the `Requirements` activity opens a left search/filter region, center gap-results region, and right correction or hyperlink region
- save success shows user-friendly desktop-native feedback and does not expose runtime URLs in normal app UI
- PDF export completion uses SafeCore in-app toast feedback and never shows browser-host wording such as `wails.localhost says`
- clicking explorer refresh no longer closes or resets unaffected open tabs
- explorer refresh preserves unsaved drafts, active tab, and editor context for files that still exist
- files removed on disk during refresh remain visible as marked missing tabs until the user resolves or closes them

## 10. Implementation Order Recommendation

Recommended execution order:

1. Phase 0
2. Phase 1
3. Phase 2
4. Phase 3
5. Phase 4
6. Phase 8
7. Phase 5
8. Phase 6
9. Phase 7
10. Phase 9
11. Phase 10
12. Phase 11
10. Phase 9
11. Phase 10

Reasoning:

- startup/workspace model must be solved before all other features
- tree and editor are the product core
- preview and custom syntax must stabilize before traceability and export
- external change handling should happen before source-control hardening

## 11. Technical Risks and Mitigations

### 11.1 Risk: Overbuilding Search Too Early

Mitigation:

- start with filesystem scan search exactly as agreed
- add indexing only if profiling proves the need

### 11.2 Risk: Git Integration Complexity

Mitigation:

- keep commit flow manual
- keep save and commit separate
- begin with file-level status and diff workflows

### 11.3 Risk: Directive and Macro Complexity

Mitigation:

- define a narrow syntax set first
- validate targets aggressively
- avoid arbitrary unsafe embedded behavior

### 11.4 Risk: Export Complexity

Mitigation:

- implement current-page export first
- then extend to child-page aggregation and TOC
- keep export styling deterministic

### 11.5 Risk: Workspace Metadata Pollution

Mitigation:

- isolate app metadata to `.safecore/`
- document what is safe to delete and what is generated

## 12. Development Deliverables by Milestone

### Milestone A

- desktop shell runs
- workspace picker works
- workspace root opens
- welcome screen styling is in place

### Milestone B

- tree navigation works
- activity bar works
- document CRUD works
- Monaco editing works

### Milestone C

- preview works
- editor tabs and status bar work
- directives and macros work
- requirement validation works

### Milestone D

- search works
- source control works
- external change handling works

### Milestone E

- PDF export works
- Windows package is stable
- release candidate is ready

## 13. Minimum Test Strategy

### Backend

- path safety tests
- workspace validation tests
- document CRUD tests
- rename/move tests
- directive/macro parsing tests
- requirement validation tests
- search tests
- export aggregation tests

### Frontend

- startup picker behavior
- tree interactions
- editor open/save behavior
- dirty-state and reload handling
- preview rendering flow
- source-control panel interactions
- export flow

### End-to-End

- launch app and create workspace
- open file from workspace
- open `.md` from Explorer and resolve workspace
- save file
- commit changes manually
- export current page
- export page plus child pages

## 14. Recommended First Coding Target

Start with:

- Phase 0
- Phase 1
- Phase 2

Do not start with:

- export
- advanced traceability reporting
- shared auth
- search indexing

## 15. Final Recommendation

Treat this as a desktop product build, not as a port of the current server-rendered prototype.

The cleanest path is:

- establish the `Wails` app shell
- build the workspace-first workbench
- move early to Monaco and tree navigation
- stabilize rendering and filesystem safety
- then layer on search, source control, and export

For the corrected `Requirements` activity implementation slice, use [requirements-activity-implementation-backlog.md](file:///d:/POC/Safecore/golang/docs/requirements-activity-implementation-backlog.md) as the execution document for coding order, scope boundaries, and acceptance criteria.
