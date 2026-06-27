# Markdown Knowledge Base Product Document

## 1. Document Purpose

This document defines the target product for a filesystem-backed Markdown web application inspired by Confluence page editing, Docusaurus rendering, and a split-pane live authoring experience.

The product goal is to let a user create, edit, organize, preview, render, browse, and manage Markdown content from a web UI while keeping the source of truth as real files and folders on disk.

This document combines:

- Product Requirements Document (PRD)
- Software Requirements Specification (SRS)
- System Architecture
- Product Backlog
- Implementation Roadmap
- Gap and risk analysis against the current implementation

## 2. Executive Summary

The product is a local-first, single-user Markdown knowledge base and authoring tool. It runs as a web application on the user's machine and edits files directly in the filesystem. Content is organized in a fixed business hierarchy:

`organization / workspace / project / docs`

The core authoring experience is a three-pane layout:

- Left: hierarchical file tree
- Middle: Monaco-based Markdown editor
- Right: collapsible live preview rendered from Markdown

The product is designed so the first release works as a strong local desktop-style webapp, while the architecture leaves room for later expansion into team use, SQLite-backed metadata, richer permissions, attachments, and export workflows.

## 3. Product Vision

### 3.1 Vision Statement

Create a professional local knowledge base tool that feels like a focused Confluence-style editor, stores documents as plain Markdown files, preserves folder-based organization, supports structured technical writing, and can later evolve into a multi-user documentation platform.

### 3.2 Problem Statement

Existing documentation tools often force a compromise:

- Too simple: plain text editors with weak browsing and no structured management
- Too heavy: enterprise tools with unnecessary platform complexity
- Too closed: content trapped in proprietary databases instead of files

The intended product should provide:

- Real Markdown files on disk
- Professional web-based editing
- Live preview
- Structured file tree navigation
- Strong rendering quality
- Safe extensibility for custom blocks and structured requirement content

### 3.3 Product Positioning

This product sits between:

- Docusaurus-like rendered documentation browsing
- Confluence-like content editing and page management
- Local knowledge-base tooling for engineering documentation

## 4. Product Scope

### 4.1 In Scope for First Release

- Local single-user web application
- Filesystem-backed markdown document storage
- Fixed hierarchy: organization -> workspace -> project -> docs
- Create, update, rename, move, delete markdown files
- Create, rename, move, delete folders
- Left-hand file tree navigation
- Monaco editor in the center pane
- Right-side collapsible live preview
- Top toolbar and menu system
- Markdown rendering with safe shortcodes/custom blocks
- Public/private project visibility model defined for future-ready structure
- Local authentication model foundation
- Project-scoped permission model in design, even if simplified for single-user v1
- Git-style change history intent
- Full-text search across local content
- Requirement ID and inline structured traceability support
- External image URL embedding
- Responsive web UI

### 4.2 Explicitly Deferred

- Native image upload and asset management
- Multi-user realtime collaboration
- Enterprise OIDC/SSO in v1
- Database-first storage
- Advanced export suite beyond initial design direction
- Full review/approval workflow
- Offline/PWA packaging
- Voice-to-text
- Kanban boards

## 5. Stakeholders and Users

### 5.1 Primary User

Internal engineering teams are the target long-term audience, but the first release is a single-user local tool used by one author/editor on one machine.

### 5.2 Key User Persona

#### Technical Author / Engineer

- Creates technical documentation, requirements, notes, and project references
- Needs fast editing and immediate preview
- Wants content to remain as plain files
- Prefers folder-based structure over opaque database storage
- Needs future support for traceability and requirement IDs

### 5.3 Secondary Stakeholders

- Future workspace or organization admins
- Readers of published/public project documentation
- Teams that may later adopt a shared deployment

## 6. Confirmed Product Decisions

These decisions were explicitly confirmed during product definition:

- Primary day-to-day audience: internal engineering teams
- v1 runtime: single-user local app
- Source of truth: filesystem markdown files and folders
- Planned future metadata layer: SQLite may be added later
- Fixed hierarchy: organization / workspace / project / docs
- Workspace model: generic local tool for multiple workspace roots
- Startup flow: always show workspace picker with recent, browse, and create options
- Window model: one workspace root per window
- Workspace root meaning: selected root contains one or more organizations
- Permissions direction: project-scoped control under workspace/organization admins
- Markdown extensions: Docusaurus-style block directives plus macro-style references
- Image handling in v1: external image URLs only
- Editing model: manual save updates live content
- Save behavior: `Ctrl+S` writes files only
- History direction: Git-backed per workspace with manual commit flow
- Source control UX: dedicated source-control panel
- Authentication direction: no login in local desktop mode
- Visibility direction: private by default with optional public projects
- Traceability direction: full requirement traceability is desired
- Requirement ID format: project-scoped IDs
- Create flow: guided create wizard
- Preview behavior: debounced live render
- Search strategy in v1: filesystem scan search
- Workspace metadata: hidden workspace config under the workspace root
- File launch behavior: resolve workspace root and open the target file in tree context
- External change handling: auto reload clean files, warn and compare for dirty files
- Cross references: macros plus validated links to docs and sections
- Export features: PDF export for current page or child pages with table of contents, ordered by tree/sidebar order
- Desktop delivery: standalone `.exe`
- Desktop shell: `Wails`
- UI target: VS Code-like desktop workbench
- Workbench shell: full VS Code-like shell with activity bar, side bar, editor tabs, right preview dock, bottom panel, and status bar
- Top command area: minimal VS Code-style top bar
- Activity bar in v1: Explorer, Search, Source Control, Requirements
- Activity bar order: `Explorer` -> `Search` -> `Source Control` -> `Requirements`
- Editor tabs: normal VS Code-style tabs with dirty indicators
- Bottom panel use: problems, output, and history details
- Theme behavior: user selects theme at first launch
- Icon style: VS Code-like codicon-style icon set
- Panel behavior: resizable and collapsible panels with per-workspace layout memory
- Preview position: docked right-side panel
- Preview opening rule: preview shall open only through explicit user action such as context menu, command, or explicit panel action
- Right-panel header menu rule: the active right-side panel shall expose `Dock` and `Undock` from its header context menu
- Advanced actions: command palette plus context menus
- Tree management: context menu plus inline actions
- Command palette scope: core actions in v1
- Explorer drag-and-drop: basic move support
- Explorer stacked section order: `Explorer` -> `Outline` -> `Model`
- Explorer default stacked state: only `Explorer` expanded on first open; `Outline` and `Model` collapsed but still visible as section headers
- Explorer section visual target: near 1:1 VS Code workbench section header treatment rather than chip-like gray labels
- Startup screen: VS Code-like welcome screen
- Source control side bar: VS Code-like SCM panel
- Frontend architecture: SPA inside desktop shell
- Recommended SPA stack: `Vue 3 + TypeScript`

## 7. Assumptions

The following assumptions are used because the product needs a complete definition before implementation:

- v1 will prioritize a strong single-user workflow over full multi-user enforcement
- The first release may define permission structures even if actual enforcement is minimal in single-user mode
- Git history is workspace-scoped and intentionally separate from normal save
- Search starts as filesystem scan search and can be indexed later if scale demands it
- Public project visibility in v1 may be implemented as a configuration capability, not a full external publishing platform
- Requirement traceability in v1 should focus on structured authoring, validation, and discoverability before full matrix-style reporting

## 8. Functional Requirements

### 8.1 Content Organization

The system shall enforce the following folder model:

`/<org>/<workspace>/<project>/docs/...`

Functional requirements:

- The system shall allow creation of organizations, workspaces, projects, and nested folders
- The system shall open a selected workspace root that contains one or more organizations
- The system shall support one workspace root per application window
- The system shall present a startup picker with recent, browse, and create workspace actions
- The system shall allow documents only inside a project context
- The system shall show breadcrumb context for organization, workspace, project, and document
- The system shall preserve filesystem structure as the primary navigation source
- The system shall support rename and move operations for documents and folders

### 8.2 File Tree Navigation

- The left pane shall display the folder/document tree
- The explorer sidebar shall support multiple stacked sections in the first pass rather than a single fixed tree surface
- The tree shall support expand/collapse
- The tree shall highlight the active document
- The tree shall support context actions for create, rename, move, delete
- The tree shall prefer context-menu actions and a compact explorer header over inline per-row hover actions
- The tree shall support basic drag-and-drop move behavior in the first release
- The tree shall remain usable on smaller screens via responsive drawer behavior

### 8.3 Authoring Experience

- The center pane shall provide a Monaco-based code editor
- The editor shall support Markdown syntax highlighting
- The editor shall support line numbers
- The editor shall support VS Code-like keyboard shortcuts for the agreed first-pass command set
- The first-pass shortcut set shall include `Ctrl+Shift+P`, `Ctrl+P`, `Ctrl+S`, `Ctrl+F`, `Ctrl+W`, `Ctrl+Tab`, and `Ctrl+Shift+Tab`
- `Ctrl+Shift+P` shall open the command palette as the primary command-discovery shortcut
- `Ctrl+P` shall open a VS Code-like quick-open file picker across the whole workspace
- The first-pass quick-open flow shall search workspace markdown files and open the selected file in the editor
- When an existing project shortcut conflicts with the approved VS Code-style shortcut, the VS Code-style binding shall take precedence
- The editor shall support document dirty-state tracking
- The editor shall present open files using standard workbench tabs with dirty indicators
- The editor shall load file content directly from disk-backed documents
- Manual save shall update the stored file and the live rendered version
- Save shall write files without forcing a Git commit
- The editor shall auto reload files changed on disk when there are no unsaved editor changes
- The editor shall warn and provide compare/reload/keep options when a dirty file changes on disk

### 8.4 Live Preview

- The right pane shall render a live preview of the current Markdown document
- The preview pane shall be collapsible
- The preview shall refresh automatically after content changes using debounced rendering
- The preview shall use the same rendering rules as the document view
- The preview shall support responsive behavior on small screens

### 8.5 Markdown Rendering

- The system shall support standard CommonMark/GFM behavior
- The system shall support frontmatter metadata
- The system shall support safe custom shortcodes/macros
- The system shall support code block rendering
- The system shall support diagrams or embedded custom render blocks where safely supported
- The system shall support external image URLs
- The system shall support future requirement blocks with inline identifiers

### 8.6 Custom Components and Shortcodes

The product shall avoid unrestricted raw HTML as the primary extension model.

The preferred extension model is:

- frontmatter metadata
- macro-style references
- Docusaurus-style structured block syntax

Examples of intended extensions:

- callout blocks
- tabs
- requirement blocks
- trace/reference blocks
- embed blocks
- validated cross-document or section reference macros

### 8.7 Document CRUD

- The system shall allow creation of markdown documents from the web UI
- The system shall allow editing of existing markdown documents
- The system shall allow deletion of documents with confirmation
- The system shall allow rename and move operations
- The system shall guard against unsafe path traversal
- The system shall create required directories automatically during valid creation flows
- The system shall preserve the open-editor session during non-destructive workspace refresh operations whenever the referenced files still exist
- The preserved editor session shall include open tabs, unsaved drafts, active tab, and current editor context where technically practical

### 8.8 Folder CRUD

- The system shall allow folder creation inside the enforced hierarchy
- The system shall allow folder rename and move operations
- The system shall allow delete operations with safety checks
- The system shall prevent deleting non-empty structures without explicit confirmation rules

### 8.9 Search

- The system shall provide full-text search across markdown content
- The system shall search titles, paths, metadata, and body text
- The system shall show matching results with snippets
- The system shall allow search from the top bar
- The search model shall remain local-first and work on filesystem content
- The first release shall use filesystem scan search

### 8.10 Traceability

This is a major product requirement.

- The system shall support requirement IDs inside documents
- The system shall support structured inline or block-level requirement references
- The system shall support validation of duplicate or malformed requirement IDs
- The system shall support searching by requirement ID
- The system shall enforce a project-scoped requirement ID format in the first release
- The system shall provide a path for future traceability reports

### 8.11 Authentication

- The system shall open directly without login in local desktop mode
- The system shall distinguish local desktop mode from future shared/server mode
- The system shall maintain a path for later local login, role-based access, and OIDC/SSO support

### 8.12 Visibility

- The system shall be private by default
- The system shall support optional public project visibility as a future-ready product capability
- Visibility shall be configurable at least at the project level

### 8.13 History and Recovery

- The system shall retain document history
- The product direction is Git-backed history per workspace including author identity, diffs, and restore semantics
- The system shall keep Git commit creation separate from normal save
- The system shall provide a manual commit action
- The system shall allow viewing previous versions
- The system shall support rollback or restore of a document version
- The system shall protect against silent irreversible overwrites

### 8.14 Top Toolbar and Menus

- The UI shall provide a top toolbar/menu
- The toolbar shall expose common actions such as new document, save, search, preview toggle, and navigation actions
- The toolbar shall be responsive
- The toolbar shall be consistent between browse and edit contexts
- The top command area shall remain compact and VS Code-like rather than ribbon-style
- Advanced actions shall be available through a command palette and context menus

### 8.15 Workbench Shell

- The desktop UI shall use a full VS Code-like workbench shell
- The shell shall include an activity bar, side bar, editor area, right preview dock, bottom panel, and status bar
- The activity bar shall include Explorer, Search, Source Control, and `Requirements` in the first release
- The side bar and right preview dock shall be resizable and collapsible
- The workbench shall remember layout state per workspace
- The startup picker shall use a VS Code-like welcome screen presentation
- The first launch flow shall allow the user to choose a preferred theme
- The workbench shall use a consistent VS Code-like codicon-style icon family rather than generic outlined icons
- The desktop top chrome shall match the VS Code title and menu area as closely as practical inside the desktop shell
- The visual density shall be IDE-dense with compact spacing, flatter surfaces, smaller radii, and tighter typography
- The explorer shall visually match VS Code with compact section headers, flat rows, subtle inline actions, and minimal ornamentation
- The explorer stacked-section area shall avoid lighter card-like or block-like gray backgrounds and instead match VS Code dark workbench bar styling
- The center area shall show an editor tab strip and a visible right preview shell even before the full editor phase is complete

### 8.16 Source Control

- The system shall provide a dedicated source-control panel in the desktop workbench
- The source-control panel shall show changed files, diffs, commit message entry, commit action, and history browsing

### 8.17 Workspace Configuration

- The system shall maintain hidden workspace configuration under the workspace root
- Workspace configuration may store UI state, recent files, search settings, theme preference, panel layout, and workspace-scoped app metadata

### 8.18 Export

- The system shall export the current page to PDF
- The system shall support exporting a page together with its child pages to PDF
- Child-page PDF export shall include a table of contents
- Child-page PDF export shall follow the tree/sidebar order

### 8.19 Welcome Screen Parity

- The startup screen shall move from a generic welcome card layout toward a near-exact VS Code-style welcome screen composition
- The startup screen shall retain SafeCore product identity and wording while matching the reference layout closely
- The welcome screen shall include a VS Code-style editor tab header area showing the active welcome tab
- The left portion of the welcome screen shall emphasize start actions and recent workspaces
- The right portion of the welcome screen shall present SafeCore walkthrough cards using a VS Code-like card layout
- The welcome screen shall preserve the activity bar and top chrome so startup visually feels like the same workbench shell

### 8.20 File, Edit, View, and Go Menus

- The first functional desktop menu pass shall implement `File`, `Edit`, `View`, and `Go`
- The `File` menu shall provide `New File`, `New Folder`, `Open Workspace`, `Save`, `Export PDF`, and `Close Workspace`
- The `Edit` menu shall provide `Undo`, `Redo`, `Cut`, `Copy`, `Paste`, `Select All`, and `Find`
- The `View` menu shall provide `Toggle Preview`, `Show Explorer`, `Show Search`, `Show Source Control`, and basic panel visibility actions
- The `Go` menu shall provide `Go to Explorer`, `Go to Search`, `Go to Source Control`, `Next Tab`, and `Previous Tab`
- The command implementations shall operate on the active workbench context whenever possible

### 8.21 Native Context Menus

- Browser-default context menus shall not appear on product surfaces in normal desktop use
- The application shall provide native-feeling custom context menus across the explorer, editor, tabs, preview, welcome screen, and other primary surfaces
- Context menu content shall be appropriate to the clicked surface rather than exposing raw browser actions
- Context menus shall align visually with the VS Code-like desktop shell rather than generic browser styling
- File context menus shall allow user-selected opening behavior for requirement-bearing files, including explicit preview or requirement-analysis actions where relevant
- Right-panel header context menus shall expose `Dock` and `Undock` for the active right-side panel

### 8.22 Editor Height and Scroll Behavior

- The workbench shell shall remain fixed to the available desktop window height
- Long Monaco editor content shall scroll inside the editor viewport rather than stretching the overall page height
- The bottom panel and status bar shall remain anchored within the visible application window
- The application shall avoid layouts where long editor content pushes bottom-shell elements below the viewport

### 8.23 Action Placement and Toolbar Reduction

- The workbench shall reduce visible top-toolbar buttons to better match VS Code menu-driven behavior
- Most create, save, export, and layout actions shall move into the functional menu system and command palette
- Any remaining visible buttons shall be minimal and justified by frequent use
- The top chrome shall prefer VS Code-style menus over a button-heavy secondary toolbar

### 8.24 Shortcut Parity

- The workbench shall adopt VS Code-like shortcut behavior for the agreed essential first-pass command set
- The command palette shall use `Ctrl+Shift+P` as the primary shortcut
- Quick open shall use `Ctrl+P` as the primary shortcut
- The command palette and quick-open picker shall open as a narrow floating overlay near the top center of the workbench rather than centered in the main editor body
- Save shall remain on `Ctrl+S`
- Find shall be available on `Ctrl+F`
- Close active tab shall be available on `Ctrl+W`
- Next and previous tab navigation shall be available on `Ctrl+Tab` and `Ctrl+Shift+Tab`
- Preview toggle may use a SafeCore-defined custom shortcut in the first pass, but it shall be documented and consistent
- Shortcut handling shall follow the active workbench context so file, editor, and palette actions feel native

### 8.25 Tab Strip and Breadcrumb Parity

- The center editor tab strip shall move closer to near-exact VS Code tab styling
- Tabs shall use compact VS Code-like height, spacing, active-state treatment, and muted inactive styling
- Tabs shall retain dirty indicators and close affordances while visually matching the approved reference more closely
- Breadcrumbs shall use a compact VS Code-like path presentation rather than the current mismatched styling
- The first refinement pass shall keep breadcrumbs path-based only and shall not require symbol breadcrumbs yet
- The tab strip and breadcrumb bar shall feel visually consistent with each other and with the top chrome

### 8.26 Side Panel Resize Range

- The left side bar and right preview dock shall allow wider resize ranges than the current implementation
- Resize limits shall not feel artificially constrained during normal desktop use
- Left and right panel resizing shall behave consistently unless a deliberate design difference is specified later
- The shell shall still preserve usability by preventing total layout collapse of the editor area

### 8.27 Preview Dock and Undock Behavior

- The preview panel shall remain docked on the right by default
- The first undock implementation shall support the preview panel only
- The preview shall be undockable into a separate desktop window
- The undocked preview window shall remain live-synced with the active editor content
- The user shall be able to restore the undocked preview back into the normal right-docked location
- The docked and undocked preview states shall feel like part of one coherent desktop workflow rather than separate products

### 8.28 Frameless Window Mode

- The desktop application shall move to a full frameless window model in the first pass of native-shell refinement
- The native OS title bar shall be replaced by a custom desktop chrome consistent with the approved VS Code-like shell
- The frameless window shall provide custom minimize, maximize or restore, and close controls
- The primary draggable region shall be limited to the top chrome area rather than editor and panel surfaces
- Frameless behavior shall still preserve standard Windows window management expectations such as drag, maximize, restore, and resize

### 8.29 Explorer Action Placement

- The explorer tree shall remove per-row create, rename, and delete action buttons from normal file and folder rows
- The explorer shall use right-click context menus as the primary place for file and folder actions
- The explorer header shall retain only `New File`, `New Folder`, and `Refresh`
- Explorer header actions shall target the currently selected folder, or the workspace root when no folder is selected
- The first-pass explorer context menu shall support `Open`, `New File`, `New Folder`, `Rename`, `Delete`, and `Refresh Here` according to node type
- The explorer shall feel cleaner and less cluttered than the row-action-heavy version

### 8.30 Workspace Refresh Continuity

- Manual explorer refresh shall reload the workspace tree and related indexed metadata without behaving like a full workspace reset
- Manual explorer refresh shall preserve the current editor session when the referenced files still exist on disk
- The preserved session shall include the open tab set, tab order, active tab, unsaved draft content, and selected editor document
- Manual explorer refresh shall not close unrelated open tabs merely because the tree or model index was refreshed
- When a refreshed tab points to a file that no longer exists on disk, the tab shall remain open in a clearly marked missing-file state rather than being closed automatically
- The missing-file state shall allow the user to review context and decide whether to close the tab, keep local draft content, or resolve the path issue
- Refresh shall update `Explorer`, `Outline`, and `Model` content without discarding unaffected in-memory editor work

### 8.31 Native Save Feedback and Output Language

- Manual save shall not expose browser-style runtime or development-server details in user-facing UI
- Runtime URLs such as `wails.localhost` shall be hidden from normal end-user save, status, toast, and output surfaces
- Save success shall use a native-feeling desktop toast plus status update rather than browser-like feedback
- The save-success toast shall be path-based, such as `Saved requirements.md` or `Saved docs/platform/requirements.md`
- The bottom output or activity area shall use native, user-friendly save text rather than technical runtime wording
- Developer/runtime URLs may remain in development terminals when required, but not in normal application UI
- Browser-native dialogs such as `window.alert` shall not be used for normal success flows like save or PDF export completion
- Export completion messaging shall follow the same SafeCore in-app notification model as save feedback and shall never show browser-host labels such as `wails.localhost says`

### 8.32 Selected Document Outline

- The left sidebar shall include an `Outline` section directly below `Explorer` and above `Model` for the currently selected document
- The first-pass outline shall parse Markdown headings only and present them as an expandable and collapsible hierarchy based on heading depth
- The outline shall refresh when the selected document changes and when heading structure changes during editing
- Selecting an outline item shall move editor focus to the corresponding heading location for fast chapter navigation
- The outline shall follow first-pass VS Code-like interaction behavior, including single-click jump and standard keyboard navigation
- When no document is selected or the current document has no headings, the outline shall show a clear empty state rather than stale content
- The `Outline` section shall be collapsible and vertically resizable within the explorer sidebar
- The `Outline` section shall remember its last expanded state and height within the workspace in the first pass

### 8.33 Explorer Sidebar Stacked Sections

- The explorer activity view shall use stacked sidebar sections in the first pass, including `Explorer`, `Model`, and `Outline`
- The stacked sections shall exist only inside the explorer activity view and shall not affect the `Search` or `Source Control` sidebars
- The top-to-bottom section order shall be `Explorer`, then `Outline`, then `Model`
- Each explorer sidebar section shall be collapsible
- Each explorer sidebar section shall support VS Code-like vertical drag resizing
- Section heights shall persist per workspace in the first pass
- When a collapsed section is expanded again, it shall restore its last user-adjusted height
- On first workspace open, only `Explorer` shall start expanded
- On first workspace open, `Outline` and `Model` shall start collapsed while still remaining visible as closed section headers
- The collapsed bottom-state layout shall keep `Model` as the lowest visible section header, with `Outline` immediately above it
- `Outline` and `Model` shall visually read as collapsed bottom workbench sections rather than raised light-gray cards
- Section header action icons shall remain hidden by default and appear only for the active section during hover or focus
- The first-pass section header actions shall remain minimal and section-specific, such as collapse, refresh, create, or add actions
- The stacked-section shell shall avoid chip-like label treatments and instead use flat workbench section bars consistent with VS Code

### 8.34 Project Model and Reference Configuration Section

- The explorer sidebar shall include a `Model` section dedicated to project-wide shared configuration and reference assets
- The first-pass `Model` section shall focus on shared reference images, shared reference documents, and project-level Markdown configuration files
- The `Model` section shall provide a tree-oriented presentation consistent with the rest of the explorer sidebar
- The `Model` section shall act as a central place for Markdown files to refer to shared project assets and configuration rather than duplicating them per document
- The `Model` section shall be collapsible and vertically resizable like the other explorer sidebar sections
- The `Model` section shall occupy the bottom-most position in the explorer stacked layout
- The default first-open state shall keep `Model` collapsed at the bottom of the explorer view until explicitly expanded
- The detailed CRUD and import actions for `Model` content may be phased, but the section structure and storage role shall be designed in the first pass

### 8.35 Explorer Section Header Visual Parity

- The `Explorer`, `Outline`, and `Model` section headers shall move toward a near 1:1 match with VS Code explorer-view container headers
- Section headers shall use a flat gray workbench-style background rather than rounded or pill-like label blocks
- Section headers shall use compact uppercase labeling, subtle separators, and dense spacing consistent with VS Code
- The header bar styling shall remain visually consistent whether the section is expanded or collapsed
- The visual distinction between stacked sections shall come from section bars and separators rather than large gaps, card framing, or badge-style label chrome

### 8.34 Quick Open and Command Palette Positioning

- `Ctrl+P` quick open and `Ctrl+Shift+P` command palette shall appear near the top center of the workbench, visually aligned with the VS Code pattern rather than centered in the page body
- The first-pass picker width shall remain compact and focused rather than spanning the full editor region
- The picker overlay shall dismiss on `Escape` and on outside click in the first pass
- Picker interaction shall remain keyboard-first, with arrow navigation and enter-to-run or open behavior
- The top-centered placement shall remain visually aligned under the custom desktop chrome and menus even after frameless-window work is introduced

## 9. Non-Functional Requirements

### 9.1 Usability

- The UI shall feel professional and production-grade
- The authoring workflow shall require minimal clicks
- The application shall be usable for long-form technical writing
- The interface shall be fully responsive

### 9.2 Performance

- Initial document open should feel near-instant for normal markdown files
- Live preview refresh should feel responsive under normal editing conditions
- Tree loading should remain smooth for moderately sized documentation sets
- Search should remain practical for local use even before advanced indexing

### 9.3 Security

- Filesystem writes shall be path-safe
- Markdown rendering shall avoid unsafe arbitrary execution
- Custom blocks shall be whitelist-based
- Authentication secrets shall not be hard-coded in production-ready usage
- Public/private access boundaries shall be clearly defined

### 9.4 Maintainability

- The product architecture shall keep rendering, storage, auth, and UI concerns separable
- The system shall be extendable toward SQLite-backed metadata later
- The system shall be extendable toward multi-user scenarios later

### 9.5 Reliability

- Save operations shall be atomic where practical
- Failed writes shall not corrupt existing documents
- Deletion and move flows shall include confirmations or recoverability options

## 10. User Experience Specification

### 10.1 Main Layout

The primary edit screen should use a three-pane layout:

- Left pane: file tree and workspace navigation
- Center pane: Monaco editor
- Right pane: collapsible rendered preview

The overall shell should feel closer to VS Code than to a traditional admin panel:

- activity bar plus side bar workbench shell
- compact command-oriented top toolbar
- persistent workbench layout rather than page-by-page navigation
- fast pane switching and resize behavior
- editor-first interaction model
- premium visual polish with no compromise on web UI quality
- compact and useful status bar
- VS Code-like codicon-style iconography
- near-native VS Code top chrome and menu structure
- frameless custom desktop chrome with standard window controls
- dense, flat IDE styling instead of card-oriented dashboard styling
- tab strip and right-side preview shell visible as part of the baseline workbench layout

### 10.2 Browse Mode

Browse mode should present:

- left navigation tree
- activity bar for view switching
- main rendered content area
- optional table of contents
- search in top bar
- consistent styling with the edit experience

### 10.3 Edit Mode

Edit mode should present:

- top chrome with functional VS Code-style menus and minimal visible buttons
- current path and document identity
- editor state indicators
- editor tabs for open documents
- preview toggle
- save action through menus, command palette, and keyboard shortcuts
- save feedback through native-feeling toast and status activity rather than browser-style runtime output
- contextual actions for rename, move, and delete
- source-control access with changed files and commit workflow
- guided creation flows for new docs and folders
- command palette access for core actions
- status bar for workspace, file, validation, preview, and Git state
- dense tab strip and workbench spacing consistent with VS Code
- right preview dock framed as a real editor-adjacent panel rather than a separate dashboard card
- path-only breadcrumb styled consistently with the VS Code-like tab strip and chrome
- wider panel resize freedom for left and right docked surfaces
- preview can undock into a live-synced separate window and restore back to the right dock
- explorer row clutter reduced by moving most file and folder actions into context menus and the explorer header
- preview and requirement-analysis opening for a file shall be user-selected from file context menus rather than auto-triggered by file type

### 10.4 Responsive Behavior

- On desktop, three-pane mode is preferred
- On tablet, preview may collapse behind a toggle
- On mobile, tree and preview should become overlays or stacked modes

## 11. Acceptance Criteria

### 11.1 Document Creation

- Given a valid org/workspace/project path, when the user creates a document, then a new `.md` file is created in the correct folder and opened in the editor

### 11.2 Editing

- Given an existing markdown file, when the user edits and saves it, then the file content is updated on disk and the preview reflects the saved content

### 11.3 Tree Navigation

- Given nested folders and files, when the user opens the app, then the tree shows the correct hierarchy and the active file is highlighted

### 11.4 Rename and Move

- Given a document or folder, when the user renames or moves it, then the filesystem structure updates safely without escaping the docs root

### 11.5 Preview

- Given valid markdown and supported shortcodes, when the user edits content, then the preview renders correctly without requiring a full page reload

### 11.6 Search

- Given searchable content, when the user performs a search, then results show relevant title/path/snippet matches

### 11.7 Traceability

- Given requirement blocks or IDs in content, when the user saves the document, then the system validates formatting and makes those IDs searchable

### 11.8 History

- Given prior saved versions of a document, when the user opens version history, then the system shows past revisions and allows restore

## 12. System Architecture

### 12.1 Recommended v1 Architecture

Standalone desktop application delivered as a Windows `.exe`:

- `Wails` desktop shell
- Go application/backend layer
- SPA frontend running inside the desktop window
- Filesystem as source of truth
- Optional local Git repository integration for history
- Document-open behavior similar to desktop editors such as Word or VS Code

### 12.2 Logical Components

#### Web UI Layer

- VS Code-like workbench shell
- file tree panel
- Monaco editor integration
- live preview pane
- top toolbar/menu
- search UI

#### Desktop Shell Layer

- native window lifecycle
- file association and open-file handoff
- app menu and desktop commands
- bridge between Go services and SPA frontend
- startup picker for recent, browse, and create workspace flows

#### Application Layer

- routing and page handlers
- document service
- folder service
- search service
- markdown rendering service
- shortcode/component renderer
- history service
- auth/session service
- traceability parser/validator

#### Storage Layer

- filesystem content store for markdown files and folder hierarchy
- optional local Git repository for revision history
- future SQLite store for metadata, index, permissions, and traceability cache

### 12.3 Data Flow

#### Edit Flow

1. User opens document from file tree
2. App loads markdown content from filesystem
3. Content populates Monaco editor
4. Preview service renders markdown to HTML
5. User saves document
6. App validates content and writes file
7. History service captures revision
8. Browse view reflects updated content

#### Search Flow

1. User enters query in top bar
2. Search service scans or indexes document corpus
3. App returns matching results with snippets
4. User opens target file or rendered page

#### Traceability Flow

1. User writes structured requirement blocks
2. Parser extracts IDs and references
3. Validator checks format and duplicates
4. Index/search layer stores searchable identifiers
5. User can query requirements later

### 12.4 Recommended Technology Direction

#### Core Stack Recommendation

- Desktop shell: `Wails`
- Application/backend: `Go`
- Frontend framework: `Vue 3`
- Frontend language: `TypeScript`
- Editor component: `Monaco Editor`
- Styling direction: design-system-based SPA UI with desktop-workbench patterns
- Rendering: CommonMark/GFM-compatible markdown engine with custom extension support
- History: Git integration preferred over ad-hoc snapshots for this requirement set
- Metadata later: SQLite
- Search in v1: filesystem scan search
- Workspace metadata: hidden workspace config under selected root

#### Frontend UI Recommendation

The frontend should not be treated as a thin admin page. It should be designed as a desktop-grade workbench UI.

Recommended UI characteristics:

- VS Code-like shell and pane behavior
- dark/light themes with high visual polish
- resizable panels for tree, editor, and preview
- command-oriented top bar and shortcuts
- smooth transitions without page reloads
- component-driven UI rather than server-rendered page swapping

Recommended implementation stance:

- Use SPA routing/state for workbench interactions
- Keep Go focused on filesystem, rendering, search, history, auth, and desktop integration
- Use the frontend for interaction-heavy behavior such as tree state, pane resizing, editor commands, preview orchestration, and polished UX

### 12.5 Architecture Constraints

- The app must never treat the database as the source of truth in v1
- The app must keep documents as normal files on disk
- The renderer must not allow arbitrary unsafe execution from document content
- The architecture must allow future migration from single-user local to shared/team deployment
- The desktop packaging must feel like a real installed editor, not a localhost utility

## 13. Current Implementation Gap Analysis

Based on current repository inspection, the existing application already has a meaningful starting point, but it does not yet match the intended product.

### 13.1 What Exists Today

- Go web server
- Filesystem-backed docs root
- Markdown render pipeline
- Basic admin login
- Create/edit/delete document flows
- Create folder flow
- Browse view
- Search page
- Responsive shell foundations
- Live preview endpoint

### 13.2 Major Gaps

#### Editor Gap

Current editing is textarea-based, not Monaco-based.

Impact:

- Does not meet the requested professional authoring experience
- Weakens parity with Confluence-inspired editing expectations

#### Layout Gap

Current admin/editor experience does not fully implement the required three-pane Confluence-style layout.

Impact:

- Authoring flow is not yet the core product experience
- File tree, editor, and preview are not fully integrated as a persistent workbench

#### File Management Gap

Rename and move operations for files and folders are not yet implemented.

Impact:

- CRUD is incomplete
- Real document management remains cumbersome

#### History Gap

Git-style history is not implemented.

Impact:

- No diff, restore, audit trail, or safe revision recovery

#### Permissions Gap

Current access model is effectively single admin rather than scoped org/workspace/project roles.

Impact:

- Product model and implementation are misaligned
- Future multi-user growth will become harder if not planned early

#### Traceability Gap

Requirement IDs, inline references, validation, and reporting are not implemented.

Impact:

- One of the newly confirmed core requirements is not covered

#### Image Handling Gap

External image URL support may render generically, but dedicated authoring support for image blocks and validation is not defined.

Impact:

- User workflow for visual content is underspecified

#### Visibility Gap

Private-by-default with optional public project visibility is not fully modeled.

Impact:

- Publishing and access rules remain incomplete

#### History/Save Safety Gap

Direct save flows exist, but robust recovery and revision semantics are missing.

Impact:

- Increased risk of accidental data loss

### 13.3 Recommended Interpretation of the Gap

The current codebase should be treated as an early MVP shell, not as the final product shape.

## 14. Risks and Open Issues

### 14.1 Risk: Requirement Scope Expansion

The product already spans wiki authoring, filesystem management, rendering engine extensions, search, history, and traceability.

Impact:

- High risk of overloading v1 unless phased clearly

### 14.2 Risk: Single-User v1 vs Multi-User-Oriented Requirements

Permissions, public visibility, and admin scope were defined, but the runtime target is still single-user local.

Impact:

- Some design elements may exist before their operational need

Mitigation:

- Design the model now, implement only minimal enforcement in v1

### 14.3 Risk: Git Integration Complexity

Git-style history is a strong requirement and significantly more complex than file overwrite.

Impact:

- Requires repository initialization, commit strategy, diff views, restore behavior, and identity handling

### 14.4 Risk: Traceability Complexity

Full traceability can quickly become a product of its own.

Impact:

- Inline requirement IDs, backlinks, validation, and reporting can significantly expand the scope

Mitigation:

- Start with structured blocks, validation, and searchability before full matrix/reporting

### 14.5 Risk: Custom Components Security

More rendering power can create security and maintainability problems.

Impact:

- Unsafe rendering or fragile parsing

Mitigation:

- Use whitelist-based shortcodes and controlled custom block rendering

## 15. Recommended Release Strategy

### 15.1 MVP Definition

The first truly useful version should include:

- enforced org/workspace/project/docs structure
- tree-based navigation
- Monaco editor
- collapsible live preview
- full file/folder CRUD including rename and move
- safe markdown rendering with shortcodes
- search
- local auth foundation
- version history foundation
- basic requirement ID support

### 15.2 Post-MVP

- SQLite metadata store
- richer permissions
- public project publishing hardening
- attachment uploads
- export improvements
- OIDC/SSO
- advanced traceability reports

## 16. Product Backlog

Story points use a lightweight relative scale.

### P0

| ID | User Story | Priority | Points |
|---|---|---:|---:|
| P0-01 | As a user, I want a fixed `org/workspace/project/docs` structure so content stays organized and predictable. | P0 | 3 |
| P0-02 | As a user, I want a left-hand file tree so I can browse and open docs quickly. | P0 | 5 |
| P0-03 | As a user, I want a Monaco editor in the center pane so editing feels professional and efficient. | P0 | 8 |
| P0-04 | As a user, I want a collapsible live preview on the right so I can verify rendering while editing. | P0 | 5 |
| P0-05 | As a user, I want to create markdown files and folders from the UI so I do not need manual filesystem edits. | P0 | 5 |
| P0-06 | As a user, I want rename and move operations for files and folders so I can maintain structure over time. | P0 | 8 |
| P0-07 | As a user, I want manual save to update the live viewed version immediately. | P0 | 3 |
| P0-08 | As a user, I want safe shortcode rendering so I can use structured custom blocks. | P0 | 8 |
| P0-09 | As a user, I want full-text search so I can find documents and requirement references quickly. | P0 | 5 |
| P0-10 | As a user, I want local change history so I can inspect diffs and restore prior versions. | P0 | 13 |

### P1

| ID | User Story | Priority | Points |
|---|---|---:|---:|
| P1-01 | As a user, I want top toolbar actions for save, search, preview toggle, and create actions. | P1 | 3 |
| P1-02 | As a user, I want requirement ID blocks and inline references so I can write traceable specs. | P1 | 8 |
| P1-03 | As a user, I want validation for duplicate or malformed requirement IDs. | P1 | 5 |
| P1-04 | As a user, I want local authentication so editing is separated from viewing. | P1 | 5 |
| P1-05 | As a user, I want project-level visibility settings so some projects can be public later. | P1 | 5 |
| P1-06 | As a user, I want responsive behavior so I can use the tool on different screen sizes. | P1 | 5 |

### P2

| ID | User Story | Priority | Points |
|---|---|---:|---:|
| P2-01 | As a user, I want external image URL insert helpers so visual content is easier to author. | P2 | 3 |
| P2-02 | As a user, I want SQLite-backed metadata later so search, history, and traceability scale better. | P2 | 8 |
| P2-03 | As a future team admin, I want org/workspace/project role enforcement so shared deployment becomes possible. | P2 | 8 |
| P2-04 | As a future enterprise user, I want SSO/OIDC integration so identity can be centralized. | P2 | 8 |
| P2-05 | As a user, I want richer export options so content can be shared externally. | P2 | 5 |

## 17. Implementation Roadmap

### Phase 1: Product-Shaping Foundation

- Normalize docs root structure around org/workspace/project/docs
- Build durable file/folder service APIs
- Implement rename/move/delete safety model
- Refine routing and page shell for workbench-style UX

Exit criteria:

- Files and folders can be safely managed from the UI
- Tree model matches enforced hierarchy

### Phase 2: Authoring Workbench

- Replace textarea with Monaco editor
- Build persistent three-pane layout
- Implement collapsible live preview
- Add toolbar/menu actions

Exit criteria:

- Main edit experience matches intended workflow

### Phase 3: Rendering and Structured Content

- Finalize shortcode/custom block model
- Add requirement block and reference syntax
- Add validation and preview parity

Exit criteria:

- Markdown plus structured technical authoring works consistently

### Phase 4: Search and History

- Build filesystem scan search for v1 and improve beyond simple scan where needed
- Add local history strategy with Git-style semantics
- Add dedicated source-control panel, diff, commit, and restore flows

Exit criteria:

- Users can recover previous versions and search effectively

### Phase 5: Access and Publishing Preparation

- Prepare future shared-mode auth without adding local login friction to desktop mode
- Add project visibility settings
- Prepare metadata interfaces for future SQLite

Exit criteria:

- Product is ready for controlled expansion beyond pure single-user use

## 18. Unresolved Decisions Requiring Later Validation

The following items are not blockers for writing this product document, but they still require stakeholder confirmation before implementation is finalized:

- Exact Git repository initialization and commit metadata strategy for each workspace root
- Exact directive and macro syntax details for requirement blocks and cross references
- Whether public project visibility is active in v1 or only designed for later
- Exact PDF styling rules for current-page and child-page export

## 19. Final Recommendation

Do not treat this as a simple markdown CRUD app.

The real product is:

- a local documentation workbench
- a filesystem-native knowledge base
- a structured technical writing tool
- a future-ready traceability platform

The best delivery approach is phased implementation with a strong workbench UX first, while deliberately preventing scope explosion in history, permissions, and traceability.
