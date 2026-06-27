# Implementation Epics And Work Packages

## 1. Purpose

This document converts the approved SafeCore requirements-workbench design into implementation epics, work packages, dependency order, acceptance gates, and delivery risks.

It is the execution bridge between architecture documentation and actual coding.

This specification aligns with:

- [requirements-workbench-product-doc.md](file:///d:/POC/Safecore/golang/docs/requirements-workbench-product-doc.md)
- [requirements-workbench-development-plan.md](file:///d:/POC/Safecore/golang/docs/requirements-workbench-development-plan.md)
- [backend-package-structure-and-service-skeleton.md](file:///d:/POC/Safecore/golang/docs/backend-package-structure-and-service-skeleton.md)
- [backend-dto-contract.md](file:///d:/POC/Safecore/golang/docs/backend-dto-contract.md)
- [validation-engine-rules.md](file:///d:/POC/Safecore/golang/docs/validation-engine-rules.md)
- [id-service-and-allocation-flow.md](file:///d:/POC/Safecore/golang/docs/id-service-and-allocation-flow.md)

## 2. Delivery Strategy

The delivery strategy shall be:

- incremental
- backend-core first
- requirements-first before architecture and test plugins
- migration-safe for the existing desktop shell
- documentation-backed before deeper feature expansion

The first production milestone must focus on:

- canonical requirements capture
- immutable identity
- traceability graph core
- validation
- governed export
- Sphinx import foundation

This means:

- `requirements` is the first reference plugin
- `arch` and `test` extend the same core in later milestones

## 3. Delivery Principles

- do not rewrite the current workspace shell before the new workbench core proves stable
- do not start with Sphinx parity before SafeCore-native canonical behavior exists
- do not expose major frontend authoring UI before backend identity and validation services are trustworthy
- do not mix plugin runtime work with ad hoc feature wiring

## 4. Release Train Overview

Recommended release train:

- `R0`: backend foundations
- `R1`: requirements workbench MVP
- `R2`: architecture plugin and assets
- `R3`: test plugin and verification coverage
- `R4`: migration acceleration and advanced analysis

## 5. Epic Overview

Primary implementation epics:

- `E1`: backend skeleton and service container
- `E2`: canonical graph and persistence core
- `E3`: immutable identity and resolution core
- `E4`: requirements plugin and artifact lifecycle
- `E5`: structured Markdown authoring and reconciliation
- `E6`: validation and gap engine
- `E7`: search, graph query, and navigation
- `E8`: governed export pipeline
- `E9`: Sphinx adapter import foundation
- `E10`: frontend requirements workbench UX
- `E11`: architecture plugin
- `E12`: test plugin
- `E13`: migration tooling and advanced gap analysis

## 6. Epic `E1` Backend Skeleton And Service Container

### Goal

Create the package skeleton and composition root defined in [backend-package-structure-and-service-skeleton.md](file:///d:/POC/Safecore/golang/docs/backend-package-structure-and-service-skeleton.md).

### Work Packages

- `WP-E1-01`: add `internal/app/container.go`
- `WP-E1-02`: add `internal/app/services.go`
- `WP-E1-03`: add initial `internal/workbench` package tree
- `WP-E1-04`: split new DTO files in `internal/api`
- `WP-E1-05`: wire placeholder workbench facade into [app.go](file:///d:/POC/Safecore/golang/app/app.go)

### Dependencies

- none beyond current app state

### Exit Criteria

- code compiles with new package skeleton present
- no current workspace shell behavior regresses
- `main.App` can delegate to a workbench facade placeholder

## 7. Epic `E2` Canonical Graph And Persistence Core

### Goal

Implement canonical node and relationship persistence based on [traceability-graph-schema.md](file:///d:/POC/Safecore/golang/docs/traceability-graph-schema.md).

### Work Packages

- `WP-E2-01`: implement graph models
- `WP-E2-02`: implement JSON-backed graph repository
- `WP-E2-03`: implement node CRUD
- `WP-E2-04`: implement relationship CRUD
- `WP-E2-05`: implement upstream/downstream traversal
- `WP-E2-06`: implement graph query response shaping

### Dependencies

- `E1`

### Exit Criteria

- nodes and relationships persist in hidden SafeCore metadata
- graph queries can return typed nodes and relationships
- relationship legality hooks exist even if not all rules are active yet

## 8. Epic `E3` Immutable Identity And Resolution Core

### Goal

Implement the identity service defined in [id-service-and-allocation-flow.md](file:///d:/POC/Safecore/golang/docs/id-service-and-allocation-flow.md).

### Work Packages

- `WP-E3-01`: implement `node_key` generation
- `WP-E3-02`: implement counter store by `projectKey + typeCode`
- `WP-E3-03`: implement `public_id` allocation
- `WP-E3-04`: implement primary ID index and alias index
- `WP-E3-05`: implement visible ID resolution
- `WP-E3-06`: implement audit record writes

### Dependencies

- `E1`
- `E2` for persistence integration

### Exit Criteria

- concurrent allocations produce unique IDs
- aliases resolve correctly
- sequence gaps are preserved and not reused
- allocation audit records are persisted

## 9. Epic `E4` Requirements Plugin And Artifact Lifecycle

### Goal

Make `requirements` the first working domain plugin and reference implementation of the plugin contract.

### Work Packages

- `WP-E4-01`: implement plugin registry skeleton
- `WP-E4-02`: register requirement artifact kinds
- `WP-E4-03`: register requirement relationship kinds
- `WP-E4-04`: implement artifact create/update flows
- `WP-E4-05`: implement requirement forms or create commands
- `WP-E4-06`: expose Wails commands for artifact lifecycle

### Dependencies

- `E1`
- `E2`
- `E3`

### Exit Criteria

- customer, stakeholder, system, and software requirements can be created through backend APIs
- canonical IDs are allocated automatically
- requirement relationships are stored in the graph

## 10. Epic `E5` Structured Markdown Authoring And Reconciliation

### Goal

Implement the Markdown-first authoring model defined in [requirements-directive-syntax.md](file:///d:/POC/Safecore/golang/docs/requirements-directive-syntax.md).

### Work Packages

- `WP-E5-01`: implement block parser
- `WP-E5-02`: implement inline reference parser
- `WP-E5-03`: implement document parse DTO responses
- `WP-E5-04`: implement reconcile flow between source file and graph
- `WP-E5-05`: implement block insertion helpers for frontend integration

### Dependencies

- `E2`
- `E3`
- `E4`

### Exit Criteria

- structured artifact blocks are parsed reliably
- inline IDs and typed references resolve against graph identities
- reconciliation updates canonical artifacts without changing immutable IDs

## 11. Epic `E6` Validation And Gap Engine

### Goal

Implement the rule engine defined in [validation-engine-rules.md](file:///d:/POC/Safecore/golang/docs/validation-engine-rules.md).

### Work Packages

- `WP-E6-01`: implement validation engine shell
- `WP-E6-02`: implement identity rules
- `WP-E6-03`: implement artifact shape rules
- `WP-E6-04`: implement relationship legality rules
- `WP-E6-05`: implement traceability completeness rules
- `WP-E6-06`: implement Markdown directive rules
- `WP-E6-07`: implement validation DTO mapping and summaries

### Dependencies

- `E2`
- `E3`
- `E4`
- `E5`

### Exit Criteria

- minimum production rule set executes
- validation issues are returned with stable codes and severities
- suggested actions are available for at least core identity and relationship issues

## 12. Epic `E7` Search, Graph Query, And Navigation

### Goal

Support search and trace navigation across canonical artifacts.

### Work Packages

- `WP-E7-01`: implement artifact search over IDs, aliases, titles, and fields
- `WP-E7-02`: implement graph query filters and depth traversal
- `WP-E7-03`: implement query presets for orphans and unverified artifacts
- `WP-E7-04`: expose Wails query/search commands

### Dependencies

- `E2`
- `E3`
- `E4`
- `E6`

### Exit Criteria

- artifacts can be found by primary ID and alias
- upstream and downstream traversal works
- orphan and unverified presets return usable data

## 13. Epic `E8` Governed Export Pipeline

### Goal

Produce SafeCore-governed HTML/PDF outputs using canonical graph state.

### Work Packages

- `WP-E8-01`: implement export scope selection
- `WP-E8-02`: implement export-readiness validation gate
- `WP-E8-03`: implement HTML trace render model
- `WP-E8-04`: implement PDF export integration
- `WP-E8-05`: implement asset inclusion hooks
- `WP-E8-06`: implement export result diagnostics

### Dependencies

- `E2`
- `E4`
- `E6`
- `E7`

### Exit Criteria

- requirements export can run from canonical graph data
- export fails clearly when scope contains blocking validation errors
- generated output contains primary visible IDs and trace summaries

## 14. Epic `E9` Sphinx Adapter Import Foundation

### Goal

Implement the first safe migration path from legacy Sphinx/Sphinx-Needs content.

### Work Packages

- `WP-E9-01`: implement Sphinx project probing
- `WP-E9-02`: implement directive parser and mapper
- `WP-E9-03`: implement computed-value materialization
- `WP-E9-04`: implement legacy ID policy handling
- `WP-E9-05`: implement import diagnostics
- `WP-E9-06`: expose import commands

### Dependencies

- `E2`
- `E3`
- `E4`
- `E6`

### Exit Criteria

- real legacy `.rst` input can be probed
- supported directives map into canonical artifacts
- legacy IDs become primaries or aliases according to policy
- degraded mappings are reported explicitly

## 15. Epic `E10` Frontend Requirements Workbench UX

### Goal

Expose the new backend capabilities in the current Wails/Vue workbench without breaking existing shell behavior.

### Work Packages

- `WP-E10-01`: add frontend DTO bindings and typed API wrappers
- `WP-E10-02`: add requirement create/edit flows
- `WP-E10-03`: add validation panel or issue surfaces
- `WP-E10-04`: add graph-aware detail and navigation views
- `WP-E10-05`: add import and export entry points
- `WP-E10-06`: add in-app notifications for workbench operations

### Dependencies

- `E4`
- `E5`
- `E6`
- `E7`
- `E8`
- `E9`

### Exit Criteria

- users can create and inspect requirements from the desktop UI
- validation issues are visible without raw console-only inspection
- import/export flows are user-initiated from the workbench

## 16. Epic `E11` Architecture Plugin

### Goal

Extend the core with architecture and design artifacts plus PlantUML/image support.

### Work Packages

- `WP-E11-01`: register architecture and design artifact kinds
- `WP-E11-02`: register architecture relationships
- `WP-E11-03`: add asset handling for PlantUML and images
- `WP-E11-04`: add architecture views and commands
- `WP-E11-05`: connect architecture export support

### Dependencies

- `E4`
- `E5`
- `E6`
- `E8`

### Exit Criteria

- architecture items and design items exist on the same graph
- diagrams and images can be linked to lifecycle artifacts
- architecture plugin participates in validation and export

## 17. Epic `E12` Test Plugin

### Goal

Extend the core with verification artifacts and coverage behavior.

### Work Packages

- `WP-E12-01`: register test artifact kinds
- `WP-E12-02`: register verification relationships
- `WP-E12-03`: implement unverified and over-verified queries
- `WP-E12-04`: add test-oriented views and commands
- `WP-E12-05`: extend export for verification traceability

### Dependencies

- `E4`
- `E6`
- `E7`
- `E8`

### Exit Criteria

- test artifacts can verify requirements and design/architecture items
- unverified requirement reporting works
- verification trace appears in queries and exports

## 18. Epic `E13` Migration Tooling And Advanced Gap Analysis

### Goal

Improve production-readiness for legacy adoption and stakeholder review.

### Work Packages

- `WP-E13-01`: guided migration review UI
- `WP-E13-02`: identity repair tools
- `WP-E13-03`: impact analysis rules
- `WP-E13-04`: trace matrix and dashboard views
- `WP-E13-05`: policy profile editing and governance controls

### Dependencies

- `E9`
- `E10`
- `E11`
- `E12`

### Exit Criteria

- migration review is explainable and actionable
- dashboards expose meaningful coverage and gap data
- policy profiles can tighten release-grade validation behavior

## 19. Milestone Plan

### 19.1 Milestone `M1` Backend Core Ready

Includes:

- `E1`
- `E2`
- `E3`

Acceptance:

- package skeleton exists
- graph and ID services work end-to-end
- no regression in current workspace shell

### 19.2 Milestone `M2` Requirements Core MVP

Includes:

- `E4`
- `E5`
- `E6`
- `E7`

Acceptance:

- requirements can be created with immutable IDs
- Markdown blocks reconcile into graph state
- validation catches core issues
- search and trace navigation work

### 19.3 Milestone `M3` Governed I/O MVP

Includes:

- `E8`
- `E9`
- `E10`

Acceptance:

- governed export works for requirements scope
- Sphinx import foundation works on real legacy input
- desktop UI can drive core workbench flows

### 19.4 Milestone `M4` Full Lifecycle Extension

Includes:

- `E11`
- `E12`
- `E13`

Acceptance:

- architecture and test plugins extend the same graph
- migration assistance improves legacy adoption
- advanced coverage and gap analysis become available

## 20. Dependency Map

Critical path:

- `E1 -> E2 -> E3 -> E4 -> E5 -> E6 -> E7`
- `E6 + E7 -> E8`
- `E3 + E4 + E6 -> E9`
- `E4 + E5 + E6 + E7 + E8 + E9 -> E10`
- `E4 + E5 + E6 + E8 -> E11`
- `E4 + E6 + E7 + E8 -> E12`
- `E9 + E10 + E11 + E12 -> E13`

## 21. Recommended Coding Order

If implementation starts immediately, code in this order:

1. `E1`
2. `E2`
3. `E3`
4. `E4`
5. `E6` core identity and relationship rules
6. `E5`
7. `E7`
8. `E8`
9. `E9`
10. `E10`
11. `E11`
12. `E12`
13. `E13`

Reason:

- validation shell can start once graph and IDs exist
- authoring reconcile depends on stable identity and artifact handling
- export and import are safer after canonical validation exists

## 22. Suggested Team Slice

If work is split across streams:

- Stream A: backend core
  - `E1`
  - `E2`
  - `E3`
  - `E6`

- Stream B: requirements lifecycle
  - `E4`
  - `E5`
  - `E7`

- Stream C: migration and publishing
  - `E8`
  - `E9`
  - `E10`

- Stream D: lifecycle extensions
  - `E11`
  - `E12`
  - `E13`

## 23. Acceptance Gates

Each epic must pass four gates before being considered complete.

### 23.1 Gate A Architecture Conformance

- package placement follows the approved backend structure
- service boundaries are respected
- no critical shortcut bypasses the ID or graph service

### 23.2 Gate B Functional Acceptance

- epic-level behaviors work end-to-end
- acceptance criteria from the epic are demonstrated

### 23.3 Gate C Regression Safety

- current desktop workspace flows still work
- no unrelated shell behavior regresses

### 23.4 Gate D Testability

- focused automated tests or targeted verification exist where risk warrants them
- failure modes produce clear diagnostics

## 24. Risks By Epic

### 24.1 High Risk

- `E3` because identity mistakes are hard to repair later
- `E5` because document reconciliation can corrupt trust if unstable
- `E9` because legacy import ambiguity is real in Sphinx content

### 24.2 Medium Risk

- `E6` because rule overreach can make authoring frustrating
- `E8` because export often hides canonical data quality problems
- `E10` because UX can expose backend incompleteness too early

### 24.3 Lower Relative Risk

- `E1`
- `E2`
- `E7`

These are still important, but the conceptual uncertainty is lower.

## 25. Deferred Scope

Do not force these into the first requirements-core milestone:

- full third-party plugin marketplace
- complete Sphinx presentation parity
- complete trace matrix reporting suite
- advanced policy editor UX
- large-scale access control and publishing permissions

These are valid later, but they should not block the canonical core.

## 26. First Coding Sprint Recommendation

Recommended first coding sprint:

- implement `E1`
- implement `E2`
- start `E3`

Concrete sprint outcomes:

- new package skeleton exists
- graph models and repository exist
- ID service can allocate primary IDs
- Wails bridge compiles with the new workbench facade path

This is the safest first sprint because it builds the irreversible foundation before UX and migration complexity.

## 27. Definition Of Done For `R1`

`R1` should be considered done only when all of the following are true:

- requirements can be created natively with immutable IDs
- requirements can be linked in the canonical graph
- structured Markdown blocks can round-trip safely
- minimum validation rules run with stable issue codes
- search can find artifacts by ID and title
- governed export works for requirements scope
- Sphinx import foundation works on the current legacy sample set
- desktop UI exposes the basic flows without raw alerts or console-only dependency

## 28. Final Rule Summary

- implementation proceeds in epics, not ad hoc feature bursts
- backend core must land before plugin richness and migration depth
- requirements core is the first production slice
- architecture and test become extensions on the same canonical graph
- each epic must pass architecture, functional, regression, and testability gates

