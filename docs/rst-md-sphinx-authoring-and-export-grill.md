# RST And Markdown Authoring Plus Sphinx-Like Export Grill

## 1. Purpose

This document grills the development requirements for adding:

- mixed `rst` and `md` documentation support
- Sphinx-like structured engineering documentation behavior
- governed web export
- governed PDF export
- transitional compatibility with the existing Sphinx and Sphinx-Needs project

This is a development-planning document, not an implementation note.

It captures:

- confirmed baseline facts from the current legacy Sphinx project
- product and engineering requirements
- architecture direction
- backlog and roadmap
- risks, assumptions, and unresolved stakeholder decisions

## 2. Why This Phase Is Needed

The current SafeCore workbench already has:

- Markdown authoring
- graph-backed lifecycle artifacts
- requirements dashboards
- validation and gap analysis foundations

However, the legacy documentation stack under `d:\POC\Safecore\golang\sphinx\` proves the target capability is broader than simple Markdown preview or PDF printing.

The legacy stack currently depends on:

- mixed `rst` source structure
- `sphinx_needs`
- `sphinxcontrib.plantuml`
- theme customization
- custom warning logic
- custom filter logic
- summary pages and generated reports
- LaTeX/PDF configuration
- generated `needs.json`
- optional `docxbuilder`

Therefore the new SafeCore requirement is not:

- "open `.rst` files and print them"

It is:

- "support a governed engineering documentation workflow across `rst` and `md`, with SafeCore-native ownership of canonical data, while preserving migration and publishing value from the legacy Sphinx workflow"

## 3. Evidence From The Legacy Project

The current Sphinx project already demonstrates these real requirements:

- `conf.py` enables `sphinx_needs`, PlantUML, theme assets, HTML configuration, and `pdflatex`-based PDF settings.
- `needs_conf.py` defines custom need types such as `fea`, `req`, `spec`, `impl`, and `test`.
- `needs_conf.py` defines extra fields such as `variant`, `component`, `req_type`, `is_agreed`, and `testing_phase`.
- `needs_conf.py` defines extra links such as `checks` and `triggers`.
- `needs_conf.py` uses dynamic expressions like `[[copy("id")]]`, custom warnings, and layout definitions.
- `filter_file.py` contains custom report/filter logic for different engineering artifact families.
- The source tree uses chaptered `toctree`-style organization for features, requirements, and validation/testing.
- The project already relies on generated HTML, JSON, and LaTeX/PDF build outputs as governed artifacts.

## 4. Product Goal

SafeCore shall support a production-grade documentation workflow that can:

- work with both `md` and `rst` sources in the same workspace
- preserve Sphinx-era governance value
- support structured requirement, design, architecture, and test content
- produce governed web and PDF outputs
- remain SafeCore-native in canonical modeling, validation, and export orchestration

## 5. Confirmed Architecture Boundaries

These constraints are already locked and remain valid:

- SafeCore core owns the canonical graph, validation rules, IDs, queries, and export gating.
- The `requirements`, `arch`, and `test` domains remain extension-owned experiences.
- Sphinx compatibility must remain behind adapters and must not become the core runtime truth.
- Markdown remains an important native authoring model, but `rst` is also a first-class editable format in the first delivery.
- Export shall be SafeCore-native in the first delivery, not Sphinx-first.
- Export quality must be governance-correct and visually near-exact to the accepted legacy output for approved release templates.
- the documentation capability shall behave as an independent SafeCore-owned IDE/workbench direction, not as a thin Sphinx shell

## 5.1 Locked Product Decisions

The following stakeholder decisions are now explicitly locked for the documentation direction:

- primary day-to-day authoring model: `rst` first
- compatibility mode: import plus export bridge when explicitly needed
- documentation UX placement: dedicated `Documentation` activity
- hierarchy source of truth: `rst` `toctree` first
- publishing UX: right-side publish panel
- workspace schema ownership: workspace-local configuration
- schema editing location: Explorer `Model` area at the bottom, exposed as editable configuration entries
- schema persistence style: key-value properties file

These decisions intentionally shift the scope away from a Markdown-first compatibility tool and toward a native engineering documentation IDE with Sphinx-compatible bridges.

## 6. Critical Requirement Gaps To Resolve

The following are the main gaps that must be explicitly decided before implementation starts.

### 6.1 RST Support Mode

Decision:

- `rst` shall be supported as a first-class editable authoring format in the first delivery.

Impact:

- dual authoring model in the editor
- stronger parser and preview requirements
- wider validation and export coverage
- higher initial delivery scope

Additional implication:

- `rst` is not only a migration input or preview format; it is the primary source language for production authoring in this scope

### 6.2 Export Engine Strategy

Decision:

- governed web and PDF export shall be SafeCore-native from the first delivery.

Impact:

- higher initial renderer scope
- stronger need for explicit template, layout, and asset models
- less tolerance for incomplete export behavior hidden behind transitional tooling

### 6.3 Summary Page Semantics

Unresolved question:

- Are Sphinx summary constructs like `needtable` preserved as authored files, derived views, or generated export sections?

Recommended default:

- treat them as derived report/view definitions
- allow export materialization without making them canonical graph nodes

### 6.4 Mixed Workspace Behavior

Unresolved question:

- Can one workspace contain both native SafeCore Markdown and legacy Sphinx `rst` sources with shared traceability?

Recommended default:

- yes, but with explicit provenance and compatibility diagnostics

Locked interpretation:

- mixed workspaces are allowed, but the publishing and navigation model is anchored by `rst`/`toctree` structure first where present

### 6.5 PDF Fidelity Target

Decision:

- PDF acceptance target is near-exact clone parity with the current accepted legacy output.

Impact:

- title-page, watermark, header, footer, spacing, TOC, and asset layout must be modeled precisely
- export template regression testing becomes mandatory
- scope and schedule risk increase significantly

## 7. Assumptions

These assumptions are used for planning until stakeholders override them:

- the workspace remains filesystem-native
- the application remains local-first and desktop-first
- both `md` and `rst` files may appear in the same workspace tree
- both `md` and `rst` files are editable in the workbench
- graph identity and traceability remain independent from source syntax
- export must preserve IDs, section hierarchy, trace references, images, and diagrams where supported
- PDF and web export must be deterministic and reviewable
- unsupported Sphinx dynamics must surface diagnostics rather than silently disappearing
- governed export is produced by SafeCore-native pipelines
- PDF acceptance requires very high visual parity, not only semantic parity

## 8. PRD

### 8.1 Vision

Create a SafeCore documentation and publishing capability that gives engineering teams a Sphinx-like governed documentation outcome, supports first-class editing of both `rst` and `md`, and reproduces accepted legacy publishing behavior while moving the canonical logic, traceability, and lifecycle intelligence into SafeCore.

This capability should feel like a ready-to-use independent engineering documentation IDE inside SafeCore, not like a fallback export utility.

### 8.2 Target Users

- requirements engineers
- systems and software engineers
- architecture and design owners
- test and validation engineers
- technical documentation maintainers
- migration owners moving legacy Sphinx projects into SafeCore

### 8.3 Primary Use Cases

1. Open a workspace containing both `rst` and `md` documents.
2. Navigate chapter, section, and artifact structure using `rst` `toctree` semantics as the primary hierarchy source.
3. Parse requirements, specs, tests, diagrams, and references from both source formats.
4. Validate missing traceability, unresolved references, unsupported adapter semantics, and export readiness.
5. Publish governed web output for review and browsing.
6. Publish governed PDF output for release or audit use.
7. Migrate legacy Sphinx projects into SafeCore-native structures incrementally instead of by big-bang rewrite.

## 8.5 UI Correction Baseline

The first corrected UI model for this capability shall be:

- a dedicated `Documentation` activity in the left activity bar
- left region for document tree, chapter navigation, `toctree` hierarchy, and quick structure search
- center region for source authoring, rendered preview, and structure-aware navigation
- right region for publish, export validation, output profile selection, and release actions
- Explorer remains file-first, but the `Model` section at the bottom exposes documentation schema/config entries
- schema config is shown as editable key-value style project configuration, not hidden behind a heavy admin-only UI

This is a UI correction requirement, not a later enhancement.

### 8.4 Success Metrics

- mixed-format workspace indexing and editing succeeds on representative legacy projects
- at least 90 percent of legacy directive/value patterns map without manual file-by-file repair in pilot scope
- web export reproduces document hierarchy, IDs, and cross-reference behavior for pilot documents
- PDF export is accepted for governed review and visual parity review in pilot scope
- unresolved compatibility gaps are reported as actionable diagnostics
- no core graph or ID ownership leaks into adapter-specific code

## 9. SRS

### 9.1 Functional Requirements

#### FR-1 Source Discovery

- The system shall detect both `md` and `rst` files within the workspace.
- The system shall discover Sphinx-style structure from `toctree`-oriented chapter files where present.
- The system shall index source roots, chapter order, and section hierarchy for both authoring and export.
- The system shall allow both `md` and `rst` files to be opened and edited directly inside the SafeCore workbench.
- The system shall treat `rst` `toctree` structure as the primary hierarchy source where defined by the workspace.

#### FR-2 Mixed Parser Layer

- The system shall provide a document parsing layer with pluggable syntax adapters.
- The system shall parse SafeCore-native Markdown directives and references.
- The system shall parse supported Sphinx and Sphinx-Needs directives from `rst`.
- The system shall preserve file, section, and artifact provenance for parsed results.
- The system shall provide preview behavior for both `md` and `rst` that is accurate enough for author review before governed export.

#### FR-3 Structured Artifact Extraction

- The system shall extract lifecycle artifacts from Markdown directive blocks.
- The system shall extract lifecycle artifacts from supported `rst` directives such as `fea`, `req`, `spec`, `impl`, `test`, and fallback `need`.
- The system shall map extracted artifacts into the SafeCore canonical graph through adapter rules.

#### FR-4 Field And Dynamic Value Handling

- The system shall interpret supported Sphinx custom fields such as `variant`, `component`, `req_type`, `is_agreed`, and `testing_phase`.
- The system shall evaluate resolvable dynamic expressions such as `[[copy(...)]]` during compatibility import or compatibility parse flows.
- The system shall emit diagnostics when dynamic expressions cannot be resolved deterministically.

#### FR-5 Link And Reference Handling

- The system shall interpret supported legacy links such as `links`, `checks`, and `triggers`.
- The system shall map weak or ambiguous relations through explicit mapping rules and diagnostics.
- The system shall preserve narrative cross-references and section navigation in exported output.

#### FR-6 Summary And Report Pages

- The system shall support Sphinx-like summary pages as derived views or export sections.
- The system shall support report generation for requirement summaries, test summaries, and coverage summaries.
- The system shall not treat layout-only report pages as first-class graph truth unless explicitly configured.

#### FR-7 Asset Support

- The system shall support PlantUML and linked image assets across mixed-format projects.
- The system shall preserve diagram and image references in web and PDF export where policy allows.

#### FR-8 Web Export

- The system shall support governed web export from selected document scopes.
- The system shall preserve chapter order, section hierarchy, IDs, and cross-references in web output.
- The system shall support branded themes or templates without binding the product to one Sphinx theme implementation.
- The system shall allow compatibility-oriented web export/import bridging when explicitly requested by the user.

#### FR-9 PDF Export

- The system shall support governed PDF export from selected document scopes.
- The system shall support chapter bundles, ordered sections, and table of contents.
- The system shall preserve IDs, visible trace references, diagrams, and linked assets where supported.
- The system shall support export-readiness validation before PDF generation.
- The system shall support near-exact visual parity for approved legacy PDF patterns in the first delivery scope.

#### FR-10 Export Engine Boundary

- The system shall use a SafeCore-native export engine for governed web and PDF publishing.
- Compatibility adapters may contribute parsing, migration, and reference behavior, but shall not be the primary production export engine.

#### FR-11 Diagnostics

- The system shall report unsupported directives, unresolved dynamic values, dead links, and degraded mappings.
- The system shall report export-readiness issues before allowing governed export.
- Diagnostics shall identify file path, line or section, severity, and recommended action.

#### FR-12 Workspace UX

- The system shall show mixed-format documents in the file explorer.
- The system shall provide explicit open behavior for source, preview, and requirements analysis.
- The system shall expose publish/export entry points without forcing users to leave the SafeCore workbench.
- The system shall provide a dedicated `Documentation` activity rather than burying documentation management only inside the generic Explorer.
- The system shall surface workspace documentation schema entries in the Explorer `Model` section as editable key-value configuration content.
- The system shall provide a right-side publish panel for web/PDF publishing, export-readiness checks, and profile selection.

### 9.2 Non-Functional Requirements

#### NFR-1 Maintainability

- Parsing, canonical graph logic, and export rendering shall remain separate modules.
- Adapter code shall not own graph semantics or ID policy.
- dual-format editing support shall not duplicate export or graph business rules across syntax-specific code paths

#### NFR-2 Reliability

- Export failures shall not corrupt source documents or graph metadata.
- Compatibility parsing shall fail gracefully with diagnostics.
- editing one source format shall not silently damage structure or semantics required for mixed-format publishing

#### NFR-3 Performance

- Mixed workspace indexing shall remain responsive on normal engineering repositories.
- Export pipelines shall support incremental or scoped publishing where practical.

#### NFR-4 Determinism

- The same input scope and configuration shall produce repeatable web and PDF output.
- approved legacy PDF patterns shall have regression-verifiable parity baselines

#### NFR-5 Toolchain Control

- External tool dependencies such as PlantUML shall be explicitly detected and versioned.
- Missing external dependencies shall produce actionable diagnostics rather than silent export degradation.

## 10. System Architecture

### 10.1 Recommended Components

- document discovery service
- syntax adapter layer
- Markdown parser adapter
- RST and Sphinx compatibility adapter
- workspace documentation schema service
- canonical graph reconciliation service
- export document model builder
- web export renderer
- PDF export renderer
- transitional Sphinx export adapter
- asset resolver for PlantUML and images
- export-readiness validator
- publish command orchestration layer

### 10.2 Canonical Flow

1. Discover workspace documents and config roots.
2. Parse `md` and `rst` through syntax-specific adapters.
3. Normalize extracted artifacts, sections, and references into canonical intermediate structures.
4. Reconcile canonical structures into SafeCore graph and export model.
5. Run validation and export-readiness checks.
6. Render governed web or PDF output.
7. Record export metadata and diagnostics under hidden workspace state.

### 10.3 Storage Direction

- authored files remain on disk in native source format
- `.safecore` stores graph state, compatibility cache, export metadata, and publish state
- export artifacts write to workspace-scoped output folders
- workspace documentation schema persists as a workspace-owned key-value configuration artifact visible from the Explorer `Model` section

## 11. Risks

### 11.1 Semantic Drift Risk

Sphinx behavior may encode meaning in theme/layout/config combinations, not only in source files.

Impact:

- migration ambiguity
- export mismatch

Mitigation:

- configuration-aware adapters
- explicit degraded mapping diagnostics

### 11.2 Toolchain Explosion Risk

Supporting direct `rst`, native Markdown, web export, PDF export, PlantUML, and near-exact legacy-parity expectations can create a fragile toolchain matrix.

Mitigation:

- strict adapter boundaries
- phased delivery
- explicit dependency detection
- export template regression baselines

### 11.3 Scope Explosion Risk

Trying to fully clone Sphinx, LaTeX, Furo, and every extension while also delivering first-class mixed-format editing will delay usable delivery.

Mitigation:

- define acceptance-scoped parity targets
- ship high-value parity first
- isolate non-essential extension parity

## 12. Product Backlog

| ID | Story | Priority | Points |
|---|---|---:|---:|
| DOC-01 | As a user, I want mixed `md` and `rst` file discovery so one workspace can contain legacy and native documentation. | P0 | 5 |
| DOC-02 | As a user, I want `rst` and Sphinx-Needs directives parsed into SafeCore graph artifacts so traceability works across legacy content. | P0 | 8 |
| DOC-03 | As a user, I want `rst` `toctree` hierarchy preserved as the primary book structure so web and PDF outputs follow engineering document order. | P0 | 5 |
| DOC-04 | As a user, I want governed web export so I can browse released documentation without the authoring shell. | P0 | 8 |
| DOC-05 | As a user, I want governed PDF export so I can issue review and release-ready documents. | P0 | 8 |
| DOC-06 | As a user, I want export-readiness diagnostics so publishing blocks unresolved structural problems early. | P0 | 5 |
| DOC-07 | As a migration owner, I want Sphinx config, custom fields, and dynamic values evaluated or flagged so import quality is explicit. | P0 | 8 |
| DOC-08 | As a user, I want a dedicated `Documentation` activity with a right publish panel so documentation work feels like a ready-to-use tool, not a hidden export flow. | P0 | 5 |
| DOC-09 | As a user, I want workspace schema config exposed in the Explorer `Model` section as key-value properties so prefixes, suffixes, and trace types are handy when needed. | P0 | 5 |
| DOC-10 | As a user, I want PlantUML and image assets preserved in mixed-format export so architecture documents remain usable. | P1 | 5 |
| DOC-11 | As a user, I want summary/report pages equivalent to Sphinx summary outputs so lifecycle review packages remain familiar. | P1 | 5 |
| DOC-12 | As an admin, I want export templates and branding profiles so different programs can publish governed outputs consistently. | P2 | 5 |

## 13. Implementation Roadmap

### Phase A: Requirement Baseline And Compatibility Profile

- lock `rst`-first editing behavior and workspace schema ownership
- define compatibility matrix for directives, fields, links, and assets
- define export equivalence criteria
- define dedicated Documentation activity and right publish panel responsibilities

### Phase B: Mixed Source Discovery And Parse Foundation

- add `rst` discovery beside Markdown
- add syntax adapter abstraction
- parse chapter order and section structure
- parse and honor `toctree` hierarchy as the primary document order source
- surface compatibility diagnostics

### Phase C: Canonical Reconciliation

- normalize parsed `rst` and `md` artifacts into the graph
- preserve provenance, aliases, and degraded mapping notes
- extend validation and query surfaces for mixed-format sources
- bind workspace schema key-value configuration into parser, validation, and export policy

### Phase D: Web Export MVP

- build export document model
- render governed HTML/web output
- preserve chapter order, TOC, IDs, and cross-references

### Phase E: PDF Export MVP

- build print-oriented export pipeline
- support chapter bundle export and TOC
- preserve diagrams and assets where supported

### Phase F: Transitional Sphinx Adapter And Parity Hardening

- read legacy config and generated outputs more deeply
- support fallback/transitional export comparison
- close top migration and parity gaps

## 14. Open Decisions Requiring Stakeholder Validation

These decisions remain unresolved and should be answered before implementation starts.

1. Should web export be a static HTML package, a local served site, or both?
2. Are Sphinx summary pages treated as authored content, generated reports, or mixed mode?
3. Is DOCX export part of scope now, given the observed `docxbuilder` dependency, or explicitly deferred?

## 15. Recommended Immediate Next Development Slice

Do not jump straight to implementation.

Start with a bounded planning-and-probing slice:

1. define the mixed-source editor and parser contract
2. define the native export document model with parity checkpoints
3. define the compatibility matrix for legacy directives, fields, layouts, warnings, and summary pages
4. define the publish pipeline entry points and export-readiness gates
5. define regression baselines for approved legacy PDF patterns

## 16. Final Recommendation

Build this capability as:

- SafeCore-native canonical graph and validation
- mixed-source first-class editing support for `md` and `rst`
- governed SafeCore-owned export orchestration
- Sphinx compatibility for parsing and migration where strictly needed

Do not build it as:

- a thin desktop shell around the existing Python Sphinx toolchain
- an uncontrolled full-Sphinx reimplementation without scoped parity targets
- an uncontrolled mix of parser, graph, and export responsibilities
