# Requirements Workbench Product Document

## 1. Purpose

This document defines the target product for a production-ready SafeCore capability focused on requirements engineering, architecture/design traceability, validation, and governed export.

It describes a SafeCore-native solution that:

- captures stakeholder and customer requirements
- manages derived system and software requirements
- supports architecture and detailed design traceability
- supports test-case traceability and gap detection
- supports governed HTML and PDF output
- preserves compatibility with legacy Sphinx-based assets through adapters

This document combines:

- Product Requirements Document (PRD)
- Software Requirements Specification (SRS)
- System Architecture direction
- Product backlog
- Implementation roadmap
- Gap and risk analysis

## 2. Executive Summary

The target capability is not just a Markdown editor feature.

It is a dedicated engineering workbench inside SafeCore for:

- requirements capture
- lifecycle traceability
- architecture and design linkage
- verification coverage
- aggregation and gap detection
- governed publishing

The product shall use a SafeCore-native canonical model built on a unified typed traceability graph. Sphinx, Sphinx-Needs, PlantUML, and legacy `.rst` content shall remain important integration points, but they shall not define the internal product architecture.

The workbench shall be packaged as built-in first-party domain plugins on a shared plugin contract, with at least these plugin directions:

- `requirements`
- `arch`
- `test`
- `sphinx-adapter`

## 3. Product Vision

### 3.1 Vision Statement

Create a production-grade local engineering documentation workbench that unifies requirements, architecture, design, verification, traceability, and publishing in one coherent product while remaining filesystem-native and extension-ready.

### 3.2 Problem Statement

The legacy Sphinx project proves that the user workflow needs:

- structured requirement types
- trace links
- HTML output
- PDF output
- PlantUML support
- architecture/design/test documentation in one corpus

However, a Sphinx-first stack makes the desktop workbench overly dependent on Python toolchain semantics, legacy directive syntax, and external build behavior.

The new product must preserve the governance value of the old project while improving:

- interactive authoring
- automatic ID assignment
- proactive gap detection
- graph-based aggregation
- plugin extensibility
- production-grade workbench UX

## 4. Confirmed Product Decisions

The following decisions were explicitly locked during requirements grilling:

- Canonical model: SafeCore-native core, not Sphinx-native core
- Runtime placement: Go-native services for core plugin logic
- Adapter direction: external adapters for Sphinx, PlantUML, and related Python tooling
- Primary authoring format for new work: Markdown-first
- Legacy compatibility: `.rst` remains supported through adapter and migration tooling
- Identifier ownership: requirement and test IDs are auto-generated and immutable
- Data shape: one unified typed traceability graph for requirements, architecture, design, and tests
- Packaging model: built-in first-party domain plugins on a shared plugin contract
- Gap behavior: proactive validation and suggestions, not silent rewrites
- Export target: equivalent governed output, not exact pixel-level Sphinx clone
- Capture workflow: structured authoring plus guided forms
- Persistence model: filesystem documents plus hidden SafeCore metadata/index
- Architecture assets: PlantUML and linked images are both first-class
- First production milestone: requirements and trace core first, with `arch` and `test` extending the same graph in follow-up milestones

## 5. Product Scope

### 5.1 In Scope

- Stakeholder and customer requirement capture
- Derived system and software requirement management
- Automatic typed ID generation
- Unified traceability graph across lifecycle artifacts
- Guided forms plus document-based structured authoring
- Validation of missing, malformed, duplicate, or inconsistent trace links
- Requirement aggregation and gap detection
- Search and navigation by requirement ID and trace relationships
- Architecture plugin support for PlantUML and linked images
- Test plugin support for verification traceability
- HTML and PDF publishing with production-grade export quality
- Legacy Sphinx project import and export adapters
- Filesystem-native authoring with hidden SafeCore graph metadata

### 5.2 Explicitly Deferred

- Pixel-perfect reproduction of Sphinx/Furo/LaTeX visuals
- Marketplace-first third-party plugin distribution
- Database-first canonical storage
- Replacing every legacy Sphinx extension on day one
- Full multi-user governance workflow in v1
- Fully automated import of every custom RST pattern without review

## 6. Primary Stakeholders and Users

### 6.1 Primary Users

- systems engineers
- software engineers
- technical leads
- architecture owners
- verification and validation engineers
- technical writers maintaining governed engineering artifacts

### 6.2 Secondary Stakeholders

- customers and stakeholders submitting source requirements
- reviewers and approvers
- program and quality leads
- teams migrating legacy Sphinx assets into SafeCore

## 7. Core Domain Model

### 7.1 Unified Graph

The product shall maintain one unified typed traceability graph.

First-class node families shall include:

- customer requirement
- stakeholder requirement
- system requirement
- software requirement
- software architecture item
- detailed design item
- test case
- test result or verification artifact
- design asset or architecture asset
- document section or narrative artifact where needed

### 7.2 Relationship Types

The graph shall support typed links such as:

- derives-from
- refines
- satisfies
- allocates-to
- implements
- decomposes
- verifies
- impacts
- depends-on
- relates-to

### 7.3 Identifier Strategy

- IDs shall be generated automatically by the plugin
- IDs shall be immutable after assignment except through explicit controlled migration tooling
- IDs shall be typed and lifecycle-aware
- The product shall support prefixes appropriate for customer, system, software, architecture, design, and test artifacts
- The product shall preserve stable IDs across exports and cross-references

## 8. Functional Requirements

### 8.1 Capture

- The system shall support guided creation and editing forms for structured requirement records
- The system shall support structured authoring inside Markdown documents for lifecycle artifacts
- The system shall normalize both form-driven and document-driven content into the same canonical graph
- The system shall support capturing stakeholder and customer requirements without requiring users to manually manage core IDs

### 8.2 Authoring Formats

- The system shall treat Markdown as the preferred format for new production authoring
- The system shall support `.rst` inputs through compatibility adapters
- The system shall support migration workflows from legacy `.rst` and Sphinx-Needs content into SafeCore-native structures
- The system shall support inline and block-based structured authoring syntax for requirement and trace content

### 8.3 Traceability

- The system shall maintain a unified graph linking customer, system, software, architecture, design, and test artifacts
- The system shall provide forward and backward trace navigation
- The system shall support querying coverage by node type, project scope, and relationship type
- The system shall support trace matrices and relationship summaries as views or exports

### 8.4 Validation and Gap Detection

- The system shall proactively detect missing parent or child trace links
- The system shall detect orphan requirements, orphan architecture items, orphan design items, and orphan tests
- The system shall detect malformed, duplicate, or conflicting IDs
- The system shall detect missing verification coverage
- The system shall detect duplicate verification or duplicate implementation coverage where relevant
- The system shall suggest corrective actions without silently mutating content
- The system shall allow stricter workflow gates in future phases

### 8.5 Aggregation

- The system shall aggregate artifacts across documents within a workspace or project
- The system shall support filtered views by lifecycle stage such as customer, system, software, architecture, design, and test
- The system shall support summaries of missing coverage and impact relationships
- The system shall support requirement-centric, component-centric, and test-centric aggregations

### 8.6 Architecture Plugin

- The `arch` plugin shall support PlantUML text sources as first-class assets
- The `arch` plugin shall support linked and inline images as first-class referenced assets
- The `arch` plugin shall support linking diagrams to requirements, components, and design nodes
- The `arch` plugin shall support inline preview and governed export behavior for PlantUML-derived diagrams and images

### 8.7 Test Plugin

- The `test` plugin shall support test-case entities as first-class nodes
- The system shall support linking tests to requirements, design, and architecture items
- The system shall support identifying unverified requirements and tests with no linked requirement rationale

### 8.8 Sphinx Adapter

- The `sphinx-adapter` shall support importing legacy Sphinx project structure and relevant metadata
- The adapter shall support reading legacy `.rst` and Sphinx-Needs oriented content
- The adapter shall support using legacy Sphinx outputs as reference during migration
- The adapter may support governed export via legacy Sphinx in transitional phases, but SafeCore shall remain the canonical product core

### 8.9 Search and Navigation

- The system shall support search by ID, title, text, type, and relationship
- The system shall support quick navigation from a requirement to linked design, architecture, or test artifacts
- The system shall support graph-aware result groupings such as uncovered requirements or impacted tests

### 8.10 Publishing and Export

- The system shall support governed HTML export
- The system shall support governed PDF export
- The system shall support export templates appropriate for requirements and engineering documents
- The system shall preserve requirement IDs, trace links, section structure, diagrams, and linked assets in export output where applicable
- Export quality shall be production-grade and equivalent in governance value to the legacy Sphinx workflow
- Export fidelity shall not require an exact visual clone of Sphinx/Furo/LaTeX output

## 9. Non-Functional Requirements

### 9.1 Maintainability

- The plugin system shall keep domain logic separate from adapter logic
- The canonical graph model shall be owned by SafeCore core services, not by Sphinx adapter code
- Plugin boundaries shall be explicit so future domain plugins can reuse shared graph, validation, and export services

### 9.2 Performance

- The system shall keep graph queries and validation responsive for normal engineering workspaces
- The hidden metadata/index model shall avoid full reparsing of all files for every interaction where practical

### 9.3 Reliability

- Files shall remain human-readable and editable on disk
- Hidden metadata shall be rebuildable or reconcilable from source artifacts where practical
- Export failures shall not corrupt source artifacts or canonical graph data

### 9.4 Security

- Plugin execution shall not allow arbitrary unsafe document execution
- External adapters shall run behind controlled interfaces
- Filesystem access shall remain path-safe

## 10. System Architecture Direction

### 10.1 Core Principle

SafeCore shall own the canonical engineering knowledge model.

Sphinx and similar tools shall be integration surfaces, not product-defining runtime dependencies.

### 10.2 Recommended Components

- SafeCore workbench shell
- plugin host and plugin registry
- graph service
- ID service
- validation and gap engine
- authoring and form service
- export orchestration service
- search and query service
- Sphinx adapter
- PlantUML adapter
- document parser layer

### 10.3 Persistence

- Human-authored documents remain as Markdown and supported legacy files
- Hidden workspace metadata stores graph index, plugin state, caches, and export metadata
- The hidden metadata area shall reconcile with source artifacts instead of replacing them

## 11. Product Backlog

### P0

- P0-01: SafeCore-native typed traceability graph
- P0-02: auto-generated immutable typed IDs
- P0-03: structured requirement capture forms
- P0-04: Markdown directive-based requirement authoring
- P0-05: validation engine for duplicates, malformed IDs, and missing links
- P0-06: search and navigation by ID and trace graph
- P0-07: governed HTML/PDF export for requirements and traceability
- P0-08: legacy Sphinx import adapter foundation

### P1

- P1-01: architecture plugin with PlantUML and image support
- P1-02: test plugin with verification traceability
- P1-03: coverage dashboards and trace matrices
- P1-04: guided migration tools from `.rst` and Sphinx-Needs structures
- P1-05: advanced gap suggestions and impact analysis

### P2

- P2-01: stricter workflow gates and review states
- P2-02: richer plugin packaging and extension tooling
- P2-03: enterprise publishing and multi-user governance enhancements

## 12. Risks and Gaps

### 12.1 Migration Risk

Legacy Sphinx content may contain patterns that do not map cleanly into the new canonical model.

Impact:

- migration complexity
- transitional export compromises
- partial manual cleanup

### 12.2 Scope Explosion Risk

Requirements, architecture, design, verification, graph analytics, and export can become a product family rather than a single feature.

Impact:

- delivery delays
- weak first release if everything is attempted at once

Mitigation:

- deliver requirements and trace core first
- extend the same graph into `arch` and `test`

### 12.3 Plugin Boundary Risk

If the Sphinx adapter leaks into core domain logic, the architecture will become difficult to evolve.

Mitigation:

- strict adapter boundaries
- shared core services owned by SafeCore

## 13. Recommended Release Strategy

### Milestone 1

Deliver the requirements and traceability core:

- auto IDs
- guided capture
- Markdown structured authoring
- unified graph
- validation
- gap detection
- search
- governed HTML/PDF export
- Sphinx import foundation

### Milestone 2

Extend the same graph with:

- `arch` plugin
- PlantUML and image support
- architecture/design trace views

### Milestone 3

Extend further with:

- `test` plugin
- verification coverage
- richer trace matrices
- impact and completeness reporting

## 14. Final Recommendation

Build this as a SafeCore-native engineering knowledge platform with adapter compatibility, not as a desktop wrapper around a Python documentation stack.

The winning architecture is:

- canonical graph in SafeCore
- Go-native core services
- Markdown-first future authoring
- adapter-based Sphinx compatibility
- built-in domain plugins for requirements, architecture, and testing

