# Backend Package Structure And Service Skeleton

## 1. Purpose

This document defines the recommended Go backend package structure and service skeleton for implementing the SafeCore requirements workbench inside the current Wails application.

It converts the approved design set into:

- concrete package boundaries
- backend service responsibilities
- Wails command grouping
- incremental migration path from the current codebase
- recommended implementation order

This specification aligns with:

- [plugin-api-spec.md](file:///d:/POC/Safecore/golang/docs/plugin-api-spec.md)
- [traceability-graph-schema.md](file:///d:/POC/Safecore/golang/docs/traceability-graph-schema.md)
- [backend-dto-contract.md](file:///d:/POC/Safecore/golang/docs/backend-dto-contract.md)
- [validation-engine-rules.md](file:///d:/POC/Safecore/golang/docs/validation-engine-rules.md)
- [id-service-and-allocation-flow.md](file:///d:/POC/Safecore/golang/docs/id-service-and-allocation-flow.md)
- [requirements-workbench-development-plan.md](file:///d:/POC/Safecore/golang/docs/requirements-workbench-development-plan.md)

## 2. Current Backend Shape

The current app already has a workable thin-shell pattern:

- Wails entrypoint in [app.go](file:///d:/POC/Safecore/golang/app/app.go)
- transport types in [types.go](file:///d:/POC/Safecore/golang/app/internal/api/types.go)
- application services in `app/internal/app`

Current strengths:

- Wails methods are mostly thin delegators
- DTOs already live in a dedicated package
- workspace, export, indexing, and watcher concerns are partially separated by file

Current constraint:

- `internal/app` is still broad and will become crowded if requirements, graph, validation, plugin, and import logic are added directly into the same package

## 3. Packaging Goals

The backend package layout must:

- preserve the current Wails-friendly entrypoint structure
- keep transport DTOs separate from core domain logic
- isolate canonical graph and ID services from workspace shell features
- support first-party plugins without making everything a plugin prematurely
- allow phased migration from the current `internal/app` package

## 4. Recommended Top-Level Backend Layout

Recommended structure under `app/internal/`:

```text
internal/
  api/
  app/
  platform/
  workbench/
  plugins/
```

### 4.1 Package Roles

- `api/`
  - Wails-facing request and response DTOs
  - bridge-safe transport types only

- `app/`
  - composition root for backend services
  - startup wiring
  - service container assembly
  - temporary home for current workspace features during migration

- `platform/`
  - reusable backend infrastructure and shared services
  - files, metadata, event bus, logging, indexes, persistence helpers

- `workbench/`
  - canonical lifecycle core
  - graph, identity, validation, authoring reconciliation, query, import/export orchestration

- `plugins/`
  - first-party plugin registrations and adapter implementations

## 5. Recommended Detailed Package Structure

Recommended near-term structure:

```text
app/internal/
  api/
    types.go
    requirements_types.go
    graph_types.go
    validation_types.go
    import_export_types.go

  app/
    bootstrap.go
    container.go
    services.go
    workspace_bootstrap.go
    workspace_export.go
    workspace_git.go
    workspace_index.go
    workspace_tree.go
    workspace_watch.go

  platform/
    files/
      service.go
      workspace_paths.go
    metadata/
      service.go
      workspace_store.go
    events/
      bus.go
    logging/
      logger.go
    search/
      service.go
    persistence/
      json_store.go
      locks.go

  workbench/
    artifacts/
      service.go
      repository.go
    graph/
      service.go
      models.go
      repository.go
      queries.go
    ids/
      service.go
      counter_store.go
      resolver.go
      audit.go
    validation/
      engine.go
      policies.go
      rules/
        identity.go
        artifact_shape.go
        relationships.go
        traceability.go
        verification.go
        markdown.go
        import_rules.go
        export_rules.go
    authoring/
      parser.go
      reconcile.go
      references.go
    importers/
      service.go
      sphinx/
        adapter.go
        parser.go
        mapper.go
        diagnostics.go
    exports/
      service.go
      html.go
      pdf.go
      trace_scope.go
    plugins/
      registry.go
      runtime.go

  plugins/
    requirements/
      register.go
      artifact_types.go
      rules.go
      commands.go
    arch/
      register.go
      artifact_types.go
      rules.go
      assets.go
    test/
      register.go
      artifact_types.go
      rules.go
    sphinxadapter/
      register.go
```

## 6. Why This Structure Fits The Current Codebase

It preserves your current pattern instead of replacing it with a framework-heavy layout.

Specifically:

- [app.go](file:///d:/POC/Safecore/golang/app/app.go) stays the Wails bridge surface
- [types.go](file:///d:/POC/Safecore/golang/app/internal/api/types.go) stays the API contract package
- existing workspace features in `internal/app` can keep working while the new workbench core is introduced beside them

This avoids a destabilizing rewrite.

## 7. Composition Root Design

The `internal/app` package should become the backend composition root rather than the long-term home of all business logic.

Recommended responsibilities for `internal/app`:

- construct platform services
- construct workbench services
- register first-party plugins
- expose high-level facades to `main.App`

### 7.1 Recommended Container Shape

Conceptual example:

```go
type ServiceContainer struct {
    Bootstrap   *BootstrapService
    Workspace   *WorkspaceShellService
    Workbench   *WorkbenchFacade
    Export      *ExportFacade
}
```

This gives `main.App` a small number of stable facades instead of many low-level services.

## 8. Wails Bridge Layer

The Wails bridge should stay thin and orchestration-free.

Recommended `main.App` responsibilities:

- accept Wails calls
- invoke dialogs or runtime-only shell APIs
- delegate business behavior to container services
- emit desktop events

Not recommended inside `main.App`:

- graph mutations
- validation logic
- ID allocation logic
- Sphinx parsing
- Markdown reconciliation

## 9. Recommended Wails Command Grouping

The current app exposes many direct methods on `main.App`.

That is acceptable for Wails, but the implementation behind them should map to grouped services.

### 9.1 Existing Command Group

Current shell/workspace commands:

- startup and workspace bootstrap
- document read/save
- tree operations
- index/search
- Git operations
- file watch
- PDF export

### 9.2 New Workbench Command Group

Recommended additions:

- `GetGraphWorkspaceState`
- `CreateArtifact`
- `UpdateArtifact`
- `DeleteArtifact`
- `CreateRelationship`
- `DeleteRelationship`
- `QueryGraph`
- `SearchArtifacts`
- `ValidateGraph`
- `ParseStructuredDocument`
- `ReconcileStructuredDocument`
- `ProbeSphinxProject`
- `ImportSphinxProject`
- `ResolveArtifactId`
- `ExportTraceDocument`
- `MigrateArtifactIdentity`

### 9.3 Command Wiring Pattern

Recommended bridge pattern:

```go
func (a *App) CreateArtifact(req api.CreateArtifactRequest) (api.CreateArtifactResult, error) {
    return a.workbench.CreateArtifact(req)
}
```

The bridge method stays simple while the workbench facade owns orchestration.

## 10. Backend Facade Recommendation

Recommended high-level service facades:

### 10.1 Workspace Shell Facade

Purpose:

- existing workspace root, tree, document, index, Git, and watcher behavior

Recommended package:

- `internal/app`

### 10.2 Workbench Facade

Purpose:

- lifecycle artifact creation
- graph mutation
- validation
- structured authoring reconciliation
- trace queries
- ID resolution

Recommended package:

- `internal/workbench`

### 10.3 Import Export Facade

Purpose:

- Sphinx probing and import
- governed HTML/PDF trace export

Recommended package:

- `internal/workbench/importers`
- `internal/workbench/exports`

## 11. Core Service Boundaries

### 11.1 Artifact Service

Responsibilities:

- create and update artifacts
- load artifact detail
- coordinate with ID service and graph service

Must not own:

- raw counter allocation
- plugin registry setup

### 11.2 Graph Service

Responsibilities:

- canonical node and relationship persistence
- trace traversal
- graph queries

Must not own:

- Wails command wiring
- document parsing

### 11.3 ID Service

Responsibilities:

- `node_key` issuance
- `public_id` allocation
- alias resolution
- migration and repair

Must remain isolated because identity rules are critical and cross-cutting.

### 11.4 Validation Engine

Responsibilities:

- execute platform-owned and plugin-contributed validation rules
- produce `ValidationIssueDTO` output
- support incremental and full validation modes

### 11.5 Authoring Reconciliation Service

Responsibilities:

- parse structured Markdown blocks
- resolve inline references
- reconcile authored text with canonical graph state

### 11.6 Import Service

Responsibilities:

- orchestrate adapter probing and import
- invoke Sphinx adapter mapping
- call ID service and graph service
- produce import diagnostics

### 11.7 Export Service

Responsibilities:

- compute export scope
- validate export readiness
- render HTML/PDF trace packages

## 12. Plugin Runtime Placement

The plugin runtime belongs inside `internal/workbench/plugins`, not at the Wails edge.

Why:

- plugins extend lifecycle semantics, not desktop shell behavior
- plugin registration needs direct access to graph, validation, and import/export registries

Recommended runtime responsibilities:

- load first-party plugin manifests
- register artifact types
- register relationship types
- register validation rules
- register commands and importers/exporters

## 13. DTO Package Strategy

The current [types.go](file:///d:/POC/Safecore/golang/app/internal/api/types.go) already mixes startup, workbench shell, index, Git, and export DTOs.

Recommended next step:

- keep `internal/api` as the transport package
- split DTO definitions by capability once the new workbench APIs are added

Recommended files:

- `types.go` for existing shell DTOs
- `requirements_types.go`
- `graph_types.go`
- `validation_types.go`
- `import_export_types.go`

This keeps compile-time ergonomics without scattering Wails DTOs across domain packages.

## 14. Repository Strategy

The first implementation does not need a database-first repository layer.

Recommended persistence direction:

- hidden SafeCore workspace metadata under `.safecore`
- JSON-backed normalized stores first
- repository interfaces around graph, ID counter state, alias index, and validation cache

Recommended repository boundaries:

- `graph.Repository`
- `ids.CounterStore`
- `ids.IdentityIndex`
- `artifacts.Repository`
- `validation.PolicyStore`

## 15. Suggested Initial Service Interfaces

### 15.1 Workbench Facade

Conceptual example:

```go
type WorkbenchFacade interface {
    GetGraphWorkspaceState(req api.GraphWorkspaceStateRequest) (api.GraphWorkspaceState, error)
    CreateArtifact(req api.CreateArtifactRequest) (api.CreateArtifactResult, error)
    UpdateArtifact(req api.UpdateArtifactRequest) (api.ArtifactResult, error)
    CreateRelationship(req api.CreateRelationshipRequest) (api.RelationshipResult, error)
    QueryGraph(req api.GraphQueryRequest) (api.GraphQueryResponse, error)
    ValidateGraph(req api.ValidationReportRequest) (api.ValidationReportState, error)
    ParseStructuredDocument(req api.ParseStructuredDocumentRequest) (api.ParseStructuredDocumentResult, error)
    ReconcileStructuredDocument(req api.ReconcileStructuredDocumentRequest) (api.ReconcileStructuredDocumentResult, error)
    ResolveArtifactId(req api.ResolveArtifactIdRequest) (api.ResolveArtifactIdResult, error)
    MigrateArtifactIdentity(req api.MigrateArtifactIdentityRequest) (api.MigrateArtifactIdentityResult, error)
}
```

### 15.2 Import Export Facade

Conceptual example:

```go
type LifecycleIOFacade interface {
    ProbeSphinxProject(req api.ProbeSphinxProjectRequest) (api.ProbeSphinxProjectResult, error)
    ImportSphinxProject(req api.ImportSphinxProjectRequest) (api.ImportProjectResult, error)
    ExportTraceDocument(req api.ExportTraceDocumentRequest) (api.ExportTraceDocumentResult, error)
}
```

## 16. Migration Path From Current `internal/app`

This must be phased, not a big-bang rewrite.

### 16.1 Phase A

- keep all current workspace shell code in `internal/app`
- add new `internal/workbench` packages beside it
- wire new workbench facade from `main.App`

### 16.2 Phase B

- move shared file and metadata helpers from `internal/app` into `internal/platform`
- keep public behavior unchanged

### 16.3 Phase C

- introduce plugin registry and first-party plugin registration
- move lifecycle-specific rules out of ad hoc services into plugin contributions

### 16.4 Phase D

- refine `internal/app` into a pure composition and shell package

## 17. Incremental Build Order

Recommended implementation order:

1. add new DTO files under `internal/api`
2. add `internal/workbench/ids`
3. add `internal/workbench/graph`
4. add `internal/workbench/artifacts`
5. add `internal/workbench/validation`
6. add `internal/workbench/authoring`
7. add `internal/workbench/plugins`
8. add `internal/workbench/importers/sphinx`
9. add `internal/workbench/exports`
10. wire `WorkbenchFacade` into `internal/app/container.go`
11. expose Wails methods in [app.go](file:///d:/POC/Safecore/golang/app/app.go)

## 18. Minimal Production Skeleton

If you want the fastest safe implementation start, begin with this minimum:

```text
internal/
  api/
    requirements_types.go
  app/
    container.go
  workbench/
    ids/
      service.go
    graph/
      service.go
      models.go
    artifacts/
      service.go
    validation/
      engine.go
    plugins/
      registry.go
```

That is enough to start:

- artifact creation
- ID allocation
- graph persistence
- basic validation
- plugin registration

## 19. Testing Package Guidance

Recommended package-local tests:

- `workbench/ids`
  - allocation concurrency
  - alias collisions
  - migration behavior

- `workbench/graph`
  - node and relationship persistence
  - query traversal

- `workbench/validation`
  - rule execution
  - policy override behavior

- `workbench/authoring`
  - Markdown parse and reconcile

- `workbench/importers/sphinx`
  - directive mapping
  - computed field handling
  - legacy ID policy behavior

## 20. Dependency Direction Rules

To keep the architecture clean, enforce these dependency rules:

- `api` depends on nothing in `workbench`
- `app` may depend on `api`, `platform`, `workbench`, and `plugins`
- `platform` must not depend on `workbench`
- `workbench` may depend on `platform` but not on `app`
- first-party `plugins` may depend on `workbench` registries and models but not on `app`

This prevents the Wails shell layer from leaking inward.

## 21. Anti-Patterns To Avoid

- adding graph and ID logic directly into [app.go](file:///d:/POC/Safecore/golang/app/app.go)
- expanding `internal/app` into the permanent home of all lifecycle logic
- mixing Wails dialog concerns with import or validation services
- duplicating DTO structs inside domain packages
- letting plugin implementations bypass graph or ID services

## 22. Initial File Creation Plan

Recommended first concrete files to add in code:

- `app/internal/app/container.go`
- `app/internal/app/services.go`
- `app/internal/api/requirements_types.go`
- `app/internal/workbench/ids/service.go`
- `app/internal/workbench/ids/counter_store.go`
- `app/internal/workbench/graph/models.go`
- `app/internal/workbench/graph/service.go`
- `app/internal/workbench/artifacts/service.go`
- `app/internal/workbench/validation/engine.go`
- `app/internal/workbench/plugins/registry.go`

## 23. Final Rule Summary

- keep `main.App` thin
- keep `internal/api` as the transport contract layer
- evolve `internal/app` into a composition root and shell facade layer
- place canonical lifecycle logic in `internal/workbench`
- place reusable infrastructure in `internal/platform`
- place first-party plugin registrations in `internal/plugins`
- migrate incrementally without destabilizing the current desktop workspace features

