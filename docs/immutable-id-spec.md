# Immutable ID Specification

## 1. Purpose

This document defines the production rules for immutable engineering identifiers inside SafeCore.

It covers:

- canonical identity model
- human-facing engineering ID format
- project scoping
- type codes
- sequence allocation
- immutability rules
- alias and migration handling
- collision handling
- frontend and backend flows

This specification applies to the SafeCore requirements workbench and its built-in first-party plugins, including:

- `requirements`
- `arch`
- `test`
- `sphinx-adapter`

## 2. Design Goal

SafeCore must support stable traceability across:

- customer and stakeholder requirements
- system requirements
- software requirements
- architecture items
- detailed design items
- verification and test artifacts
- imports from legacy Sphinx and Sphinx-Needs content

To achieve that, identity must not depend on mutable authoring details such as:

- file path
- document title
- section heading
- folder name
- tree order
- export order

## 3. Core Identity Model

SafeCore shall use a two-layer identity model.

### 3.1 Canonical System Identity

Every lifecycle artifact shall have an internal immutable system key:

- field name: `node_key`
- ownership: SafeCore backend only
- visibility: hidden from normal end users
- format: `ULID` or equivalent lexicographically sortable globally unique identifier

Example:

```text
01J0YQ5D9T8Q0EXAMPLE4JY1X7
```

Purpose:

- primary database or metadata identity
- stable merge and synchronization key
- import reconciliation anchor
- protection against future public ID migration or alias changes

### 3.2 Public Engineering Identity

Every lifecycle artifact shall also have one primary human-facing immutable engineering ID:

- field name: `public_id`
- ownership: SafeCore ID service
- visibility: user-facing
- purpose: traceability, exports, reviews, and references

Example:

```text
BCU-SWE1-000123
```

### 3.3 Why Two Layers Are Required

Using only one visible ID is risky because legacy imports, numbering policy changes, and alias preservation can become difficult.

The required production-safe model is:

- `node_key` = canonical internal identity
- `public_id` = primary visible engineering ID
- `aliases[]` = old or imported visible IDs that still need to resolve

## 4. Project Scope Model

### 4.1 Project Key

Each project shall have its own immutable project key:

- field name: `project_key`
- generated or assigned once at project bootstrap
- independent from folder name or project display title
- used in all public engineering IDs

Example:

```text
BCU
ADAS
PAY
```

### 4.2 Project Key Rules

- project key must be unique within a workspace namespace
- project key must remain stable after project rename or move
- changing display name must not rewrite existing artifact IDs
- if a project key must change under exceptional governance control, old IDs must remain resolvable through alias mapping

## 5. Public ID Format

### 5.1 Required Format

The default SafeCore public ID format shall be:

```text
<PROJECT_KEY>-<TYPE_CODE>-<SEQUENCE>
```

Example:

```text
BCU-SYS-000041
BCU-SWE1-000112
BCU-SWE2-000018
BCU-SWE3-000054
BCU-SWE5-000031
BCU-SWE6-000009
BCU-ARCH-000007
BCU-CUS-000003
```

### 5.2 Sequence Width

- default width: 6 digits
- initial format: zero-padded decimal
- gaps are allowed
- consumed numbers are never reused

### 5.3 Case and Characters

- IDs must be uppercase
- allowed characters: `A-Z`, `0-9`, and `-`
- no spaces
- no path separators
- no title-derived free text inside the ID

## 6. Default Type Code Profile

SafeCore shall support configurable type profiles, but the default production engineering profile shall start with these codes:

| Artifact Kind | Default Type Code | Notes |
|---|---|---|
| Customer Requirement | `CUS` | External or contractual customer requirement |
| Stakeholder Requirement | `STK` | Internal or stakeholder-originated requirement |
| System Requirement | `SYS` | System-level requirement |
| Software Requirement | `SWE1` | Software requirement layer |
| Software Architecture Item | `SWE2` | Software architectural design layer |
| Detailed Design Item | `SWE3` | Detailed design or unit design layer |
| Unit Verification Artifact | `SWE5` | Unit verification and related test artifact |
| Integration Verification Artifact | `SWE6` | Integration or higher verification artifact |
| Cross-Cutting Architecture Item | `ARCH` | Optional cross-domain architecture namespace |
| General Test Case | `TEST` | Optional generic test namespace if the project does not use `SWE5`/`SWE6` split |

### 6.1 Type Code Rules

- one artifact has one primary type code
- type changes are exceptional and governance-controlled
- if type changes after creation, the system must preserve old visible ID as an alias and assign a new visible primary ID only through a controlled migration command
- normal edit flows must not change type code silently

## 7. Sequence Allocation Rules

### 7.1 Scope of Sequencing

Default sequence scope shall be:

```text
project_key + type_code
```

This means:

- `BCU-SYS-000041` and `BCU-SWE1-000041` may both exist
- sequence counters are independent per type within a project

### 7.2 ID Service Ownership

Only the backend ID service may allocate a new `public_id`.

The frontend must never generate final IDs by itself.

### 7.3 Reservation and Gaps

- ID allocation may reserve a number before full content completion
- abandoned or deleted drafts may leave gaps
- gaps are acceptable
- sequence reuse is forbidden

Reason:

- prevents concurrency conflicts
- simplifies imports and rollback safety
- keeps auditability intact

## 8. Immutability Rules

### 8.1 What Must Not Change the ID

These actions must not change `public_id` or `node_key`:

- document rename
- file move
- folder move
- project display-name change
- title edit
- heading edit
- content rewrite
- trace-link change
- export
- reindex
- refresh
- preview rebuild

### 8.2 Normal User Permissions

Normal users may:

- view IDs
- search by IDs
- reference IDs

Normal users may not:

- manually edit `node_key`
- manually edit `public_id`
- manually rewrite aliases
- trigger silent renumbering

### 8.3 Exceptional Governance Operations

Only controlled migration or admin-level repair flows may:

- assign a replacement visible ID
- preserve the previous visible ID as an alias
- merge duplicate imported artifacts under one canonical `node_key`

## 9. Alias and Migration Rules

### 9.1 Alias Model

Each node may contain:

- one primary `public_id`
- zero or more `aliases`

Aliases are visible identifiers that must still resolve to the same canonical `node_key`.

### 9.2 Legacy Import

For imported Sphinx or Sphinx-Needs artifacts:

- if the legacy ID is valid and unique, it may become the primary `public_id`
- if the legacy ID is valid but conflicts with policy, it shall be stored as an alias
- if the legacy ID conflicts with an existing canonical node, SafeCore shall create a new compliant `public_id` and preserve the legacy ID as an alias if governance allows

### 9.3 Alias Resolution

Search, cross-reference resolution, and import reconciliation must resolve:

- current primary IDs
- historical aliases

Exports should use:

- primary `public_id` by default
- optional alias disclosure in migration reports where needed

## 10. Collision Handling

### 10.1 Collision Prevention

The backend ID service must allocate IDs under an atomic counter strategy.

Recommended implementation:

- maintain per `project_key + type_code` counter state in hidden SafeCore metadata
- lock counter allocation during create or import
- persist allocation result before completing node creation

### 10.2 Collision Detection

The system must detect:

- attempted duplicate `public_id`
- attempted duplicate alias mapping
- imported legacy ID collisions
- race conditions during multi-create flows

### 10.3 Collision Resolution

If collision occurs:

- keep existing canonical node intact
- allocate next valid compliant `public_id` to the new artifact
- preserve imported or old conflicting ID as alias only if governance rules permit and if alias uniqueness can still be maintained
- otherwise produce a migration diagnostic requiring user review

## 11. Storage Model

### 11.1 Required Fields Per Artifact

Minimum identity fields:

- `node_key`
- `project_key`
- `artifact_kind`
- `type_code`
- `public_id`
- `aliases[]`
- `created_at`
- `created_by`
- `origin`

### 11.2 Visibility

- `node_key` stays internal
- `public_id` is shown in UI and export
- `aliases[]` are shown only in advanced history, import diagnostics, or trace repair views unless explicitly surfaced

### 11.3 Filesystem and Metadata

The canonical mapping shall live in hidden SafeCore metadata and graph storage.

Author-facing documents may also include the visible `public_id` in:

- frontmatter
- directive metadata
- generated requirement blocks

But the document text alone must not be treated as the sole authority for ID allocation.

## 12. Frontend and Backend Flow

### 12.1 Form-Based Create Flow

1. User starts a new artifact using a guided form.
2. Frontend sends selected project and artifact kind to backend.
3. Backend creates `node_key`.
4. Backend allocates next valid `public_id`.
5. Backend persists node and metadata.
6. Frontend receives the stable created artifact.
7. User edits title, description, and trace links without changing the ID.

### 12.2 Document-Based Structured Authoring Flow

1. User inserts a new structured requirement or artifact block.
2. Frontend requests artifact creation from backend, not just a text snippet.
3. Backend returns created artifact with `public_id`.
4. Frontend writes the structured block using the returned `public_id`.
5. Later document edits update content but do not regenerate identity.

### 12.3 Import Flow

1. Sphinx adapter parses legacy source.
2. Adapter extracts legacy IDs and metadata.
3. Backend checks whether artifact already maps to an existing `node_key`.
4. If not, backend creates canonical node.
5. Backend preserves valid legacy ID as primary or alias according to policy.
6. Import diagnostics report collisions, remaps, and alias decisions.

## 13. Validation Rules

The validation engine shall report:

- malformed IDs
- illegal type-code usage
- mismatch between artifact kind and type code
- duplicate primary IDs
- duplicate aliases
- illegal manual edits to generated IDs
- references targeting missing primary IDs or aliases

## 14. Recommended Implementation Notes

### 14.1 Backend

Recommended backend components:

- `IDService`
- `ProjectKeyService`
- `AliasResolutionService`
- `IdentityMigrationService`
- `IdentityValidationService`

### 14.2 Frontend

Frontend responsibilities:

- display IDs clearly
- prevent casual manual edits to generated ID fields
- show alias/history information only in advanced views
- use backend-issued IDs for inserted structured blocks

### 14.3 Export

Export responsibilities:

- always use primary `public_id` unless a migration report explicitly requests alias display
- preserve visible ID in HTML and PDF
- keep cross-references resolvable using primary visible ID

## 15. Worked Examples

### 15.1 New System Requirement

Project:

```text
BCU
```

Artifact kind:

```text
system_requirement
```

Allocated values:

```text
node_key  = 01J0YQ5D9T8Q0EXAMPLE4JY1X7
public_id = BCU-SYS-000041
aliases   = []
```

Later changes:

- title edited
- file moved
- linked to `BCU-SWE2-000018`
- exported to PDF

Result:

```text
public_id = BCU-SYS-000041
```

### 15.2 Legacy Sphinx Import

Imported legacy ID:

```text
REQ_12345
```

Policy outcome:

```text
node_key  = 01J0YQ8T2M8N0EXAMPLE7ZP4H2
public_id = BCU-SWE1-000112
aliases   = ["REQ_12345"]
```

Users can still search `REQ_12345`, but governed exports show:

```text
BCU-SWE1-000112
```

## 16. Final Rule Summary

- identity is service-owned, not author-owned
- `node_key` is the canonical immutable internal identity
- `public_id` is the immutable visible engineering identity
- `aliases[]` preserve old or imported references
- IDs are not derived from titles, file names, or order
- IDs are allocated once and never silently regenerated
- sequence gaps are acceptable and must not be reused
- imports may preserve legacy IDs as primary or alias according to policy

