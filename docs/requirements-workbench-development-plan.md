# Requirements Workbench Development Plan

## 1. Purpose

This document converts the approved product direction for the SafeCore requirements workbench into an implementation-focused development plan.

It is specifically for building:

- the SafeCore-native requirements and traceability core
- first-party domain plugins
- adapter-based Sphinx compatibility
- governed HTML and PDF publishing

This document is additionally constrained by the corrected UX direction in [requirements-extension-grill.md](file:///d:/POC/Safecore/golang/docs/requirements-extension-grill.md), which clarifies that requirement-management UX must be extension-owned rather than embedded into the IDE core shell.

The immediate coding backlog for that corrected UX slice is defined in [requirements-activity-implementation-backlog.md](file:///d:/POC/Safecore/golang/docs/requirements-activity-implementation-backlog.md).

The detailed requirement-grill for mixed `rst` plus `md` authoring, Sphinx-like publishing behavior, and governed web/PDF export is defined in [rst-md-sphinx-authoring-and-export-grill.md](file:///d:/POC/Safecore/golang/docs/rst-md-sphinx-authoring-and-export-grill.md). That document is the active planning baseline for export and compatibility scope before implementation begins in those phases.

## 2. Approved Architecture Decisions

- SafeCore-native canonical model
- Go-native plugin core services
- external adapters for Sphinx, PlantUML, and related tooling
- mixed first-class `md` and `rst` authoring, with SafeCore-native ownership of parsing, graph reconciliation, and export
- automatic immutable typed IDs
- unified traceability graph across requirements, architecture, design, and tests
- built-in first-party domain plugins
- proactive validation and suggestion engine
- filesystem documents plus hidden SafeCore metadata/index
- PlantUML and images as first-class architecture assets
- requirements and trace core delivered before full `arch` and `test` plugins
- requirement-management UX contributed through VS Code-like extension surfaces
- the `requirements` extension is selectable from the activity bar after `Source Control`
- normal file Explorer remains a separate file-system activity
- the `requirements` extension owns its own left search/filter sidebar, center gap result surface, and right correction/navigation work area
- dashboard actions are navigation-oriented and must not silently auto-fix source documents
- requirement preview or requirement-analysis opening must be explicit user commands from context menus
- dock and undock for the active right-side panel must be available from the panel header context menu
- documentation and governed publishing must evolve as a dedicated workbench activity rather than as a hidden export helper
- workspace documentation schema must be project-owned and visible from the Explorer `Model` section as editable key-value configuration
- `rst` `toctree` hierarchy is the primary documentation structure source where present

## 3. Proposed Plugin Architecture

### 3.1 Plugin Host Model

SafeCore shall expose a stable internal plugin contract for first-party domain plugins.

Recommended first-party plugins:

- `requirements`
- `documentation`
- `arch`
- `test`
- `sphinx-adapter`

### 3.2 Shared Core Services

These services should not be owned by individual plugins:

- graph service
- ID generation service
- relationship rules service
- validation and gap engine
- export orchestration service
- search/query service
- metadata persistence service
- filesystem synchronization service

### 3.3 Adapter Boundary

External tool integrations shall stay behind adapter interfaces:

- Sphinx adapter
- PlantUML adapter
- optional PDF or publishing adapters

The adapter layer may read, transform, or publish, but it shall not define the canonical domain model.

## 4. Recommended Repository Structure

```text
golang/
  app/
    backend/
      internal/
        plugins/
          requirements/
          arch/
          test/
          sphinxadapter/
        graph/
        ids/
        validation/
        export/
        search/
        metadata/
        adapters/
          sphinx/
          plantuml/
    frontend/
      src/
        plugins/
          requirements/
          arch/
          test/
        views/
        components/
        stores/
        types/
  docs/
    requirements-workbench-product-doc.md
    requirements-workbench-development-plan.md
```

## 5. Domain Model Direction

### 5.1 Core Node Types

Recommended initial node families:

- `customer_requirement`
- `stakeholder_requirement`
- `system_requirement`
- `software_requirement`
- `architecture_item`
- `design_item`
- `test_case`
- `verification_artifact`
- `document_section`
- `asset`

### 5.2 Core Link Types

Recommended initial relationships:

- `derives_from`
- `refines`
- `satisfies`
- `allocates_to`
- `implements`
- `decomposes`
- `verifies`
- `depends_on`
- `impacts`
- `relates_to`

### 5.3 Identifier Service

Implementation rules:

- IDs are created only by the ID service
- IDs are typed
- IDs are stable and immutable after assignment
- Legacy IDs require controlled migration mapping, not free-form edits

## 6. Persistence Model

### 6.1 Source of Truth

- Markdown documents remain first-class authored files
- supported legacy `.rst` remains importable and interoperable
- hidden SafeCore metadata stores canonical graph index, plugin state, and caches

### 6.2 Hidden Metadata Direction

Recommended hidden workspace area:

```text
<workspace-root>/
  .safecore/
    graph/
    plugins/
      requirements/
      arch/
      test/
    cache/
    exports/
```

### 6.3 Reconciliation

- plugin metadata must reconcile from source artifacts when possible
- hidden metadata must not become an opaque unrecoverable dependency
- rebuild and repair commands should exist for graph/index recovery

## 7. Frontend UX Direction

### 7.1 Requirements Plugin UX

The requirements plugin should provide:

- activity-bar entry after `Source Control`
- left-side requirement search and filter sidebar
- center work area showing requirements with gaps
- right-side correction, quick-hint, and hyperlink navigation panel
- guided create and edit forms
- inline document authoring support
- right-side property inspector and correction hints
- trace graph navigation
- coverage/gap dashboards
- trace matrix and impact views
- review queue views
- export entry points

The requirements plugin should not be implemented as a core-shell-specific pane.

It should behave like a first-party extension contributing:

- activity-bar view container
- left search/filter views
- center result and dashboard views
- right correction and inspector views
- dashboard/query presets
- navigation actions
- context-sensitive inspectors
- file context menu actions for preview and requirement analysis
- header context menu actions for dock and undock

### 7.2 Architecture Plugin UX

The `arch` plugin should provide:

- PlantUML source editing or attachment linking
- image linking and inline preview
- links from diagrams to traced artifacts
- architecture/design aggregation views

### 7.4 Documentation Plugin UX

The `documentation` plugin should provide:

- activity-bar entry for `Documentation`
- left-side structure tree based on chapter navigation and `toctree`
- center work area for source authoring and rendered review
- right-side publish panel for export profile, validation, and release actions
- explicit publish flows for governed web and PDF output
- access to workspace-owned documentation schema through the Explorer `Model` section

### 7.3 Test Plugin UX

The `test` plugin should provide:

- test case authoring
- trace links to requirements and design
- uncovered requirement reporting

## 8. Phase-by-Phase Plan

### Phase 1: Canonical Trace Core

Goal:

- establish the SafeCore-native lifecycle graph and plugin foundation

Tasks:

- define core node and relationship schemas
- implement graph persistence and query interfaces
- implement auto ID service
- implement plugin host contract for first-party domain plugins
- define shared DTOs for frontend and backend

Deliverables:

- typed graph core
- stable ID generation
- plugin host skeleton

Exit criteria:

- requirements can exist as canonical graph nodes
- IDs are assigned automatically and stably
- plugins can register against shared services

### Phase 2: Requirements Plugin MVP

Goal:

- deliver customer/system/software requirement capture and trace basics

Tasks:

- implement guided requirement forms
- implement Markdown structured requirement directives
- normalize both inputs into the graph
- implement activity-bar `requirements` entry after `Source Control`
- implement left requirement search/filter sidebar
- implement center gap-oriented result surface
- implement right-side requirement inspector and correction-hint view
- implement hyperlink navigation from requirement items to source documents
- implement explicit file context-menu actions such as `Open Preview` and `Open In Requirements View`
- implement right-panel header context menu with `Dock` and `Undock`
- implement basic relationship editing

Deliverables:

- `requirements` plugin MVP
- form-based and document-based capture
- activity-bar requirement workbench entry
- left search/filter contribution
- center gap-result contribution
- right correction and inspector contribution
- requirement navigation views

Exit criteria:

- user can create, edit, browse, and trace typed requirements through extension-owned activity views
- users can search/filter on the left, review gap-bearing requirements in the center, and jump or correct from the right panel
- preview and requirement-analysis opening are explicit user-selected actions from file context menus

### Phase 3: Validation and Gap Engine

Goal:

- turn the product into a proactive engineering auditor

Tasks:

- validate malformed IDs
- validate duplicate IDs
- detect missing parents and children
- detect orphan design and architecture items
- detect missing verification coverage
- implement suggestion-oriented issue output

Deliverables:

- validation engine
- gap detection outputs
- actionable suggestions

Exit criteria:

- the system surfaces meaningful lifecycle gaps without silently editing content

### Phase 4: Search, Aggregation, and Trace Views

Goal:

- make the graph usable for real engineering analysis

Tasks:

- implement ID and content search
- implement relationship-aware search results
- implement aggregation views by lifecycle type
- implement coverage and completeness summaries
- implement gap dashboards for missing incoming/outgoing, unsatisfied, and unverified states
- implement trace matrix views
- implement impact dashboard views
- implement review queue views
- implement user-defined saved filter presets
- implement user-scope views
- implement center result grouping focused on gap-bearing requirements rather than raw flat artifact dumps
- implement hyperlink-oriented correction hints in the right panel

Deliverables:

- graph-aware search
- aggregation dashboards
- trace views
- extension query presets and dashboard filters

Exit criteria:

- users can find, filter, aggregate, and navigate lifecycle gaps quickly from the extension dashboards
- the `requirements` activity visually behaves as a professional three-region engineering workbench

### Phase 5: Export Foundation

Goal:

- produce governed HTML and PDF from the SafeCore-native model

Tasks:

- define export document model
- implement HTML export pipeline
- implement PDF export pipeline
- preserve IDs, trace links, diagrams, and linked assets where relevant
- create production-grade export templates
- implement parity baselines for approved legacy PDF patterns
- define right-panel publish workflow and export profile interaction model

Deliverables:

- governed HTML export
- governed PDF export
- export template system
- parity regression baseline set for approved release templates

Exit criteria:

- requirements and traceability outputs are publishable with production-grade quality
- export implementation follows the compatibility, scope, and parity boundaries defined in [rst-md-sphinx-authoring-and-export-grill.md](file:///d:/POC/Safecore/golang/docs/rst-md-sphinx-authoring-and-export-grill.md)
- approved legacy-style PDF patterns meet the accepted near-exact parity target

### Phase 6: Sphinx Adapter Foundation

Goal:

- ingest legacy Sphinx value without surrendering the core architecture

Tasks:

- parse legacy project layout and source roots
- map Sphinx-Needs artifacts into SafeCore node/link model
- import legacy IDs and preserve mappings
- support compatibility parsing, migration diagnostics, and parity reference workflows without becoming the primary export engine
- preserve `toctree`-driven hierarchy for mixed-format documentation workspaces

Deliverables:

- `sphinx-adapter` MVP
- import mapping rules
- migration diagnostics

Exit criteria:

- a legacy Sphinx project can be analyzed and partially migrated into SafeCore-native structures
- mixed-format `rst` and `md` scope follows the stakeholder decisions and assumptions recorded in [rst-md-sphinx-authoring-and-export-grill.md](file:///d:/POC/Safecore/golang/docs/rst-md-sphinx-authoring-and-export-grill.md)

### Phase 7: Architecture Plugin

Goal:

- extend the graph into architecture and design artifacts

Tasks:

- implement PlantUML asset support
- implement image asset linking
- support architecture/design item nodes
- support requirement-to-architecture and architecture-to-design links
- support diagram preview and export integration

Deliverables:

- `arch` plugin MVP
- PlantUML and image support
- architecture/design trace links

Exit criteria:

- architecture content is first-class in the lifecycle graph

### Phase 8: Test Plugin

Goal:

- complete the first lifecycle loop into verification

Tasks:

- implement test-case entities
- support requirement-to-test and design-to-test links
- detect uncovered requirements
- support verification views and summaries

Deliverables:

- `test` plugin MVP
- verification trace coverage

Exit criteria:

- users can identify what is verified, what is not, and where coverage is weak

## 9. Development Standards

### 9.1 Architectural Rules

- core graph logic must not depend on Sphinx internals
- plugin boundaries must be explicit
- adapter code must be isolated from canonical model ownership
- frontend plugin views must consume stable backend contracts

### 9.2 Data Rules

- IDs are service-owned
- relationship types are explicit and typed
- document parsing is deterministic and testable
- hidden metadata must be rebuildable where practical

### 9.3 Export Rules

- exports must preserve governance value
- HTML/PDF output must not depend on exact Sphinx rendering parity
- export templates must be versioned and testable

## 10. Minimum Test Strategy

### Backend

- graph schema tests
- ID generation tests
- relationship validation tests
- duplicate and malformed ID tests
- gap detection tests
- import mapping tests for legacy Sphinx artifacts
- export model tests

### Frontend

- requirement form flows
- graph navigation flows
- gap and issue presentation
- search and aggregation interactions
- activity-bar extension contribution behavior
- left search/filter behavior
- center gap-result behavior
- right correction and inspector behavior
- hyperlink navigation from gap items to source documents
- PlantUML/image asset interactions

### End-to-End

- create stakeholder requirement
- derive system and software requirements
- link architecture and test artifacts
- surface a missing verification gap
- export governed HTML/PDF
- import legacy Sphinx sample project

## 11. Key Risks

### 11.1 Legacy Mapping Risk

Not all Sphinx-Needs patterns may map cleanly into the SafeCore-native model.

Mitigation:

- explicit mapping rules
- migration diagnostics
- manual review flows for ambiguous cases

### 11.2 Scope Risk

Attempting full requirements, architecture, design, testing, import, and export parity at once could dilute the first release.

Mitigation:

- deliver requirements and trace core first
- extend the same graph incrementally

### 11.3 Toolchain Risk

PlantUML, Sphinx, and PDF toolchains may introduce environment variability.

Mitigation:

- keep them behind adapters
- detect tool availability explicitly
- degrade gracefully with actionable diagnostics

## 12. Recommended First Coding Target

Start with:

- Phase 1
- Phase 2
- Phase 3

Before continuing major requirement UX work, explicitly refactor toward extension-owned contribution points described in [requirements-extension-grill.md](file:///d:/POC/Safecore/golang/docs/requirements-extension-grill.md).

For the next concrete coding step, execute the ordered work packages in [requirements-activity-implementation-backlog.md](file:///d:/POC/Safecore/golang/docs/requirements-activity-implementation-backlog.md) rather than adding more generic shell widgets.

Do not start with:

- full legacy parity
- advanced architecture plugin polish
- strict workflow gating
- broad marketplace plugin packaging

## 13. Final Recommendation

Build the SafeCore requirements workbench as a graph-first engineering platform with adapter compatibility.

The implementation sequence should be:

1. canonical graph core
2. requirements plugin
3. validation and gap engine
4. search and aggregation
5. governed export
6. Sphinx adapter
7. architecture plugin
8. test plugin

This sequence gives the user real production value early while preserving a clean foundation for later extensions.
