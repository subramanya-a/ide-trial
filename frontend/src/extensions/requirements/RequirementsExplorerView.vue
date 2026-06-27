<script setup lang="ts">
import type {
  Artifact,
  Relationship,
  RequirementsFilterPreset,
  RequirementsGapRow,
  RequirementsTraceMatrixRow,
  ValidationSummary,
} from "../../types/backend";

defineProps<{
  graphBusy: boolean;
  queryBusy: boolean;
  searchQuery: string;
  activePreset: string;
  availablePresets: string[];
  totalArtifacts: number;
  projectKeys: string[];
  artifactCountRows: [string, number][];
  validationSummary: ValidationSummary | null;
  gapRows: RequirementsGapRow[];
  gapCounts: Record<string, number>;
  filterPresets: RequirementsFilterPreset[];
  appliedUserScope: string;
  appliedSavedFilterKey: string;
  traceMatrixRows: RequirementsTraceMatrixRow[];
  recentArtifacts: Artifact[];
  relationships: Relationship[];
  selectedArtifactPublicId: string;
}>();

const emit = defineEmits<{
  (event: "select-artifact", publicId: string): void;
  (event: "open-artifact", artifact: Artifact): void;
  (event: "update:search-query", value: string): void;
  (event: "update:preset", value: string): void;
  (event: "update:saved-filter-key", value: string): void;
  (event: "update:user-scope", value: string): void;
  (event: "refresh-dashboard"): void;
  (event: "drilldown-gap-kind", value: string): void;
  (event: "drilldown-trace-row", row: RequirementsTraceMatrixRow): void;
}>();

function formatLabel(value: string) {
  return value
    .split("_")
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

function normalizeSeverity(value?: string) {
  const normalized = (value ?? "info").trim().toLowerCase();
  return normalized === "error" || normalized === "warning" ? normalized : "info";
}

function gapRowKey(row: RequirementsGapRow, index: number) {
  return row.gapKey || `${row.gapKind}-${row.artifact?.publicId || index}`;
}

function artifactKey(artifact: Artifact) {
  return artifact.nodeKey || artifact.publicId;
}

function countForGap(gapCounts: Record<string, number>, key: string) {
  return gapCounts[key] ?? 0;
}

function presetKey(preset: RequirementsFilterPreset) {
  return preset.key;
}

function traceRowKey(row: RequirementsTraceMatrixRow) {
  return row.key;
}

const userScopeOptions = [
  { key: "all", label: "All Scope" },
  { key: "my_scope", label: "My Scope" },
  { key: "team_scope", label: "Team Scope" },
];
</script>

<template>
  <div class="extension-pane">
    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Requirements Search</strong>
        <span class="muted">{{ graphBusy ? "Loading..." : `${totalArtifacts} artifacts` }}</span>
      </div>
      <label class="field">
        <span class="field__label">Search Gap Results</span>
        <input
          :value="searchQuery"
          class="input input--dense"
          placeholder="Search ID, title, source path, or gap kind"
          @input="emit('update:search-query', ($event.target as HTMLInputElement).value)"
        />
      </label>
      <label class="field">
        <span class="field__label">Gap Preset</span>
        <select
          class="input input--dense"
          :value="activePreset"
          @change="emit('update:preset', ($event.target as HTMLSelectElement).value)"
        >
          <option v-for="preset in availablePresets" :key="preset" :value="preset">
            {{ formatLabel(preset) }}
          </option>
        </select>
      </label>
      <label class="field">
        <span class="field__label">Saved Filter</span>
        <select
          class="input input--dense"
          :value="appliedSavedFilterKey"
          @change="emit('update:saved-filter-key', ($event.target as HTMLSelectElement).value)"
        >
          <option value="">No Saved Filter</option>
          <option v-for="preset in filterPresets" :key="presetKey(preset)" :value="preset.key">
            {{ preset.label }}
          </option>
        </select>
      </label>
      <label class="field">
        <span class="field__label">User Scope</span>
        <select
          class="input input--dense"
          :value="appliedUserScope"
          @change="emit('update:user-scope', ($event.target as HTMLSelectElement).value)"
        >
          <option v-for="option in userScopeOptions" :key="option.key" :value="option.key">
            {{ option.label }}
          </option>
        </select>
      </label>
      <div class="extension-stats">
        <div class="extension-stat">
          <strong>{{ projectKeys.length }}</strong>
          <span>Projects</span>
        </div>
        <div class="extension-stat">
          <strong>{{ validationSummary?.errors ?? 0 }}</strong>
          <span>Errors</span>
        </div>
        <div class="extension-stat">
          <strong>{{ validationSummary?.unsatisfiedCount ?? 0 }}</strong>
          <span>Unsatisfied</span>
        </div>
        <div class="extension-stat">
          <strong>{{ relationships.length }}</strong>
          <span>Links</span>
        </div>
      </div>
      <div v-if="artifactCountRows.length" class="extension-tag-row">
        <span v-for="[kind, count] in artifactCountRows" :key="kind" class="extension-tag">
          {{ formatLabel(kind) }} · {{ count }}
        </span>
      </div>
      <div class="extension-inline-actions">
        <span class="muted">Saved filter: {{ appliedSavedFilterKey || "none" }}</span>
        <span class="muted">User scope: {{ formatLabel(appliedUserScope) }}</span>
        <button class="button button--small" type="button" :disabled="queryBusy" @click="emit('refresh-dashboard')">Refresh</button>
      </div>
      <p v-if="!artifactCountRows.length" class="muted">
        The requirements extension will populate once backend-issued artifacts exist in the workspace.
      </p>
    </section>

    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Gap Dashboard</strong>
        <span class="muted">{{ queryBusy ? "Refreshing..." : `${gapRows.length} row(s)` }}</span>
      </div>
      <div class="extension-tag-row">
        <button
          class="extension-tag extension-tag--warning"
          type="button"
          @click="emit('drilldown-gap-kind', 'missing_incoming')"
        >
          Missing Incoming · {{ countForGap(gapCounts, "missing_incoming") }}
        </button>
        <button
          class="extension-tag extension-tag--warning"
          type="button"
          @click="emit('drilldown-gap-kind', 'missing_outgoing')"
        >
          Missing Outgoing · {{ countForGap(gapCounts, "missing_outgoing") }}
        </button>
        <button class="extension-tag extension-tag--warning" type="button" @click="emit('drilldown-gap-kind', 'unsatisfied')">
          Unsatisfied · {{ countForGap(gapCounts, "unsatisfied") }}
        </button>
        <button class="extension-tag extension-tag--warning" type="button" @click="emit('drilldown-gap-kind', 'unverified')">
          Unverified · {{ countForGap(gapCounts, "unverified") }}
        </button>
      </div>
      <div v-if="gapRows.length" class="extension-list">
        <button
          v-for="(row, index) in gapRows.slice(0, 8)"
          :key="gapRowKey(row, index)"
          class="extension-list__item extension-list__item--button"
          type="button"
          :disabled="!row.artifact?.publicId"
          @click="row.artifact?.publicId && emit('select-artifact', row.artifact.publicId)"
        >
          <div class="extension-list__head">
            <span class="extension-badge" :class="`extension-badge--${normalizeSeverity(row.severity)}`">
              {{ normalizeSeverity(row.severity).toUpperCase() }}
            </span>
            <strong>{{ row.artifact.publicId }}</strong>
            <span class="muted">{{ formatLabel(row.gapKind) }}</span>
          </div>
          <span>{{ row.summary }}</span>
          <span class="muted">{{ row.sourcePath || "Navigate through the inspector to review the source." }}</span>
        </button>
      </div>
      <p v-else class="muted">No query-backed gap rows are currently returned for this workspace slice.</p>
    </section>

    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Trace Matrix</strong>
        <span class="muted">{{ traceMatrixRows.length }} row(s)</span>
      </div>
      <div v-if="traceMatrixRows.length" class="extension-list">
        <button
          v-for="row in traceMatrixRows"
          :key="traceRowKey(row)"
          class="extension-list__item extension-list__item--button"
          type="button"
          @click="emit('drilldown-trace-row', row)"
        >
          <div class="extension-list__head">
            <strong>{{ row.label }}</strong>
            <span class="muted">{{ row.linkedRelationshipCount }} links</span>
          </div>
          <span class="muted">
            Sources {{ row.coveredSourceCount }}/{{ row.sourceArtifactCount }} covered · Uncovered {{ row.uncoveredSourceCount }}
          </span>
        </button>
      </div>
      <p v-else class="muted">Trace matrix coverage rows will appear once matching lifecycle artifacts exist in the workspace graph.</p>
    </section>

    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Saved Filters</strong>
        <span class="muted">{{ filterPresets.length }} preset(s)</span>
      </div>
      <div v-if="filterPresets.length" class="extension-tag-row">
        <button
          v-for="preset in filterPresets"
          :key="presetKey(preset)"
          class="extension-tag"
          :class="{ 'extension-tag--active': appliedSavedFilterKey === preset.key }"
          type="button"
          :title="preset.description || preset.label"
          @click="emit('update:saved-filter-key', preset.key)"
        >
          {{ preset.label }}
        </button>
      </div>
      <p v-else class="muted">Saved extension filter presets will appear here when the backend exposes them.</p>
    </section>

    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Recent Requirements</strong>
        <span class="muted">{{ recentArtifacts.length }} tracked</span>
      </div>
      <div v-if="recentArtifacts.length" class="extension-list">
        <button
          v-for="artifact in recentArtifacts"
          :key="artifactKey(artifact)"
          class="extension-list__item extension-list__item--button"
          :class="{ 'extension-list__item--active': selectedArtifactPublicId === artifact.publicId }"
          type="button"
          @click="emit('select-artifact', artifact.publicId)"
        >
          <div class="extension-list__head">
            <strong>{{ artifact.publicId }}</strong>
            <span class="muted">{{ formatLabel(artifact.artifactKind) }}</span>
          </div>
          <span>{{ artifact.title }}</span>
          <span class="muted">{{ artifact.projectKey }}{{ artifact.status ? ` · ${artifact.status}` : "" }}</span>
          <div class="extension-inline-actions">
            <span v-if="artifact.tags.length" class="muted">{{ artifact.tags.join(", ") }}</span>
            <button class="button button--small" type="button" @click.stop="emit('open-artifact', artifact)">Open</button>
          </div>
        </button>
      </div>
      <p v-else class="muted">Recent extension-owned requirement entries appear here once requirements are captured.</p>
    </section>
  </div>
</template>
