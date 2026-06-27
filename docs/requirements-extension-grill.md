# Requirements Extension Grill

## 1. Purpose

This document corrects the earlier wrong direction where requirement-management UX was drifting into the SafeCore IDE core shell.

The intended model is:

- SafeCore core owns canonical graph, IDs, validation execution, search primitives, metadata persistence, and extension host behavior
- requirement-management UX is contributed by a first-party `requirements` extension in a VS Code-like manner
- the extension augments Explorer, contributes right-side analysis/inspector views, and exposes dashboard/query surfaces for engineering gap analysis

This document is the corrected requirement baseline for the next development step.

## 2. Corrected Intent

The user expectation is not a generic `Model` pane with a few requirement forms.

The user expectation is:

- VS Code-like extension architecture
- requirement-management logic split from the IDE core
- Explorer extended by the `requirements` extension
- right-side contextual analysis pane instead of using the preview area for requirement dashboards
- professional ALM-style aggregation and filtering across many requirement fields
- gap identification and navigation support, not automatic silent fixing

## 3. Confirmed Product Decisions

The following decisions are now considered confirmed for the next step:

- requirement management is an extension concern, not a core-shell page
- SafeCore core remains owner of graph, IDs, validation engine orchestration, persistence, and query infrastructure
- the `requirements` extension is the first reference UX extension
- the extension must be selectable from the activity bar after `Source Control`
- selecting the `requirements` activity shall open a dedicated requirement-analysis workbench rather than silently overloading the generic Explorer activity
- the extension must still be able to contribute requirement-centric navigation inside the left-side workbench area
- requirement properties, correction hints, and hyperlink jump actions shall be shown in the right-side work area rather than auto-opening the preview window
- dashboards must identify gaps and provide requirement ID hyperlinks for navigation
- the tool shall not auto-resolve requirement gaps; users inspect and manually fix the source documents

## 4. Core vs Extension Boundary

### 4.1 SafeCore Core Responsibilities

SafeCore core shall own:

- canonical graph model
- immutable ID allocation and visible ID resolution
- graph persistence and rebuild/reconcile services
- validation execution framework
- search/query infrastructure
- extension host, contribution registries, and UI slots
- filesystem document open/save/navigation services

### 4.2 Requirements Extension Responsibilities

The `requirements` extension shall own:

- requirement activity-bar entry and contributed workbench views
- requirement Explorer/search/filter root/views
- requirement dashboards and gap summaries
- requirement property inspector views
- center gap result lists and grid views
- requirement-specific query presets
- requirement-specific filter model
- requirement field definitions and presentation
- hyperlink/navigation actions from gap items to source documents

### 4.3 Explicit Non-Ownership

The `requirements` extension shall not own:

- canonical ID generation
- low-level graph persistence
- hidden metadata structure outside its approved extension area
- raw shell layout policies for unrelated IDE concerns

## 5. VS Code-Like UX Model

### 5.1 Explorer Contribution

The left Explorer area shall remain file-system oriented.

The corrected requirement is:

- the normal `Explorer` activity remains file-first
- the `requirements` extension becomes a separate selectable activity-bar item after `Source Control`
- when the user switches to `requirements`, the left-side workbench area becomes the requirement search/filter/navigation sidebar for that extension
- the extension may still reuse familiar Explorer-like tree/list patterns, but it shall not hijack the default file Explorer activity

Recommended initial Explorer contributions:

- `Requirements`
- `All Requirements`
- `Gap Views`
- `Incoming Missing`
- `Outgoing Missing`
- `Unsatisfied`
- `Unverified`
- `Review Queue`

This means the extension behaves like a professional engineering extension layered into Explorer, not like a separate ad hoc workbench screen.

### 5.2 Requirements Activity Layout

The `requirements` activity shall open a dedicated three-region analysis workspace inspired by professional engineering dashboards.

Confirmed layout intent:

- left region: requirement search, facet filters, saved filters, and scope selectors
- center region: primary result surface showing requirements that currently have gaps
- right region: correction assistance panel with quick hints, validation detail, trace summary, and hyperlinks to jump to the requirement source

The supplied UI reference image should be treated as a visual direction for density and region separation, not as a literal product clone.

### 5.3 Right Work Area Contribution

The right-side work area for the `requirements` activity shall be the main contextual analysis area for requirement management.

It shall replace the earlier wrong assumption of using the preview pane as an always-on requirement dashboard.

Recommended right-side views:

- requirement property inspector
- gap summary for selected item
- incoming links
- outgoing links
- affected/upstream/downstream impact
- missing field and missing tag warnings
- validation issue list with navigation hyperlinks
- correction quick hints
- hyperlink jump actions to open the owning requirement document or anchor

### 5.4 Navigation Pattern

The primary action from dashboards and gap items shall be:

- show the requirement ID
- show concise issue summary
- provide hyperlink navigation to the source document or block
- allow the user to choose whether to open editor or preview from explicit commands where applicable

The extension is advisory and navigational first.

It is not an automatic fix engine in the first slice.

### 5.5 Preview And Requirement View Invocation

The corrected requirement is that preview and requirement-analysis views must be user-invoked, not auto-forced.

Required behavior:

- opening a file from the normal file Explorer shall continue to open the document in the editor by default
- when a file is a requirement-bearing document, special requirement-analysis or preview opening shall be available from the file context menu
- the user shall explicitly choose actions such as `Open`, `Open Preview`, or `Open In Requirements View`
- the system shall not automatically replace the user workflow with preview just because a document contains requirements

### 5.6 Dock And Undock Control

The right-side panel used for preview or requirement correction details shall expose dock and undock behavior through a header context menu.

Required behavior:

- right-panel header context menu shall include `Dock` and `Undock`
- dock and undock commands shall operate on the currently active right-side panel
- the dock state shall be obvious to the user and reversible without losing context

## 6. Dashboard Requirements

The first extension release shall include the following dashboard families.

### 6.1 Gap Dashboard

Must identify:

- missing incoming trace
- missing outgoing trace
- unsatisfied requirement state
- orphan requirement
- unverified requirement
- missing mandatory fields
- missing required tags or governance markers

### 6.2 Trace Matrix

Must support matrix-style aggregation across lifecycle levels such as:

- customer to stakeholder
- stakeholder to system
- system to software
- software to architecture/design
- requirement to test

### 6.3 Impact Dashboard

Must support identification of:

- downstream impacted requirements
- impacted architecture or design artifacts
- impacted tests
- changed items requiring review

### 6.4 Review Queue

Must support a curated action list for:

- items missing mandatory information
- items with inconsistent trace
- items requiring document updates
- items with stale review or unresolved governance gaps

## 7. Data And Field Expectations

The user explicitly expects ALM-style aggregation over many fields.

The `requirements` extension must therefore support requirement records with fields such as:

- `public_id`
- title or short description
- full description/body source
- variant
- targeted_for
- incoming trace summary
- outgoing trace summary
- satisfaction status
- legal relevance
- safety relevance
- security relevance
- status/state
- tags
- project or scope key
- owner/responsible scope

Additional domain fields shall be extension-configurable without changing the core graph ownership model.

## 8. Filter Requirements

The extension must support bulk filtering comparable to professional tools.

### 8.1 Mandatory First-Class Filters

- lifecycle type
- gap type
- free-text search in the left requirement sidebar
- incoming missing / outgoing missing
- satisfaction state
- verification state
- legal / safety / security flags
- variant
- targeted_for
- status
- tags

### 8.2 User-Defined Filters

The user explicitly requested user-defined filtering.

The extension shall therefore support:

- custom saved filter sets
- custom column/filter combinations
- reusable dashboard presets

### 8.3 User Scope

The user explicitly requested user scope.

Current interpretation for validation:

- filters may be scoped by user/team/responsibility ownership
- views may be saved per user context
- dashboards may show “my scope” versus broader project scope

This interpretation needs final confirmation during implementation detail review.

## 9. Gap Handling Rules

The tool shall:

- detect
- aggregate
- classify
- hyperlink
- inform

The tool shall not in the first release:

- auto-create missing traces silently
- auto-edit requirement content
- auto-close gaps without user review

## 10. Architectural Requirements For The Extension Model

The plugin API and frontend architecture must support the following contribution points for the `requirements` extension:

- activity bar contribution
- left search/filter sidebar contribution
- center result-list contribution
- right correction/inspector contribution
- dashboard view contribution
- query preset contribution
- requirement inspector contribution
- command palette contribution
- context menu contribution
- hyperlink navigation contribution

The current planning docs already recognize plugin registries, but they must now explicitly treat these UI surfaces as extension-owned for requirement management.

## 11. Risks And Gaps

### 11.1 Current Design Risk

The recent implementation direction incorrectly mixed requirement UX into core panes.

Impact:

- weak plugin boundary
- poor future parity with VS Code extension behavior
- harder reuse for `arch` and `test` extensions

### 11.2 Query Complexity Risk

ALM-style filtering and dashboards require richer query contracts than simple artifact lists.

Impact:

- backend query DTO expansion is required
- frontend extension state management must support saved filters and aggregates

### 11.3 UX Overload Risk

If Explorer, right sidebar, and dashboards are not separated cleanly, the UI will become noisy.

Mitigation:

- keep file tree primary
- make the `requirements` activity a dedicated workbench entry after `Source Control`
- keep the left requirement sidebar focused on search/filter/navigation only
- keep gap result lists in the center and correction/navigation help on the right

## 12. Assumptions

The following assumptions were made from the latest grilling input and must be validated during the next review:

- “user scope” means ownership/responsibility scoped dashboards plus per-user saved filter presets
- the `requirements` activity uses a three-region layout with left search, center gap results, and right correction/navigation support
- preview is user-invoked from file context menus rather than auto-opened for requirement documents
- initial actions are navigation-only, not inline repair
- trace dashboards are extension views, not global shell pages

## 13. Next Development Slice

The next development phase should not continue adding requirement UX into the core `App.vue` shell directly.

It should instead implement the minimum extension-oriented foundation:

1. add an activity-bar contribution for `requirements` positioned after `Source Control`
2. add a three-region extension layout:
   - left search/filter sidebar
   - center gap result surface
   - right correction and hyperlink panel
3. move requirement-specific UI into a `requirements` frontend plugin module
4. add backend query presets for:
   - missing incoming
   - missing outgoing
   - unsatisfied
   - unverified
   - impact
   - review queue
5. add requirement property inspector DTOs for right-side rendering
6. add hyperlink navigation from dashboard items to source documents
7. add file context-menu actions for `Open Preview` and `Open In Requirements View`
8. add dock or undock actions in the right-panel header context menu
9. add saved filter model for user-defined views

## 14. Recommended Definition Of Done For The Next Step

The next step should be considered done only when:

- the `requirements` UX is extension-owned
- the activity bar shows a selectable `requirements` entry after `Source Control`
- the `requirements` activity opens left search/filter, center gap results, and right correction/navigation regions
- the right-side requirement area shows requirement properties and gaps
- dashboards can filter and aggregate across multiple engineering fields
- gap items hyperlink to requirement source
- file context menus allow user-chosen preview and requirement-analysis opening
- right-panel header context menu exposes dock and undock
- no auto-fix behavior mutates documents without user action

## 15. Final Summary

- requirement management must behave like a VS Code-style extension
- the extension must be selectable from the activity bar after `Source Control`
- normal file Explorer must remain separate from the requirement-analysis activity
- requirement dashboards belong in the dedicated requirements activity with left search, center gap results, and right correction/navigation views
- ALM-style aggregation and filtering are mandatory
- the tool identifies gaps and navigates users to fix them manually
- preview and requirement-analysis opening must be explicit user choices from context menus
- dock and undock must be available from the right-panel header context menu
- the next implementation step is requirements-activity layout refactoring plus context-menu and docking work, not more core-shell requirement widgets
