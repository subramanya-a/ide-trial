# Sphinx Adapter Mapping Specification

## 1. Purpose

This document defines how the SafeCore `sphinx-adapter` maps legacy Sphinx and Sphinx-Needs content into the SafeCore canonical graph.

It covers:

- source discovery
- directive mapping
- field mapping
- relationship mapping
- computed value handling
- summary and table handling
- ID migration and alias rules
- unsupported or degraded cases

This mapping specification is based on the actual legacy patterns found in:

- [conf.py](file:///d:/POC/Safecore/golang/sphinx/Docs/source/conf.py)
- [needs_conf.py](file:///d:/POC/Safecore/golang/sphinx/Docs/source/needs_conf.py)
- the existing `.rst` source structure under `d:\POC\Safecore\golang\sphinx\Docs\source\root`

## 2. Adapter Role

The `sphinx-adapter` is an adapter plugin, not a canonical domain owner.

Its job is to:

- read legacy Sphinx content
- interpret supported Sphinx-Needs constructs
- map them into SafeCore canonical nodes and relationships
- preserve legacy identity where practical
- report ambiguity and degraded mappings explicitly

It must not:

- redefine the canonical graph model
- bypass the immutable ID service
- make Sphinx semantics the internal SafeCore truth

## 3. Source Discovery Model

### 3.1 Input Roots

The adapter shall inspect:

- source `.rst` content
- Sphinx config files
- Sphinx-Needs config
- generated outputs when useful for migration diagnostics

Primary roots:

- `Docs/source/conf.py`
- `Docs/source/needs_conf.py`
- `Docs/source/root/**/*.rst`

Secondary reference roots:

- `Docs/build/html/needs.json`
- `Docs/build/json/needs.json`
- `Docs/build/latex/`

### 3.2 Parsing Priority

Recommended priority:

1. source `.rst` and config files
2. `needs.json` generated output if available
3. HTML/JSON/LaTeX output only for diagnostics or fallback reference

## 4. Legacy Directive Mapping

The adapter shall support the following legacy Sphinx-Needs directives discovered in the existing project.

| Legacy Directive | Legacy Meaning | SafeCore Artifact Kind | Default Type Code Direction |
|---|---|---|---|
| `.. fea::` | Feature or stakeholder feature | `stakeholder_requirement` | `STK` |
| `.. req::` | Requirement | `system_requirement` or `software_requirement` based on context and fields | `SYS` or `SWE1` |
| `.. spec::` | Specification or implementation-oriented design/spec item | `architecture_item` or `design_item` depending on mapping rule | `SWE2` or `SWE3` |
| `.. test::` | Test case or verification item | `test_case` | `SWE5`, `SWE6`, or `TEST` |
| `.. need::` | Generic need | context-dependent fallback | project policy dependent |

## 5. Context-Aware Node Mapping

### 5.1 File-Path Context

The adapter shall use file-path and folder context to refine legacy node kind mapping.

Examples from the current legacy tree:

- files under `02_requirements-specification/system/` map `req` toward `system_requirement`
- files under `02_requirements-specification/software/` map `req` toward `software_requirement`
- files under `03_detail-design/` map `spec` toward `design_item`
- files under `04_arch-implementation-guide/` map `spec` or related items toward `architecture_item`
- files under `05_unit-component-testing/05_UT/` map `test` toward unit verification or `SWE5`
- files under `06_CT/`, `07_IT/`, or acceptance/integration folders map `test` toward integration-level verification or `SWE6`

### 5.2 Fallback Rule

If no reliable context exists:

- `req` defaults to `software_requirement`
- `spec` defaults to `design_item`
- `test` defaults to `test_case`
- ambiguity must be reported in import diagnostics

## 6. Field Mapping Rules

The adapter shall map legacy Sphinx-Needs options into SafeCore canonical fields.

### 6.1 Core Sphinx Fields

| Legacy Field | SafeCore Target |
|---|---|
| `:id:` | legacy visible ID, preserved as primary or alias |
| `:status:` | `status` |
| directive title | `title` |
| block body | authored body content |
| `:tags:` | `tags[]` |
| `:links:` | typed relationship candidates, initially mapped to `relates_to` unless a stronger rule applies |

### 6.2 Custom Fields From `needs_conf.py`

| Legacy Field | SafeCore Target |
|---|---|
| `:introduced:` | `fields.introduced` |
| `:updated:` | `fields.updated` |
| `:impacts:` | `fields.impacts` or candidate `impacts` relationships |
| `:variant:` | `fields.variant` |
| `:comment:` | `fields.comment` |
| `:req_type:` | `fields.req_type` and mapping hint for artifact classification |
| `:component:` | `fields.component` |
| `:is_agreed:` | `fields.is_agreed` |
| `:testing_phase:` | `fields.testing_phase` and test-level classification hint |

## 7. Relationship Mapping Rules

### 7.1 Legacy `links`

Legacy `:links:` values are weakly typed in the current project.

Mapping rule:

- if a stronger typed relation cannot be inferred, map legacy `links` to `relates_to`
- keep original link source in migration diagnostics

### 7.2 Legacy Extra Links

From `needs_conf.py`, the adapter shall map:

- `checks` -> `verifies`
- `triggers` -> `impacts` or adapter-specific degraded relation depending on target semantics

### 7.3 Invalid or Dead Links

Examples such as `DEAD_LINK` must:

- not create canonical dangling relationships silently
- produce import diagnostics
- optionally preserve unresolved text reference metadata for review

## 8. Computed and Dynamic Sphinx Value Handling

The legacy project uses dynamic constructs such as:

- `[[copy("status", "REQ_SW_002")]]`
- `[[copy("id")]]`
- copied `links`
- copied `tags`
- copied `variant`

### 8.1 SafeCore Rule

Dynamic Sphinx expressions are not part of the native SafeCore authoring model.

During import:

- expressions must be evaluated if resolvable
- resolved values must be materialized into explicit canonical field values
- unresolved expressions must generate diagnostics and degraded import output

### 8.2 Example

Legacy:

```rst
:status: [[copy("status", "REQ_SW_002")]]
```

SafeCore import:

- evaluate source node `REQ_SW_002`
- resolve actual status
- store explicit `status: open` or other resolved value
- record that the field came from imported computed origin

## 9. Identity Mapping Rules

The adapter must follow the immutable ID specification.

### 9.1 Primary Rule

Legacy `:id:` values are not automatically canonical forever.

They may become:

- primary `public_id`, or
- alias only

depending on policy and collision checks.

### 9.2 Recommended Default

Recommended import default:

- preserve unique and policy-compatible legacy IDs as aliases at minimum
- allocate new SafeCore-compliant `public_id` where the project has adopted the new typed project-scoped format

Example:

```text
legacy id: REQ_SW_001
new primary: BCU-SWE1-000001
alias: REQ_SW_001
```

### 9.3 Alternative Transitional Policy

For migration-light projects, the adapter may keep the legacy ID as primary until governance migration is explicitly requested.

## 10. Summary Directive Handling

The existing project uses `.. needtable::` summary pages.

SafeCore mapping rule:

- `needtable` does not map to first-class canonical nodes
- it maps to derived report or view definitions
- the adapter should capture summary-page intent and report filters where possible

Examples:

- requirement summary views
- test summary views
- feature summary views

## 11. File-to-Domain Mapping Profile

Recommended initial mapping profile for the current legacy tree:

| Path Pattern | Preferred SafeCore Interpretation |
|---|---|
| `0C_verification/01_sys-sw-features-specification/` | stakeholder or feature-origin requirements |
| `0C_verification/02_requirements-specification/system/` | system requirements |
| `0C_verification/02_requirements-specification/software/` | software requirements |
| `0C_verification/03_detail-design/` | design items |
| `0C_verification/04_arch-implementation-guide/` | architecture items |
| `0D_validation/05_unit-component-testing/05_UT/` | unit test artifacts |
| `0D_validation/05_unit-component-testing/06_CT/` | component test artifacts |
| `0D_validation/07_integration-acceptance-quality-testing/07_IT/` | integration test artifacts |
| `0D_validation/07_integration-acceptance-quality-testing/07_AT_QT/` | acceptance or quality verification artifacts |

## 12. PlantUML and Image Mapping

The adapter shall detect PlantUML and image references where present in the Sphinx project.

Mapping rules:

- PlantUML source files or referenced diagrams become `diagram_asset`
- linked images become `image_asset`
- references from architecture or design documents become `documents` relationships or plugin-specific asset links

## 13. Unsupported or Degraded Cases

The adapter must explicitly report cases such as:

- custom Sphinx functions that cannot be resolved
- ambiguous generic `need` nodes
- dead links
- conflicting legacy IDs
- missing source files
- custom layout-only constructs that affect presentation but not canonical meaning

These must produce import diagnostics, not silent data loss.

## 14. Import Output Contract

The adapter should return:

- created or updated canonical nodes
- created or updated canonical relationships
- alias mappings
- unresolved references
- degraded mappings
- ambiguity warnings
- suggested review actions

## 15. Worked Examples

### 15.1 Legacy Requirement

Legacy source:

```rst
.. req:: A normal requirement
   :id: REQ_SW_001
   :status: open
   :variant: base1
   :links: REQ_SW_001
   :tags: REQ
   :req_type: Functional
   :component: Software
   :is_agreed: True
```

SafeCore mapping:

- artifact kind: `software_requirement`
- primary `public_id`: project policy dependent
- alias: `REQ_SW_001`
- title: `A normal requirement`
- status: `open`
- tags: `["REQ"]`
- fields:
  - `variant = "base1"`
  - `req_type = "Functional"`
  - `component = "Software"`
  - `is_agreed = true`
- legacy `links` mapped to `relates_to` self-link candidate and flagged for cleanup

### 15.2 Legacy Specification

Legacy source:

```rst
.. spec:: copy-example implementation
   :id: SPEC_SW_001
   :status: [[copy("status", "REQ_SW_002")]]
   :links: REQ_SW_002
   :comment: [[copy("id")]]
```

SafeCore mapping:

- artifact kind: `design_item` by default, or `architecture_item` if file context indicates architecture
- alias: `SPEC_SW_001`
- `status` resolved to explicit value if source exists
- `comment` materialized to resolved explicit value
- `links` mapped to `relates_to` or stronger relationship by policy
- import diagnostics note computed-field origin

### 15.3 Legacy Test

Legacy source:

```rst
.. test:: Test of requirements
   :id: TEST_001
   :status: open
   :checks: REQ_SW_001
   :triggers: DEAD_LINK
   :testing_phase: ut
```

SafeCore mapping:

- artifact kind: `test_case`
- alias: `TEST_001`
- type-code direction: `SWE5`
- `checks` -> `verifies`
- unresolved `triggers` target reported as diagnostic
- `fields.testing_phase = "ut"`

## 16. Final Rule Summary

- Sphinx is a migration and compatibility source, not the canonical model
- legacy directives map into typed SafeCore nodes
- legacy fields map into canonical metadata and relationships
- dynamic Sphinx expressions are materialized during import where possible
- weak links become typed relationships only when the adapter can justify the mapping
- ambiguity, unsupported behavior, and degraded imports must always be reported explicitly

