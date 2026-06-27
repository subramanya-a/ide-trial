# Requirements Directive Syntax Specification

## 1. Purpose

This document defines the Markdown-first structured authoring syntax for SafeCore lifecycle artifacts.

It covers:

- authoring goals
- block syntax
- inline references
- required and optional fields
- ownership rules for IDs and links
- authoring examples
- migration considerations from legacy Sphinx content

This syntax is intended for SafeCore-native authoring and must align with:

- [immutable-id-spec.md](file:///d:/POC/Safecore/golang/docs/immutable-id-spec.md)
- [plugin-api-spec.md](file:///d:/POC/Safecore/golang/docs/plugin-api-spec.md)
- [traceability-graph-schema.md](file:///d:/POC/Safecore/golang/docs/traceability-graph-schema.md)

## 2. Design Goals

The syntax must:

- remain readable in plain Markdown files
- support structured lifecycle authoring without raw JSON blobs in documents
- keep canonical identity service-owned
- support block-level authoring for first-class artifacts
- support inline references for traceability and narrative writing
- stay easier to author than legacy `.rst` directives

## 3. Canonical Authoring Principle

The Markdown document is an authoring surface, not the sole canonical identity engine.

This means:

- the backend creates the artifact
- the backend returns the stable `public_id`
- the frontend inserts or updates the block
- normal authoring edits must not regenerate IDs

## 4. Recommended Block Syntax

SafeCore shall use fenced directive blocks with YAML-like metadata.

Base shape:

```md
:::artifact
kind: software_requirement
id: BCU-SWE1-000112
title: The braking control unit shall persist the slip history for 10 seconds.
status: draft
tags: [braking, persistence]
links:
  derives_from: [BCU-SYS-000041]
  satisfies: []
fields:
  component: SlipControl
  verification_method: test
:::
The braking control unit shall persist the slip history for 10 seconds after detection.
:::
```

## 5. Block Header Rules

### 5.1 Opening Marker

The opening marker shall be:

```md
:::artifact
```

This avoids inventing many top-level directive forms while keeping one canonical entry point.

### 5.2 Required Metadata Fields

Required metadata:

- `kind`
- `id`
- `title`

Rules:

- `kind` maps to canonical `artifact_kind`
- `id` maps to `public_id`
- `id` must be created by backend services, not manually invented in normal create flow
- `title` is author-editable

### 5.3 Optional Metadata Fields

Common optional metadata:

- `status`
- `tags`
- `links`
- `fields`
- `aliases`
- `origin`

Rules:

- `aliases` and `origin` are advanced fields and normally inserted only by import or admin tooling
- `fields` stores type-specific properties
- `links` stores typed visible references

## 6. Kind-Specific Short Form

For usability, SafeCore may expose kind-specific insertion commands that still normalize to the same canonical block shape.

Examples:

```md
:::requirement
kind: system_requirement
id: BCU-SYS-000041
title: The braking control unit shall detect wheel slip within 50 ms.
status: draft
links:
  derives_from: [BCU-CUS-000003]
fields:
  safety_level: ASIL-B
  verification_method: test
:::
The braking control unit shall detect wheel slip within 50 ms.
:::
```

```md
:::architecture
kind: architecture_item
id: BCU-SWE2-000018
title: Slip Detection Service
links:
  satisfies: [BCU-SWE1-000112]
fields:
  architecture_view: logical
  component_scope: SlipControl
:::
The Slip Detection Service evaluates wheel-speed inputs and publishes slip events.
:::
```

```md
:::testcase
kind: test_case
id: BCU-SWE5-000031
title: Verify wheel slip detection timing under nominal conditions.
status: approved
links:
  verifies: [BCU-SYS-000041]
fields:
  test_level: unit
  automation_state: manual
:::
Execute the unit-level timing test and confirm the detection deadline is met.
:::
```

Internally, these are aliases for the canonical artifact block model.

## 7. Link Syntax

### 7.1 Block-Level Links

Formal trace links must be declared in the `links` object.

Example:

```md
links:
  derives_from: [BCU-CUS-000003]
  verifies: []
  depends_on: [BCU-SWE2-000018]
```

Rules:

- each key must map to a registered relationship kind
- values are lists of visible IDs
- backend resolves visible IDs to canonical `node_key` relationships

### 7.2 Inline References

Inline references are for narrative linking inside paragraphs.

Recommended syntax:

```md
@req(BCU-SYS-000041)
@arch(BCU-SWE2-000018)
@test(BCU-SWE5-000031)
@id(REQ_12345)
```

Rules:

- inline references do not automatically create formal graph relationships unless configured to do so through explicit author action
- `@id(...)` must resolve both primary IDs and aliases

## 8. Field Ownership Rules

### 8.1 Service-Owned Fields

These fields are platform-owned and must not be casually hand-authored as free text during normal creation:

- `id`
- hidden `node_key`
- canonical alias registry
- canonical origin registry

### 8.2 Author-Owned Fields

Authors may edit:

- `title`
- body content
- `status`
- `tags`
- approved plugin-specific `fields`
- declared typed `links`

### 8.3 Advanced Governance Fields

Only admin, import, or migration flows may alter:

- `aliases`
- preserved imported IDs
- remapped legacy identity metadata

## 9. Default Field Profiles

### 9.1 Customer Requirement

Example:

```md
:::requirement
kind: customer_requirement
id: BCU-CUS-000003
title: The vehicle shall warn the driver when sustained wheel slip is detected.
status: draft
tags: [customer, braking]
fields:
  customer_name: OEM-A
  priority: high
  acceptance_criteria: Warning visible within 200 ms.
:::
The vehicle shall warn the driver when sustained wheel slip is detected.
:::
```

### 9.2 System Requirement

Example:

```md
:::requirement
kind: system_requirement
id: BCU-SYS-000041
title: The braking control unit shall detect wheel slip within 50 ms.
links:
  derives_from: [BCU-CUS-000003]
fields:
  safety_level: ASIL-B
  verification_method: test
:::
The braking control unit shall detect wheel slip within 50 ms.
:::
```

### 9.3 Software Requirement

Example:

```md
:::requirement
kind: software_requirement
id: BCU-SWE1-000112
title: The slip detector shall sample wheel speed every 5 ms.
links:
  derives_from: [BCU-SYS-000041]
fields:
  component: SlipControl
  behavior_type: timing
:::
The slip detector shall sample wheel speed every 5 ms.
:::
```

### 9.4 Architecture Item

Example:

```md
:::architecture
kind: architecture_item
id: BCU-SWE2-000018
title: Slip Detection Service
links:
  satisfies: [BCU-SWE1-000112]
fields:
  architecture_view: logical
  component_scope: SlipControl
  diagram_refs: [arch/slip-detection.puml]
:::
The Slip Detection Service evaluates sensor input and emits slip events.
:::
```

### 9.5 Detailed Design Item

Example:

```md
:::artifact
kind: design_item
id: BCU-SWE3-000054
title: Wheel Speed Filter Routine
links:
  implements: [BCU-SWE2-000018]
fields:
  module: wheel_speed_filter
  design_level: unit
:::
The Wheel Speed Filter Routine smooths raw wheel speed input before threshold evaluation.
:::
```

### 9.6 Test Case

Example:

```md
:::testcase
kind: test_case
id: BCU-SWE5-000031
title: Verify wheel slip detection timing under nominal conditions.
links:
  verifies: [BCU-SYS-000041]
fields:
  test_level: unit
  automation_state: manual
:::
Run the unit-level timing verification and confirm the 50 ms deadline is met.
:::
```

## 10. PlantUML and Image Authoring

The `arch` plugin shall support attachment and reference blocks.

### 10.1 PlantUML Reference Block

```md
:::asset
kind: diagram_asset
id: BCU-ARCH-000007
title: Slip Detection Logical Diagram
links:
  documents: [BCU-SWE2-000018]
fields:
  asset_type: plantuml
  source_path: arch/slip-detection.puml
:::
Logical architecture for slip detection and event publication.
:::
```

### 10.2 Image Reference Block

```md
:::asset
kind: image_asset
id: BCU-ARCH-000008
title: Slip Detection Sequence Snapshot
links:
  documents: [BCU-SWE3-000054]
fields:
  asset_type: image
  source_path: images/slip-sequence.png
:::
Sequence overview for detailed design discussion.
:::
```

## 11. Validation Rules for Authoring

The parser and validation engine must report:

- unknown `kind`
- missing required fields
- illegal or manually altered `id`
- unknown link kind
- broken referenced visible ID
- mismatch between block type and required field profile
- malformed YAML-like metadata

## 12. Frontend Insertion Flow

Recommended authoring flow:

1. User chooses `New Customer Requirement`, `New System Requirement`, `New Architecture Item`, or similar command.
2. Frontend opens a guided form or quick-create flow.
3. Backend creates canonical node and allocates `public_id`.
4. Frontend inserts the returned block into the current document.
5. Later edits update body and editable metadata, but keep the same `id`.

## 13. Import and Migration Considerations

The syntax must support migration from legacy Sphinx directives such as:

- `.. fea::`
- `.. req::`
- `.. spec::`
- `.. test::`

Migration rules:

- legacy IDs may map to new primary IDs or aliases according to the immutable ID policy
- legacy extra fields such as `variant`, `component`, `req_type`, `testing_phase`, and copied values must map into `fields`
- copied or computed Sphinx values must be materialized into explicit SafeCore values during import

## 14. Explicit Non-Goals

The syntax should not:

- embed arbitrary code execution
- require authors to hand-maintain internal keys
- replicate Sphinx dynamic function syntax such as `[[copy(...)]]` for native authoring
- expose plugin internals in everyday document editing

## 15. Final Rule Summary

- SafeCore-native authoring is Markdown-first
- lifecycle artifacts are authored as structured fenced blocks
- IDs are backend-issued and stable
- formal trace links live in typed `links`
- inline references are narrative and resolve through canonical ID services
- legacy Sphinx constructs are migration inputs, not the long-term native authoring model

