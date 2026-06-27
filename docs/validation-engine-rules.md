# Validation Engine Rules

## 1. Purpose

This document defines the SafeCore validation and gap-detection engine for the requirements workbench.

It covers:

- validation scope
- rule groups
- rule execution flow
- severity model
- policy overrides
- suggested action behavior
- import and migration validation
- performance and audit expectations

This specification aligns with:

- [plugin-api-spec.md](file:///d:/POC/Safecore/golang/docs/plugin-api-spec.md)
- [traceability-graph-schema.md](file:///d:/POC/Safecore/golang/docs/traceability-graph-schema.md)
- [immutable-id-spec.md](file:///d:/POC/Safecore/golang/docs/immutable-id-spec.md)
- [backend-dto-contract.md](file:///d:/POC/Safecore/golang/docs/backend-dto-contract.md)
- [requirements-directive-syntax.md](file:///d:/POC/Safecore/golang/docs/requirements-directive-syntax.md)
- [sphinx-adapter-mapping.md](file:///d:/POC/Safecore/golang/docs/sphinx-adapter-mapping.md)

## 2. Design Goals

The validation engine must:

- detect lifecycle gaps early
- keep engineering traceability trustworthy
- provide actionable guidance, not only error lists
- support policy-driven strictness by project
- distinguish authoring-time incompleteness from release-blocking defects
- remain fast enough for normal interactive use

## 3. Validation Scope

The engine validates the following domains:

- canonical identity
- artifact shape and required fields
- relationship legality
- lifecycle trace completeness
- verification coverage
- structured Markdown authoring blocks
- imported Sphinx mapping quality
- export readiness

## 4. Validation Modes

### 4.1 Realtime Validation

Triggered during editing and focused graph mutations.

Purpose:

- immediate author feedback
- syntax and local integrity checks
- quick gap surfacing

### 4.2 Save-Time Validation

Triggered on structured document reconciliation, major artifact updates, and import operations.

Purpose:

- stronger consistency checks
- relationship legality
- resolvable ID verification

### 4.3 Full Workspace Validation

Triggered manually, before export, before release review, or in governed checkpoints.

Purpose:

- complete graph scan
- coverage and orphan analysis
- duplicate and alias conflicts
- release-readiness assessment

## 5. Severity Model

The engine uses three severities:

- `info`
- `warning`
- `error`

### 5.1 Severity Meaning

- `info`: valid but noteworthy condition, suggestion, or non-blocking improvement
- `warning`: meaningful gap or inconsistency that should be addressed, but may be temporarily acceptable in authoring
- `error`: invalid, conflicting, or policy-blocking condition

### 5.2 Policy Escalation

Projects may escalate a rule:

- from `info` to `warning`
- from `warning` to `error`

Projects may also suppress selected rules where governance permits, but core identity and structural legality rules must not be fully disabled.

## 6. Validation Output Contract

Validation output must align with `ValidationIssueDTO` and `ValidationReportState` from [backend-dto-contract.md](file:///d:/POC/Safecore/golang/docs/backend-dto-contract.md).

Each issue must include:

- stable rule code
- severity
- clear message
- optional source path and line range
- artifact target when applicable
- suggested actions when practical

## 7. Rule Group Overview

Initial validation rule groups:

- `VID`: identity validation
- `VSH`: artifact shape validation
- `VRL`: relationship legality validation
- `VTR`: traceability completeness validation
- `VSG`: satisfaction coverage validation
- `VVR`: verification coverage validation
- `VMD`: Markdown directive validation
- `VIM`: import and migration validation
- `VEX`: export readiness validation

## 8. Identity Validation Rules

### 8.1 VID-001 Duplicate Primary ID

Condition:

- more than one canonical node shares the same `public_id`

Severity:

- always `error`

Suggested actions:

- open conflicting artifacts
- run identity repair flow

### 8.2 VID-002 Alias Collision

Condition:

- alias resolves to more than one `node_key`

Severity:

- always `error`

### 8.3 VID-003 Malformed Primary ID

Condition:

- `public_id` does not match the active ID profile

Default severity:

- `error`

### 8.4 VID-004 Type Code Mismatch

Condition:

- artifact kind and `type_code` do not align with project mapping policy

Default severity:

- `warning`

Escalation example:

- release profile may escalate to `error`

### 8.5 VID-005 Missing Canonical Identity Field

Condition:

- missing `node_key`, `public_id`, `project_key`, or `artifact_kind`

Severity:

- always `error`

## 9. Artifact Shape Validation Rules

### 9.1 VSH-001 Missing Required Title

Condition:

- artifact title is missing or blank

Default severity:

- `error`

### 9.2 VSH-002 Unknown Artifact Kind

Condition:

- `artifact_kind` is not registered by any active domain plugin

Severity:

- always `error`

### 9.3 VSH-003 Missing Required Kind-Specific Field

Condition:

- required profile field is absent

Examples:

- test case missing `test_level`
- system requirement missing required `verification_method` under strict profile

Default severity:

- `warning`

### 9.4 VSH-004 Invalid Status Value

Condition:

- status is outside allowed project vocabulary

Default severity:

- `warning`

### 9.5 VSH-005 Empty Body For Body-Required Artifact

Condition:

- artifact kind requires narrative body and body is empty

Default severity:

- `warning`

## 10. Relationship Legality Rules

### 10.1 VRL-001 Unknown Relationship Kind

Condition:

- relationship kind is not registered

Severity:

- always `error`

### 10.2 VRL-002 Illegal Source-Target Combination

Condition:

- relationship exists between disallowed artifact kinds

Severity:

- always `error`

### 10.3 VRL-003 Disallowed Direction

Condition:

- relationship uses a legal kind in the wrong direction

Example:

- requirement points to test with `verifies` instead of test pointing to requirement

Severity:

- always `error`

Suggested actions:

- replace with reversed relation where deterministic

### 10.4 VRL-004 Self-Relationship Violation

Condition:

- relationship points to the same node where self-links are not permitted

Default severity:

- `warning`

### 10.5 VRL-005 Cardinality Violation

Condition:

- relationship exceeds declared one-to-one or one-to-many policy

Default severity:

- `error`

### 10.6 VRL-006 Disallowed Cycle

Condition:

- cycle detected in a relationship family where cycles are forbidden

Examples:

- `derives_from`
- `implements`

Default severity:

- `error`

## 11. Traceability Completeness Rules

These rules detect lifecycle gaps rather than raw schema invalidity.

### 11.1 VTR-001 Orphan Stakeholder Requirement

Condition:

- stakeholder requirement has no upstream customer context and no downstream refinement where project policy expects both

Default severity:

- `warning`

### 11.2 VTR-002 Orphan System Requirement

Condition:

- system requirement lacks upstream customer or stakeholder derivation

Default severity:

- `warning`

### 11.3 VTR-003 Orphan Software Requirement

Condition:

- software requirement lacks upstream system derivation

Default severity:

- `warning`

### 11.4 VTR-004 Architecture Item Without Requirement Context

Condition:

- architecture item is not linked to any governing requirement or design chain

Default severity:

- `warning`

### 11.5 VTR-005 Design Item Without Architecture Or Requirement Context

Condition:

- design item has no meaningful parent relation

Default severity:

- `warning`

### 11.6 VTR-006 Unused Test Artifact

Condition:

- test case exists but verifies no lifecycle target

Default severity:

- `warning`

### 11.7 VTR-007 Broken Trace Chain

Condition:

- selected release profile expects end-to-end chain, but one or more intermediate lifecycle stages are missing

Example:

- customer requirement -> system requirement exists, but no software, architecture, design, or test coverage where policy requires deeper trace

Default severity:

- `warning`

Release profile:

- may escalate to `error`

## 12. Satisfaction Coverage Rules

### 12.1 VSG-001 Unsatisfied System Requirement

Condition:

- system requirement has no incoming `satisfies` or `implements` relationship

Default severity:

- `warning`

### 12.2 VSG-002 Unsatisfied Software Requirement

Condition:

- software requirement has no incoming `satisfies` or `implements` relationship

Default severity:

- `warning`

## 13. Verification Coverage Rules

### 13.1 VVR-001 Unverified System Requirement

Condition:

- system requirement has no incoming `verifies` relationship

Default severity:

- `warning`

### 13.2 VVR-002 Unverified Software Requirement

Condition:

- software requirement has no incoming `verifies` relationship

Default severity:

- `warning`

### 13.3 VVR-003 Test Without Rationale

Condition:

- test case verifies something, but has no meaningful metadata such as objective, expected result, or rationale under project policy

Default severity:

- `warning`

### 13.4 VVR-004 Verification Method Mismatch

Condition:

- artifact declares `verification_method`, but linked verification artifact type does not satisfy it

Example:

- requirement expects analysis only, but linked evidence is a dynamic test case

Default severity:

- `warning`

### 13.5 VVR-005 Over-Verification Conflict

Condition:

- project policy forbids certain duplicate or conflicting verification allocations

Default severity:

- `info`

## 13. Markdown Directive Validation Rules

### 13.1 VMD-001 Unknown Block Directive

Condition:

- block marker is not recognized by the structured authoring parser

Default severity:

- `error`

### 13.2 VMD-002 Missing Required Directive Metadata

Condition:

- block missing required fields such as `kind`, `id`, or `title`

Default severity:

- `error`

### 13.3 VMD-003 Broken Inline Reference

Condition:

- inline reference such as `@req(...)` or `@id(...)` cannot be resolved

Default severity:

- `warning`

### 13.4 VMD-004 Manual ID Tampering

Condition:

- structured block ID changed in document without valid migration flow

Default severity:

- `error`

Suggested actions:

- restore backend identity
- run identity migration

### 13.5 VMD-005 Unknown Link Kind In Block Metadata

Condition:

- `links` entry references unregistered relationship kind

Default severity:

- `error`

## 14. Import And Migration Validation Rules

### 14.1 VIM-001 Unresolved Legacy Computed Value

Condition:

- imported Sphinx expression such as `[[copy(...)]]` cannot be resolved

Default severity:

- `warning`

### 14.2 VIM-002 Unsupported Legacy Construct

Condition:

- Sphinx feature affects meaning but cannot be mapped canonically

Default severity:

- `warning`

### 14.3 VIM-003 Dead Imported Link

Condition:

- legacy `checks`, `triggers`, or `links` target cannot be resolved

Default severity:

- `warning`

### 14.4 VIM-004 Identity Mapping Conflict

Condition:

- imported legacy ID conflicts with active primary or alias allocation

Severity:

- always `error`

### 14.5 VIM-005 Ambiguous Artifact Classification

Condition:

- imported directive cannot be confidently classified as system requirement, software requirement, architecture item, or design item

Default severity:

- `warning`

Suggested actions:

- review mapping
- choose canonical kind

## 15. Export Readiness Validation Rules

### 15.1 VEX-001 Export Scope Contains Errors

Condition:

- selected export scope contains unresolved `error` level validation issues

Severity:

- always `error`

### 15.2 VEX-002 Missing Required Export Asset

Condition:

- selected export references missing PlantUML or image asset required by export policy

Default severity:

- `warning`

### 15.3 VEX-003 Broken Alias Appendix Reference

Condition:

- export requests alias appendix, but one or more alias mappings are inconsistent

Default severity:

- `error`

## 16. Suggested Action Rules

Suggested actions should be attached when the engine can propose a reasonably safe next step.

Allowed suggestion categories:

- open artifact
- open source
- create relationship
- repair relationship direction
- create missing test
- create upstream requirement
- run identity migration
- review import mapping
- ignore by policy

### 16.1 Suggestion Requirements

- suggestions must never silently mutate canonical data
- suggestions must map to explicit commands
- suggestions must contain enough payload to prefill the next action

## 17. Policy Model

Validation behavior must be policy-driven.

Projects shall support a policy profile with:

- enabled rules
- suppressed rules
- severity overrides
- required trace stages
- required verification coverage by artifact kind
- allowed status vocabularies
- export gating rules

### 17.1 Example Policy Dimensions

- whether customer requirements are mandatory
- whether every software requirement must have architecture coverage
- whether detailed design is mandatory for all software requirements
- whether `SWE5` and `SWE6` separation is enforced
- whether draft items may appear in PDF export

## 18. Execution Order

Recommended validation pass order:

1. identity validation
2. artifact shape validation
3. relationship legality validation
4. document syntax validation
5. traceability completeness validation
6. verification coverage validation
7. import or migration validation when relevant
8. export readiness validation when export scope is requested

Reason:

- later passes depend on earlier structural truth

## 19. Incremental Validation Strategy

Realtime and save-time validation should avoid full graph scans when possible.

Recommended approach:

- revalidate changed artifact
- revalidate directly connected neighbors
- revalidate impacted trace summaries
- run full graph checks only on demand or scheduled checkpoints

## 20. Audit And Explainability

The engine must be explainable.

For every rule:

- code must be stable
- description must be documented
- message must be understandable by engineering users
- issue location must be traceable to artifact or source content

For every suggested action:

- triggering rule must be visible
- resulting command must be explicit

## 21. Performance Expectations

The engine should:

- keep local edit validation responsive
- avoid reparsing unrelated documents on every keystroke
- cache stable indexes where safe
- invalidate caches on artifact, relationship, identity, or policy changes

Recommended targets:

- single-artifact validation feels immediate in normal workspaces
- full workspace validation remains practical for governed review flows

## 22. Release Readiness Profile

Projects may define a stricter release profile.

Typical release profile behavior:

- escalates orphan system and software requirements to `error`
- escalates unsatisfied requirements to `error`
- escalates unverified requirements to `error`
- blocks export when unresolved identity conflicts exist
- blocks release packages when broken trace chains remain in release scope

## 23. Rule Ownership

- SafeCore core owns identity, structure, relationship legality, and export gating rules
- domain plugins contribute additional field and lifecycle rules
- adapter plugins contribute import-quality diagnostics
- final rule execution remains platform-owned

## 24. Initial Minimum Rule Set For Implementation

The first production implementation should include at least:

- `VID-001` duplicate primary ID
- `VID-002` alias collision
- `VID-003` malformed primary ID
- `VSH-001` missing title
- `VSH-002` unknown artifact kind
- `VRL-001` unknown relationship kind
- `VRL-002` illegal source-target combination
- `VRL-003` disallowed direction
- `VTR-002` orphan system requirement
- `VTR-003` orphan software requirement
- `VSG-001` unsatisfied system requirement
- `VSG-002` unsatisfied software requirement
- `VVR-001` unverified system requirement
- `VVR-002` unverified software requirement
- `VMD-002` missing directive metadata
- `VMD-003` broken inline reference
- `VIM-004` identity mapping conflict

## 25. Final Rule Summary

- validation is multi-stage and policy-driven
- identity and structural legality are always enforced
- lifecycle gaps are surfaced explicitly, not hidden
- suggested actions assist the user but never silently rewrite canonical data
- export and release readiness depend on validation profile and scope

