# Traceability Graph Schema

## 1. Purpose

This document defines the canonical SafeCore traceability graph schema for the requirements workbench and related lifecycle plugins.

It covers:

- graph concepts
- node schema
- relationship schema
- required artifact kinds
- lifecycle constraints
- validation constraints
- persistence guidance
- query and export considerations

This schema is the canonical model used by:

- `requirements`
- `arch`
- `test`
- `sphinx-adapter`

## 2. Design Principles

- one unified graph across the engineering lifecycle
- stable canonical identity through `node_key`
- stable visible trace identity through `public_id`
- typed nodes and typed relationships
- filesystem-authored documents with hidden normalized graph metadata
- strict separation between canonical graph and adapter-specific legacy representations

## 3. Graph Model

The graph is a directed typed property graph.

It contains:

- nodes
- relationships
- metadata
- validation state
- source provenance

## 4. Canonical Node Schema

Minimum canonical node shape:

```ts
type GraphNode = {
  node_key: string;
  public_id: string;
  aliases: string[];
  project_key: string;
  artifact_kind: string;
  type_code: string;
  title: string;
  status?: string;
  description?: string;
  body_ref?: SourceBodyRef;
  origin: NodeOrigin;
  fields: Record<string, unknown>;
  tags: string[];
  created_at: string;
  updated_at: string;
  created_by?: string;
  updated_by?: string;
  version?: number;
};
```

### 4.1 Core Fields

- `node_key`: internal immutable canonical key
- `public_id`: immutable primary visible ID
- `aliases`: legacy or migrated visible IDs
- `project_key`: immutable project namespace anchor
- `artifact_kind`: canonical kind identifier
- `type_code`: code used by the immutable ID spec
- `title`: human-readable label
- `origin`: source provenance descriptor
- `fields`: plugin-specific typed metadata

## 5. Source Provenance Schema

```ts
type NodeOrigin = {
  source_kind: "native_form" | "native_document" | "import_sphinx" | "import_other";
  source_path?: string;
  source_section?: string;
  source_external_id?: string;
  source_plugin?: string;
};
```

Purpose:

- import traceability
- document synchronization
- reconciliation and repair

## 6. Source Body Reference Schema

```ts
type SourceBodyRef = {
  file_path: string;
  anchor?: string;
  block_id?: string;
  line_start?: number;
  line_end?: number;
};
```

Purpose:

- map canonical nodes back to authored documents
- allow UI navigation from graph record to source content

## 7. Required Initial Artifact Kinds

### 7.1 Requirement Family

- `customer_requirement`
- `stakeholder_requirement`
- `system_requirement`
- `software_requirement`

### 7.2 Architecture and Design Family

- `architecture_item`
- `design_item`
- `component_item`
- `diagram_asset`
- `image_asset`

### 7.3 Verification Family

- `test_case`
- `verification_artifact`
- `test_result`

### 7.4 Documentation and Asset Family

- `document_section`
- `reference_asset`

## 8. Recommended Artifact Field Profiles

### 8.1 Customer Requirement

Recommended fields:

- `customer_name`
- `source_reference`
- `priority`
- `rationale`
- `acceptance_criteria`

### 8.2 System Requirement

Recommended fields:

- `allocation`
- `safety_level`
- `verification_method`
- `assumptions`

### 8.3 Software Requirement

Recommended fields:

- `component`
- `interface_scope`
- `behavior_type`
- `verification_method`

### 8.4 Architecture Item

Recommended fields:

- `architecture_view`
- `component_scope`
- `diagram_refs`
- `decision_type`

### 8.5 Design Item

Recommended fields:

- `module`
- `design_level`
- `implementation_note`

### 8.6 Test Case

Recommended fields:

- `test_level`
- `preconditions`
- `steps`
- `expected_result`
- `automation_state`

## 9. Canonical Relationship Schema

Minimum relationship shape:

```ts
type GraphRelationship = {
  edge_key: string;
  relationship_kind: string;
  source_node_key: string;
  target_node_key: string;
  status?: string;
  rationale?: string;
  fields: Record<string, unknown>;
  created_at: string;
  updated_at: string;
  created_by?: string;
  updated_by?: string;
  origin?: RelationshipOrigin;
};
```

### 9.1 Relationship Origin

```ts
type RelationshipOrigin = {
  source_kind: "native" | "imported" | "derived";
  source_plugin?: string;
  source_path?: string;
};
```

## 10. Required Initial Relationship Kinds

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
- `documents`

## 11. Relationship Direction Rules

Recommended direction semantics:

- `system_requirement -> derives_from -> customer_requirement`
- `software_requirement -> derives_from -> system_requirement`
- `architecture_item -> satisfies -> software_requirement`
- `design_item -> implements -> architecture_item`
- `test_case -> verifies -> system_requirement`
- `test_case -> verifies -> software_requirement`
- `diagram_asset -> documents -> architecture_item`

## 12. Allowed Relationship Constraints

### 12.1 Constraint Model

Each relationship kind shall declare:

- allowed source kinds
- allowed target kinds
- cardinality rules
- optional cycle rules

### 12.2 Example Constraints

- `derives_from`
  - source: `stakeholder_requirement`, `system_requirement`, `software_requirement`
  - target: `customer_requirement`, `stakeholder_requirement`, `system_requirement`

- `verifies`
  - source: `test_case`, `verification_artifact`
  - target: `customer_requirement`, `stakeholder_requirement`, `system_requirement`, `software_requirement`, `architecture_item`, `design_item`

- `implements`
  - source: `design_item`
  - target: `architecture_item`, `software_requirement`

## 13. Identity Constraints

The graph schema must obey the immutable ID spec.

Required constraints:

- `node_key` is unique globally within the workspace graph
- `public_id` is unique within active primary IDs
- each alias resolves to at most one `node_key`
- `project_key + type_code + sequence` uniqueness must be enforced via the ID service

## 14. Lifecycle Constraints

### 14.1 Required Trace Expectations

SafeCore should support project-defined policies, but the default production profile shall expect:

- system requirements derive from customer or stakeholder requirements
- software requirements derive from system requirements
- architecture items satisfy software requirements
- design items implement architecture or software items
- tests verify requirements or design/architecture items as appropriate

### 14.2 Allowed Exceptions

The graph may contain temporarily incomplete nodes during authoring, but validation must flag them.

Examples:

- orphan requirement
- unverified software requirement
- architecture item with no parent requirement
- test case with no linked objective

## 15. Validation Constraints

The validation engine shall evaluate:

- malformed or missing identity fields
- duplicate IDs or aliases
- illegal relationship type or direction
- illegal source-target kind combinations
- orphan nodes by policy
- missing verification coverage by policy
- cyclic relationship violations where disallowed
- imported source mismatch or broken provenance references

## 16. Persistence Guidance

### 16.1 Canonical Persistence

The normalized graph should persist in hidden SafeCore metadata.

Recommended storage layers:

- canonical node store
- canonical relationship store
- alias index
- source-origin index
- validation cache

### 16.2 Rebuildability

The graph should be rebuildable or reconcilable from:

- Markdown structured blocks
- imported legacy artifacts
- plugin-owned metadata

### 16.3 Filesystem Relationship

Source documents remain human-owned artifacts.

The graph is:

- normalized
- queryable
- canonical for lifecycle analysis

But it must still maintain a stable link back to authored content.

## 17. Query Model Expectations

The schema must support efficient queries for:

- find node by `public_id`
- resolve alias to canonical node
- upstream and downstream trace traversal
- unverified requirements
- orphan architecture or design items
- all artifacts linked to a component or document
- export scope closure from a selected artifact

## 18. Export Model Expectations

Exports must consume canonical graph state, not raw document scraping alone.

The schema must support:

- stable visible IDs in output
- relationship summaries
- hierarchical trace views
- asset inclusion for diagrams and images
- migration-aware alias reporting if needed

## 19. Sample Node Instances

### 19.1 System Requirement

```json
{
  "node_key": "01J0YQ5D9T8Q0EXAMPLE4JY1X7",
  "public_id": "BCU-SYS-000041",
  "aliases": [],
  "project_key": "BCU",
  "artifact_kind": "system_requirement",
  "type_code": "SYS",
  "title": "The braking control unit shall detect wheel slip within 50 ms.",
  "status": "draft",
  "origin": {
    "source_kind": "native_document",
    "source_path": "docs/system/braking.md",
    "source_section": "wheel-slip-detection"
  },
  "fields": {
    "verification_method": "test",
    "safety_level": "ASIL-B"
  },
  "tags": ["braking", "detection"]
}
```

### 19.2 Test Case

```json
{
  "node_key": "01J0YQ8T2M8N0EXAMPLE7ZP4H2",
  "public_id": "BCU-SWE5-000031",
  "aliases": [],
  "project_key": "BCU",
  "artifact_kind": "test_case",
  "type_code": "SWE5",
  "title": "Verify wheel slip detection timing under nominal conditions.",
  "status": "approved",
  "origin": {
    "source_kind": "native_form",
    "source_plugin": "test"
  },
  "fields": {
    "test_level": "unit",
    "automation_state": "manual"
  },
  "tags": ["timing", "verification"]
}
```

## 20. Sample Relationship Instances

### 20.1 Derivation

```json
{
  "edge_key": "EDGE-01J0YRA1EXAMPLE0001",
  "relationship_kind": "derives_from",
  "source_node_key": "01SYSNODEEXAMPLE0001",
  "target_node_key": "01CUSNODEEXAMPLE0001",
  "fields": {},
  "origin": {
    "source_kind": "native"
  }
}
```

### 20.2 Verification

```json
{
  "edge_key": "EDGE-01J0YRA1EXAMPLE0002",
  "relationship_kind": "verifies",
  "source_node_key": "01TESTNODEEXAMPLE001",
  "target_node_key": "01SYSNODEEXAMPLE0001",
  "fields": {
    "verification_method": "dynamic_test"
  },
  "origin": {
    "source_kind": "native"
  }
}
```

## 21. Minimum Platform-Owned Fields

The following fields must remain SafeCore platform-owned and must not be arbitrarily overridden by plugins:

- `node_key`
- `public_id`
- `aliases`
- `project_key`
- `artifact_kind`
- `type_code`
- `origin`
- canonical timestamps

## 22. Final Rule Summary

- the graph is typed, directed, and canonical
- all first-class lifecycle artifacts must exist as graph nodes
- all formal trace links must exist as graph relationships
- identity follows the immutable ID spec
- plugins may extend fields and views, but not replace canonical graph ownership

