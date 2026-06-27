# ID Service And Allocation Flow

## 1. Purpose

This document defines the SafeCore ID service responsible for canonical identity allocation, resolution, alias management, migration, and repair.

It provides the implementation-facing service model for:

- `node_key` creation
- `public_id` allocation
- alias registration and lookup
- import-time identity mapping
- controlled identity migration
- repair and conflict handling

This specification aligns with:

- [immutable-id-spec.md](file:///d:/POC/Safecore/golang/docs/immutable-id-spec.md)
- [traceability-graph-schema.md](file:///d:/POC/Safecore/golang/docs/traceability-graph-schema.md)
- [backend-dto-contract.md](file:///d:/POC/Safecore/golang/docs/backend-dto-contract.md)
- [validation-engine-rules.md](file:///d:/POC/Safecore/golang/docs/validation-engine-rules.md)
- [sphinx-adapter-mapping.md](file:///d:/POC/Safecore/golang/docs/sphinx-adapter-mapping.md)

## 2. Design Goals

The ID service must:

- generate stable canonical identities
- allocate visible IDs without collisions
- preserve long-term traceability across rename, move, import, and migration flows
- support legacy compatibility through aliases
- remain safe under concurrent create and import operations
- make identity behavior explainable and auditable

## 3. Identity Model Recap

SafeCore uses a two-layer identity model plus alias history.

### 3.1 Canonical Internal Identity

- field: `node_key`
- role: internal immutable canonical identity
- visibility: internal and advanced tooling
- mutability: never changed after creation

### 3.2 Primary Visible Identity

- field: `public_id`
- role: main engineering identifier shown in UI, reports, and exports
- mutability: immutable in normal operation
- change path: controlled migration only

### 3.3 Historical And Legacy Visible Identity

- field: `aliases[]`
- role: preserve prior or imported visible IDs that must still resolve
- mutability: controlled import, migration, or repair flows only

## 4. Service Responsibilities

The ID service owns:

- `node_key` issuance
- `public_id` issuance
- sequence counter allocation
- alias uniqueness enforcement
- visible ID resolution to canonical node
- identity mapping decisions during import
- controlled identity migration
- repair guidance for collisions and malformed state

The ID service does not own:

- artifact field validation outside identity scope
- relationship validation
- export rendering

## 5. Core Inputs

The service needs:

- `workspacePath`
- `projectKey`
- `artifactKind`
- `typeCode`
- current policy profile
- optional import metadata
- optional requested migration intent

## 6. Core Outputs

The service returns:

- new `node_key`
- new `public_id`
- alias decisions
- identity resolution results
- migration outcomes
- diagnostics for collision, ambiguity, or policy failure

## 7. Public ID Format

The default SafeCore visible ID format is:

```text
<PROJECT_KEY>-<TYPE_CODE>-<SEQUENCE>
```

Examples:

- `BCU-SYS-000041`
- `BCU-SWE1-000112`
- `BCU-SWE2-000018`
- `BCU-SWE3-000054`
- `BCU-SWE5-000031`

Format policy is governed by [immutable-id-spec.md](file:///d:/POC/Safecore/golang/docs/immutable-id-spec.md).

## 8. Node Key Strategy

### 8.1 Requirements

`node_key` must be:

- globally unique within the workspace graph
- opaque to end users
- immutable
- non-semantic

### 8.2 Recommended Implementation

Recommended implementation:

- ULID or similarly sortable opaque ID

Example:

```text
01J0YQ5D9T8Q0EXAMPLE4JY1X7
```

### 8.3 Why Opaque Node Keys

Opaque internal keys avoid brittle coupling to:

- project key changes
- type migrations
- visible numbering policies
- legacy import differences

## 9. Sequence Scope

Default sequence scope shall be:

```text
project_key + type_code
```

This means:

- `BCU-SYS-*` has its own sequence stream
- `BCU-SWE1-*` has its own sequence stream
- `BCU-SWE5-*` has its own sequence stream

## 10. Counter Storage Model

The ID service shall maintain a durable counter registry in hidden SafeCore metadata.

Recommended logical structure:

```ts
type IdCounterState = {
  projectKey: string;
  typeCode: string;
  nextSequence: number;
  updatedAt: string;
};
```

Recommended supporting indexes:

- primary ID index
- alias index
- node key index
- migration audit log

## 11. Create Flow

### 11.1 Create Artifact Identity Flow

Recommended sequence:

1. Receive artifact create request with `projectKey` and `artifactKind`.
2. Resolve `typeCode` from artifact-kind policy.
3. Generate new `node_key`.
4. Lock the `(projectKey, typeCode)` counter scope.
5. Allocate next sequence.
6. Compose candidate `public_id`.
7. Check primary ID uniqueness.
8. Persist identity allocation state.
9. Create canonical artifact record.
10. Release lock.

### 11.2 Create Flow Rules

- frontend must not suggest raw sequence numbers
- reserved or skipped numbers must not be reused
- failed create after reservation may leave gaps, which is acceptable

## 12. Allocation Transaction Rules

To avoid race conditions, allocation must be atomic.

Required behavior:

- only one writer allocates from a `(projectKey, typeCode)` counter at a time
- candidate `public_id` uniqueness must be checked inside the same protected allocation flow
- primary ID persistence must complete before the create command is considered successful

## 13. Concurrency Model

### 13.1 Concurrent Create

If multiple create commands request the same type simultaneously:

- each request must receive a unique sequence
- order may depend on actual commit order
- no duplicate `public_id` may be emitted

### 13.2 Concurrent Import

If import and native create operate concurrently in the same `(projectKey, typeCode)` scope:

- imported items that require new SafeCore-compliant primaries must use the same allocator
- imported alias registration must also obey alias uniqueness checks

## 14. Type Code Resolution

The service does not invent type codes arbitrarily.

It must resolve them from:

- artifact kind registration
- project policy
- optional import mapping profile

Examples:

- `system_requirement` -> `SYS`
- `software_requirement` -> `SWE1`
- `architecture_item` -> `SWE2`
- `design_item` -> `SWE3`
- `test_case` -> `SWE5`, `SWE6`, or `TEST` by policy

## 15. Resolve Flow

The ID service must support resolution of:

- primary visible ID
- alias
- canonical node key where needed by backend internals

### 15.1 Resolve By Visible ID

Recommended order:

1. check primary ID index
2. if not found, check alias index
3. return canonical `node_key`
4. indicate whether resolution occurred via primary or alias

### 15.2 Resolve Rules

- one visible token must resolve to at most one canonical node
- ambiguous alias results are invalid system state and must raise validation or repair diagnostics

## 16. Alias Model

### 16.1 Alias Purpose

Aliases preserve:

- imported legacy IDs
- old visible IDs after controlled migration
- cross-tool references that must continue working

### 16.2 Alias Constraints

- alias must be unique across the workspace
- alias must not match another node’s active `public_id`
- alias must resolve to exactly one `node_key`

### 16.3 Alias Visibility

Aliases should be shown only in:

- advanced artifact history views
- import diagnostics
- migration reports
- trace repair workflows

## 17. Import Identity Flow

### 17.1 Import Policy Modes

The service must support at least:

- `preserveLegacyPrimary`
- `safeCorePrimaryWithAliases`

### 17.2 Import Flow

Recommended import sequence:

1. parse legacy artifact and extract legacy visible ID
2. determine canonical artifact kind and target `typeCode`
3. try to match an existing canonical node by trusted mapping inputs
4. if matched, update mapping under existing `node_key`
5. if new artifact, generate `node_key`
6. decide whether legacy ID becomes primary or alias based on policy and uniqueness
7. if new SafeCore primary is required, allocate it through normal sequence flow
8. persist alias and mapping decisions
9. emit import diagnostics

## 18. Import Identity Decision Matrix

### 18.1 Preserve Legacy Primary

Use when:

- project has not yet adopted strict SafeCore visible ID profile
- legacy ID is unique and governance allows it

Behavior:

- legacy ID becomes `public_id`
- no new typed primary is required immediately

### 18.2 SafeCore Primary With Aliases

Use when:

- project adopts SafeCore canonical typed primary IDs
- legacy compatibility must still be preserved

Behavior:

- allocate new SafeCore-compliant `public_id`
- register legacy ID as alias if unique

Example:

```text
legacy id = REQ_SW_001
public_id = BCU-SWE1-000112
alias     = REQ_SW_001
```

## 19. Collision Handling

### 19.1 Primary Collision

Condition:

- candidate `public_id` already exists

Behavior:

- allocator must not reuse the conflicting value
- continue to next sequence if the collision comes from stale counter state or imported conflicting numbering
- log diagnostic for audit if unexpected

### 19.2 Alias Collision

Condition:

- requested alias already exists as a primary or alias for another node

Behavior:

- do not attach alias automatically
- emit import or migration diagnostic
- require user review if policy cannot resolve automatically

### 19.3 Duplicate Import Artifact

Condition:

- imported legacy item maps to an existing canonical node

Behavior:

- do not allocate new identity
- reconcile under existing `node_key`
- record mapping result in diagnostics

## 20. Controlled Identity Migration

Identity migration is exceptional and governance-controlled.

Allowed scenarios:

- type reclassification
- project key migration
- legacy-to-SafeCore normalization
- imported duplicate merge under one canonical node

### 20.1 Migration Rules

- `node_key` never changes
- old `public_id` becomes alias if uniqueness allows
- new `public_id` must be allocated through the ID service
- all downstream resolution must continue to work
- migration must be auditable

### 20.2 Migration Flow

Recommended sequence:

1. validate migration authorization and policy
2. load canonical node by `node_key`
3. derive new target `typeCode` and/or `projectKey`
4. allocate new compliant `public_id`
5. demote old `public_id` to alias if allowed
6. update indexes atomically
7. append migration audit record
8. return new artifact identity state

## 21. Repair Flow

Repair is an admin or controlled maintenance operation for invalid or legacy-corrupted identity states.

Supported repair cases:

- malformed primary ID
- duplicate alias
- alias-primary conflict
- stale import mapping
- broken counter registry

### 21.1 Repair Principles

- repair should preserve as much visible history as possible
- repair must never silently merge unrelated canonical nodes
- repair must produce diagnostics and audit records

### 21.2 Repair Actions

Allowed repair actions:

- allocate replacement `public_id`
- convert invalid historic visible token into alias if allowed
- remove illegal alias mapping only with explicit audit reason
- rebuild counter state from index scan if registry is corrupted

## 22. Counter Rebuild Strategy

If counter state is missing or corrupted:

1. scan canonical primary IDs for the relevant `(projectKey, typeCode)`
2. find highest valid numeric sequence
3. set `nextSequence = highest + 1`
4. validate against current primary index
5. log rebuild event

Rules:

- gaps remain untouched
- gaps must not be backfilled

## 23. Audit Model

Identity operations must be auditable.

Recommended audit record:

```ts
type IdentityAuditRecord = {
  timestamp: string;
  operation:
    | "allocatePrimary"
    | "registerAlias"
    | "resolveAlias"
    | "migratePrimary"
    | "repairIdentity"
    | "rebuildCounter";
  nodeKey?: string;
  previousPublicId?: string;
  newPublicId?: string;
  alias?: string;
  actor?: string;
  reason?: string;
  detail?: string;
};
```

## 24. Service Interface Recommendation

Recommended conceptual backend interface:

```ts
type IDService = {
  createIdentity(input: CreateIdentityInput): Promise<IdentityAllocationResult>;
  resolveVisibleId(input: ResolveVisibleIdInput): Promise<IdentityResolutionResult>;
  registerAlias(input: RegisterAliasInput): Promise<AliasRegistrationResult>;
  migrateIdentity(input: MigrateIdentityInput): Promise<IdentityMigrationResult>;
  repairIdentity(input: RepairIdentityInput): Promise<IdentityRepairResult>;
  rebuildCounter(input: RebuildCounterInput): Promise<CounterRebuildResult>;
};
```

## 25. Recommended DTO Shapes

These service outputs should map cleanly into the DTO contract.

### 25.1 Create Identity Input

```ts
type CreateIdentityInput = {
  workspacePath: string;
  projectKey: string;
  artifactKind: string;
  typeCode?: string;
  actor?: string;
  reason?: string;
};
```

### 25.2 Identity Allocation Result

```ts
type IdentityAllocationResult = {
  nodeKey: string;
  publicId: string;
  projectKey: string;
  typeCode: string;
  sequence: number;
};
```

### 25.3 Resolve Visible ID Input

```ts
type ResolveVisibleIdInput = {
  workspacePath: string;
  token: string;
  projectKey?: string;
};
```

### 25.4 Identity Resolution Result

```ts
type IdentityResolutionResult = {
  found: boolean;
  nodeKey?: string;
  publicId?: string;
  resolvedFromAlias?: boolean;
  matchedAlias?: string;
};
```

### 25.5 Register Alias Input

```ts
type RegisterAliasInput = {
  workspacePath: string;
  nodeKey: string;
  alias: string;
  actor?: string;
  reason: string;
};
```

### 25.6 Identity Migration Input

```ts
type MigrateIdentityInput = {
  workspacePath: string;
  nodeKey: string;
  newProjectKey?: string;
  newTypeCode?: string;
  preserveCurrentAsAlias: boolean;
  actor?: string;
  reason: string;
};
```

### 25.7 Identity Repair Input

```ts
type RepairIdentityInput = {
  workspacePath: string;
  nodeKey?: string;
  token?: string;
  repairMode:
    | "replaceMalformedPrimary"
    | "resolveAliasConflict"
    | "rebuildCounter"
    | "normalizeImportedLegacyId";
  actor?: string;
  reason: string;
};
```

## 26. Failure Conditions

The ID service must fail fast for:

- missing `projectKey`
- unknown `artifactKind` with no resolvable `typeCode`
- duplicate active primary ID after guarded allocation
- duplicate alias request
- migration request with invalid target policy
- attempt to manually overwrite canonical identity through ordinary update flow

## 27. Integration With Validation Engine

The ID service and validation engine are separate concerns, but tightly integrated.

The ID service prevents invalid identity writes.

The validation engine detects invalid identity states such as:

- malformed primary IDs
- alias collisions
- missing canonical identity fields
- tampered structured block IDs

## 28. Integration With Structured Markdown Authoring

During native document authoring:

1. frontend requests artifact creation
2. backend allocates identity
3. frontend receives `public_id`
4. frontend inserts structured block containing that ID
5. later document edits reconcile content against the same canonical identity

Document text must never be the sole source of new ID allocation.

## 29. Integration With Import

During Sphinx or other legacy import:

1. adapter parses legacy source
2. adapter proposes mapping intent
3. ID service resolves whether identity maps to existing node or new node
4. ID service decides primary vs alias under policy
5. import result records mappings and diagnostics

## 30. Initial Production Priorities

The first implementation must include:

- `node_key` generation
- guarded `(projectKey, typeCode)` sequence allocation
- primary ID uniqueness checks
- alias uniqueness checks
- visible ID resolution
- import policy support for `preserveLegacyPrimary` and `safeCorePrimaryWithAliases`
- controlled identity migration
- audit records for allocation and migration

## 31. Final Rule Summary

- `node_key` is opaque, canonical, and never changes
- `public_id` is allocated by backend service only
- visible sequence allocation is scoped by `projectKey + typeCode`
- sequence gaps are acceptable and must never be reused
- aliases preserve old and imported references but must remain unique
- import, migration, and repair must be explicit, policy-aware, and auditable

