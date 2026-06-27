# Plugin API Specification

## 1. Purpose

This document defines the SafeCore internal plugin contract for first-party domain plugins and controlled adapter plugins.

It covers:

- plugin categories
- registration model
- lifecycle hooks
- required capabilities
- backend service contracts
- frontend extension surfaces
- security boundaries
- versioning and compatibility rules

This specification is intended for:

- `requirements`
- `arch`
- `test`
- `sphinx-adapter`

## 2. Design Goals

The plugin model must:

- keep the SafeCore canonical graph in the core platform
- allow domain plugins to add behavior without owning core identity or persistence rules
- isolate external toolchains such as Sphinx and PlantUML behind adapters
- enable future built-in and controlled third-party extensions without turning the core into a monolith

## 3. Plugin Categories

### 3.1 Domain Plugins

Domain plugins add lifecycle behavior and domain-specific UX on top of the SafeCore canonical graph.

Examples:

- `requirements`
- `arch`
- `test`

### 3.2 Adapter Plugins

Adapter plugins integrate external formats, toolchains, or legacy systems.

Examples:

- `sphinx-adapter`
- future `reqif-adapter`
- future `doors-adapter`

### 3.3 Platform Services

Platform services are not plugins.

They are SafeCore-owned core capabilities consumed by plugins:

- graph service
- ID service
- validation engine
- export service
- search service
- metadata service
- filesystem service

## 4. Architectural Rules

- Plugins must not own canonical identity generation.
- Plugins must not bypass the graph service for first-class lifecycle artifacts.
- Plugins must not write arbitrary hidden metadata outside the approved plugin metadata area.
- Adapter plugins must not redefine the SafeCore canonical node and link model.
- Frontend plugins must use backend-issued DTOs and commands, not self-defined hidden state models for canonical data.

## 5. Plugin Manifest Contract

Each plugin must declare a manifest.

Minimum manifest fields:

```ts
type PluginManifest = {
  pluginId: string;
  displayName: string;
  version: string;
  category: "domain" | "adapter";
  apiVersion: string;
  description: string;
  dependsOn?: string[];
  providesCapabilities: PluginCapability[];
};
```

### 5.1 Manifest Rules

- `pluginId` must be globally unique within the SafeCore installation
- `pluginId` must be stable across versions
- `apiVersion` must target the SafeCore plugin API version, not the plugin’s own release version
- `dependsOn` may reference core plugins or adapter plugins, but circular dependencies are forbidden

## 6. Capability Model

Plugins register declared capabilities.

```ts
type PluginCapability =
  | "artifact-types"
  | "relationship-types"
  | "validation-rules"
  | "importers"
  | "exporters"
  | "ui-views"
  | "commands"
  | "renderers"
  | "query-presets"
  | "asset-handlers";
```

### 6.1 Example

- `requirements` provides:
  - `artifact-types`
  - `validation-rules`
  - `ui-views`
  - `commands`
  - `query-presets`

- `sphinx-adapter` provides:
  - `importers`
  - `exporters`
  - `commands`

## 7. Backend Plugin Interface

The backend plugin interface shall be the source of truth for lifecycle integration.

Recommended conceptual interface:

```ts
type SafeCoreBackendPlugin = {
  manifest: PluginManifest;
  register(ctx: PluginRegisterContext): Promise<void> | void;
  activate?(ctx: PluginRuntimeContext): Promise<void> | void;
  deactivate?(): Promise<void> | void;
};
```

### 7.1 Register Context

The register phase allows plugins to declare static contributions:

```ts
type PluginRegisterContext = {
  artifactRegistry: ArtifactTypeRegistry;
  relationshipRegistry: RelationshipTypeRegistry;
  validationRegistry: ValidationRuleRegistry;
  commandRegistry: CommandRegistry;
  queryRegistry: QueryPresetRegistry;
  importerRegistry: ImporterRegistry;
  exporterRegistry: ExporterRegistry;
  rendererRegistry: RendererRegistry;
  assetHandlerRegistry: AssetHandlerRegistry;
};
```

### 7.2 Runtime Context

The runtime context gives controlled access to SafeCore services:

```ts
type PluginRuntimeContext = {
  graph: GraphService;
  ids: IDService;
  metadata: MetadataService;
  files: FileSystemService;
  search: SearchService;
  validation: ValidationEngine;
  exports: ExportService;
  events: EventBus;
  logger: PluginLogger;
};
```

## 8. Frontend Plugin Interface

Frontend plugins contribute views, panels, forms, commands, and inspectors.

Recommended conceptual interface:

```ts
type SafeCoreFrontendPlugin = {
  manifest: PluginManifest;
  registerUI(ctx: FrontendPluginRegisterContext): void;
};
```

### 8.1 Frontend Contribution Points

```ts
type FrontendPluginRegisterContext = {
  viewRegistry: ViewRegistry;
  panelRegistry: PanelRegistry;
  commandPaletteRegistry: CommandPaletteRegistry;
  formRegistry: FormRegistry;
  detailInspectorRegistry: DetailInspectorRegistry;
  graphActionRegistry: GraphActionRegistry;
};
```

### 8.2 Frontend Rules

- UI contributions may render plugin-specific screens and forms
- UI contributions must not generate canonical IDs locally
- UI contributions must use backend APIs for create, update, import, and validation of first-class artifacts

## 9. Artifact Type Registration

Only domain plugins may register first-class artifact types.

Example conceptual contract:

```ts
type ArtifactTypeContribution = {
  kind: string;
  displayName: string;
  typeCode: string;
  category: "requirement" | "architecture" | "design" | "test" | "asset" | "document";
  defaultFields: ArtifactFieldDefinition[];
  createPolicy: ArtifactCreatePolicy;
  validationProfile?: string;
};
```

### 9.1 Rules

- `kind` must be unique
- `typeCode` must align with the immutable ID spec
- field definitions may extend the artifact schema, but core identity fields remain platform-owned

## 10. Relationship Type Registration

Plugins may register allowed relationship types.

```ts
type RelationshipTypeContribution = {
  kind: string;
  displayName: string;
  sourceKinds: string[];
  targetKinds: string[];
  cardinality?: "one-to-one" | "one-to-many" | "many-to-many";
  symmetric?: boolean;
  transitive?: boolean;
  exportVisible?: boolean;
};
```

### 10.1 Rules

- relationship kinds must be globally unique
- source and target restrictions must be explicit
- graph validation must enforce registered relationship rules

## 11. Validation Rule Registration

Plugins may contribute validation rules, but validation execution remains platform-owned.

```ts
type ValidationRuleContribution = {
  ruleId: string;
  displayName: string;
  severity: "info" | "warning" | "error";
  appliesToKinds?: string[];
  evaluate: ValidationRuleHandler;
};
```

### 11.1 Validation Rule Rules

- rules may read graph state through approved APIs
- rules must not mutate graph state directly during evaluation
- rules may provide suggested actions

## 12. Command Registration

Plugins may expose domain commands to menus, context menus, and the command palette.

```ts
type PluginCommand = {
  commandId: string;
  title: string;
  when?: string;
  run: CommandHandler;
};
```

Examples:

- `requirements.createCustomerRequirement`
- `requirements.createSoftwareRequirement`
- `arch.linkDiagramToRequirement`
- `test.showUnverifiedRequirements`
- `sphinx.importProject`

## 13. Importer Contract

Adapter plugins may register importers for legacy ecosystems.

```ts
type ImporterContribution = {
  importerId: string;
  displayName: string;
  accepts: ImportSourceDefinition[];
  probe: ImportProbeHandler;
  import: ImportExecuteHandler;
};
```

### 13.1 Import Rules

- importers must not allocate canonical IDs outside the ID service
- importers must report mappings, conflicts, and alias decisions
- importers must return structured diagnostics

## 14. Exporter Contract

Plugins may register exporter contributions, but the export pipeline remains orchestrated by SafeCore core services.

```ts
type ExporterContribution = {
  exporterId: string;
  displayName: string;
  formats: ("html" | "pdf" | "json" | "legacy-adapter-output")[];
  supportsArtifactKinds?: string[];
  export: ExportExecuteHandler;
};
```

### 14.1 Export Rules

- exports must use canonical graph data and primary public IDs
- exports may include plugin-specific content sections
- exports must not mutate canonical graph state

## 15. Renderer and Asset Handler Contributions

Plugins may contribute renderers or asset handlers for plugin-owned content.

Examples:

- PlantUML asset renderer
- architecture image reference handler
- requirement summary block renderer

Rules:

- renderers must be deterministic and safe
- asset handlers must enforce path and type rules

## 16. Event Model

The plugin runtime shall expose an event bus for non-destructive reactions.

Example events:

- `artifact.created`
- `artifact.updated`
- `artifact.deleted`
- `relationship.created`
- `relationship.deleted`
- `import.completed`
- `validation.completed`
- `export.completed`

Rules:

- event handlers may trigger follow-up logic
- event handlers must not create recursive uncontrolled loops
- event-driven writes must remain explicit and auditable

## 17. Security and Isolation Rules

- Plugins must not access arbitrary filesystem paths without approved file service APIs
- Plugins must not execute arbitrary shell commands directly
- Adapter plugins that invoke external tools must declare tool dependencies explicitly
- Plugin logs must be namespaced by plugin ID

## 18. Versioning and Compatibility

### 18.1 API Versioning

- SafeCore shall version the plugin API independently from plugin releases
- breaking API changes require a new `apiVersion`
- plugins targeting incompatible API versions must fail fast with clear diagnostics

### 18.2 Migration Rules

- plugins may version their own internal schema
- migration of plugin-owned metadata must occur through explicit migration handlers
- canonical graph migration remains a platform responsibility

## 19. First-Party Plugin Profiles

### 19.1 Requirements Plugin

Must contribute:

- artifact kinds for requirement families
- trace relationship rules
- validation rules
- create and edit forms
- search presets
- requirement dashboards

### 19.2 Architecture Plugin

Must contribute:

- architecture and design artifact kinds
- PlantUML and image asset support
- architecture relationship rules
- architecture detail views

### 19.3 Test Plugin

Must contribute:

- test artifact kinds
- verification relationship rules
- unverified and over-verified query presets
- test coverage views

### 19.4 Sphinx Adapter

Must contribute:

- importers for Sphinx project structures
- mapping diagnostics
- optional transitional exporter or publish bridge if approved later

## 20. Recommended Implementation Sequence

1. implement backend plugin manifest and registration model
2. implement core registries
3. implement runtime context services
4. implement frontend contribution registries
5. onboard `requirements` as the reference plugin
6. onboard `sphinx-adapter`
7. onboard `arch`
8. onboard `test`

## 21. Final Rule Summary

- SafeCore owns canonical identity, graph, validation, and export orchestration
- plugins extend behavior through explicit registries
- domain plugins contribute semantics and UX
- adapter plugins contribute import and integration logic
- no plugin may bypass the canonical graph or ID service for first-class lifecycle data

