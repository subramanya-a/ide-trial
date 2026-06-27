# Requirements Activity Implementation Backlog

## 1. Purpose

This document converts the corrected `requirements` extension UX direction into a concrete development backlog for the next coding phase.

It is intended to prevent another drift into core-shell-first implementation by defining:

- exact scope for the next coding slice
- ordered work packages
- dependencies between backend and frontend work
- acceptance criteria for each package
- explicit non-goals for this phase

This backlog is constrained by:

- [requirements-extension-grill.md](file:///d:/POC/Safecore/golang/docs/requirements-extension-grill.md)
- [requirements-workbench-development-plan.md](file:///d:/POC/Safecore/golang/docs/requirements-workbench-development-plan.md)
- [development-plan.md](file:///d:/POC/Safecore/golang/docs/development-plan.md)

## 2. Scope Of This Coding Phase

This phase shall implement the first fully corrected `requirements` activity behavior.

In scope:

- add `Requirements` to the activity bar after `Source Control`
- open a dedicated `requirements` activity layout with:
  - left search and filter sidebar
  - center gap-bearing requirement result surface
  - right correction and hyperlink panel
- keep normal file `Explorer` separate and file-first
- restyle `Explorer`, `Outline`, and `Model` to better match VS Code dark workbench bars
- keep `Outline` and `Model` collapsed at the bottom by default
- add file context-menu actions for:
  - `Open`
  - `Open Preview`
  - `Open In Requirements View`
- add right-panel header context-menu actions for:
  - `Dock`
  - `Undock`
- connect the `requirements` activity to existing backend query contracts where already available

Out of scope:

- inline editing or auto-repair from the correction panel
- ownership or identity service for real user accounts
- advanced impact dashboard drill-down beyond current query contracts
- Sphinx adapter work
- architecture plugin or test plugin work

## 3. Desired User Workflow

The phase shall support this target workflow:

1. user opens the workbench and sees standard VS Code-like activities
2. user selects `Requirements` after `Source Control`
3. user sees:
   - left search and filter controls
   - center list of requirements with gaps
   - right correction and navigation panel
4. user filters to find a relevant gap cluster
5. user selects a row in the center result surface
6. user reviews quick hints and hyperlinks in the right panel
7. user jumps to the owning requirement document through an explicit command
8. user optionally uses file context menu to open preview or requirements analysis for a specific file
9. user can dock or undock the active right-side panel from its header context menu

## 4. Work Packages

### WP-1 Activity Bar Integration

Goal:

- expose `Requirements` as a first-class selectable activity after `Source Control`

Tasks:

- add activity-bar manifest or registration entry for `Requirements`
- assign icon, ordering, active-state behavior, and label
- ensure activity switching preserves the currently selected workspace state
- ensure `Requirements` does not replace or mutate the normal file `Explorer` activity

Dependencies:

- existing activity-bar host

Acceptance criteria:

- `Requirements` appears after `Source Control`
- selecting `Requirements` opens the requirements activity container
- switching back to `Explorer` restores the normal file-first sidebar

### WP-2 Requirements Activity Layout Shell

Goal:

- create the dedicated three-region requirements activity container

Tasks:

- implement left region for search, facets, saved filters, and scope controls
- implement center region for gap-bearing requirement results
- implement right region for correction hints and hyperlink navigation
- support resize behavior between the three regions
- persist layout state per workspace where practical

Dependencies:

- WP-1
- existing extension host foundation

Acceptance criteria:

- the `Requirements` activity displays left, center, and right regions
- the center region is the primary results surface
- the right region is reserved for hints, properties, and hyperlink actions
- the layout does not hijack the generic preview pane automatically

### WP-3 Requirements Data Binding

Goal:

- bind the activity regions to backend queries already created in prior phases

Tasks:

- load requirements gap query on activity activation
- load saved-filter metadata and applied scope state
- load trace-matrix summary where useful for the left or center region
- define selection state shared between center result list and right correction panel
- keep query state extension-owned rather than core-shell-owned

Dependencies:

- WP-2
- existing backend requirements query contracts

Acceptance criteria:

- gap-bearing requirements render in the center region
- selecting a center result updates the right correction panel
- saved-filter and scope metadata are visible in the left region
- no new core-shell-only state is introduced for requirement UX

### WP-4 Center Gap Result Surface

Goal:

- present all requirements with gaps in a focused engineering review surface

Tasks:

- group or sort results by severity and gap type
- display visible requirement identity, summary, lifecycle type, and source path
- surface missing incoming, missing outgoing, unsatisfied, unverified, and validation issues
- provide row selection behavior feeding the right-side panel
- avoid mixing generic artifact cards with core-shell widgets

Dependencies:

- WP-3

Acceptance criteria:

- center region shows gap-bearing requirements rather than a generic artifact list
- each row includes enough information to review and navigate
- row selection is stable and updates the right panel reliably

### WP-5 Right Correction And Navigation Panel

Goal:

- provide actionable but non-destructive correction support

Tasks:

- show selected requirement identity and summary
- show gap reasons and quick hints
- show available source path or anchor targets
- provide hyperlink or command actions to jump to the owning requirement
- keep actions advisory only, with no auto-edit behavior

Dependencies:

- WP-3
- WP-4

Acceptance criteria:

- the right panel shows details for the selected center row
- the user can jump to the requirement source through an explicit action
- the panel does not silently edit requirement content

### WP-6 File Context Menu Opening Rules

Goal:

- make preview and requirements analysis user-invoked rather than automatic

Tasks:

- add file context-menu entries for `Open`, `Open Preview`, and `Open In Requirements View`
- show the extra entries only where relevant for requirement-bearing files
- keep default double-click or normal open behavior editor-first
- route `Open Preview` and `Open In Requirements View` through explicit commands

Dependencies:

- existing file context menu system
- WP-2

Acceptance criteria:

- opening from file tree stays editor-first by default
- users can explicitly choose preview or requirements analysis from the context menu
- requirement documents do not auto-force preview opening

### WP-7 Right-Panel Dock Or Undock Commands

Goal:

- let the user control the right-side panel placement from the header context menu

Tasks:

- add header context menu for the active right panel
- implement `Dock` and `Undock` commands
- keep active content and selection while docking or undocking
- make the current dock state visible

Dependencies:

- existing preview dock or undock infrastructure
- WP-2

Acceptance criteria:

- active right panel exposes `Dock` and `Undock`
- dock state changes without losing selected requirement context
- the behavior works for preview and requirements correction panels

### WP-8 Explorer Visual Parity Corrections

Goal:

- correct the remaining Explorer stacked-section styling drift

Tasks:

- remove the lighter gray raised-card appearance from `Explorer`, `Outline`, and `Model`
- align stacked-section bars with VS Code dark workbench styling
- ensure `Outline` and `Model` remain collapsed at the bottom by default
- verify hover and active states stay subtle and dense

Dependencies:

- existing Explorer stacked section implementation

Acceptance criteria:

- `Explorer`, `Outline`, and `Model` visually read like VS Code dark workbench bars
- `Outline` and `Model` remain collapsed at the bottom on first open
- the sidebar no longer looks like separate light-gray blocks

## 5. Delivery Order

Recommended implementation order for coding:

1. WP-1 Activity Bar Integration
2. WP-2 Requirements Activity Layout Shell
3. WP-3 Requirements Data Binding
4. WP-4 Center Gap Result Surface
5. WP-5 Right Correction And Navigation Panel
6. WP-6 File Context Menu Opening Rules
7. WP-7 Right-Panel Dock Or Undock Commands
8. WP-8 Explorer Visual Parity Corrections

Rationale:

- activity selection and layout shell must exist before UX details matter
- center and right regions depend on shared selection and data state
- context menu and docking flows should target the finished activity shape
- Explorer visual parity can be applied in parallel late in the slice, but must ship in the same phase

## 6. Story Backlog

### P0 Stories

- `REQ-ACT-01`: As a user, I want a `Requirements` activity after `Source Control` so requirement analysis feels like a first-class extension.
- `REQ-ACT-02`: As a user, I want left search and filters, center gap results, and right correction hints so I can review gaps efficiently.
- `REQ-ACT-03`: As a user, I want to select a gap row and see targeted correction hints and hyperlinks so I can jump to the owning requirement quickly.
- `REQ-ACT-04`: As a user, I want file context-menu choices for preview and requirement analysis so the system does not auto-force a mode.
- `REQ-ACT-05`: As a user, I want dock and undock from the right-panel header menu so I can control how I review preview and correction content.
- `REQ-ACT-06`: As a user, I want `Explorer`, `Outline`, and `Model` to visually match VS Code dark stacked bars so the shell looks consistent.

### P1 Stories

- `REQ-ACT-07`: As a user, I want saved filters and scope indicators in the left region so I can understand the currently active dashboard context.
- `REQ-ACT-08`: As a user, I want grouped gap results in the center so high-severity items are easier to review.
- `REQ-ACT-09`: As a user, I want the right correction panel to preserve my selected requirement while docking or undocking.

## 7. Test Focus For This Phase

### Frontend

- activity-bar switching to and from `Requirements`
- three-region layout rendering and resize behavior
- center row selection updates right panel
- file context-menu command routing
- right-panel dock or undock context-menu behavior
- Explorer stacked-section visual and default-state regression checks

### Backend

- no new backend contracts are mandatory for this slice if existing query APIs are sufficient
- if command routing expands, add targeted tests for:
  - explicit open-preview command
  - explicit open-in-requirements-view command
  - selection-preserving dock state transitions if backend participation exists

### Manual Verification

- switch between `Explorer`, `Search`, `Source Control`, and `Requirements`
- confirm `Requirements` shows left, center, and right regions
- confirm center shows requirements with gaps
- confirm right panel exposes hyperlink navigation only
- confirm file context menu offers explicit preview or requirement-analysis commands
- confirm `Outline` and `Model` remain collapsed and styled correctly

## 8. Non-Goals And Guardrails

- do not add more requirement-management widgets into the generic `App.vue` shell areas
- do not auto-open preview for requirement documents
- do not auto-fix or auto-edit documents from the correction panel
- do not collapse the file Explorer into the requirements activity
- do not mix architecture-plugin concerns into this phase

## 9. Open Decisions To Validate Before Coding

- whether `Open In Requirements View` should select the exact requirement row automatically when a file contains multiple requirements
- whether `Open Preview` should open the generic preview panel or a requirement-aware preview variant for requirement documents
- whether the right correction panel shares the same docking implementation as preview or needs a dedicated panel host state
- whether left-region search is workspace-wide requirement search or dashboard-result-local filtering in the first pass

## 10. Definition Of Done

This backlog slice is done only when:

- `Requirements` is present after `Source Control` in the activity bar
- the activity opens a left search/filter region, center gap result region, and right correction/hyperlink region
- center results are requirement-gap-focused rather than generic cards
- the right panel provides non-destructive hints and hyperlink navigation
- file context menus provide explicit preview and requirement-analysis opening choices
- right-panel header context menu provides `Dock` and `Undock`
- `Explorer`, `Outline`, and `Model` visually match the intended VS Code dark stacked-bar style
- `Outline` and `Model` remain collapsed at the bottom by default
