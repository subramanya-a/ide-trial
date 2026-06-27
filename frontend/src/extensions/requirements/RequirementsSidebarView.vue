<script setup lang="ts">
import type { Artifact, RequirementsGapRow, ValidationSummary } from "../../types/backend";

const props = defineProps<{
  selectedArtifact: Artifact | null;
  validationSummary: ValidationSummary | null;
  gapRows: RequirementsGapRow[];
}>();

const emit = defineEmits<{
  (event: "open-source", artifact: Artifact): void;
  (event: "navigate-artifact", publicId: string): void;
}>();

function normalizeSeverity(value?: string) {
  const normalized = (value ?? "info").trim().toLowerCase();
  return normalized === "error" || normalized === "warning" ? normalized : "info";
}

function gapRowKey(row: RequirementsGapRow, index: number) {
  return row.gapKey || `${row.gapKind}-${row.artifact?.publicId || index}`;
}

function formatLabel(value: string) {
  return value
    .split("_")
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

function sourcePathForArtifact(artifact: Artifact | null) {
  if (!artifact) return "";
  const raw = artifact.fields?.source_path;
  return typeof raw === "string" ? raw : "";
}

function selectedArtifactIssues() {
  if (!props.selectedArtifact) return [];
  return props.gapRows.filter((row) => row.artifact?.publicId === props.selectedArtifact?.publicId);
}

function renderedFieldEntries(artifact: Artifact | null) {
  if (!artifact) return [];
  return Object.entries(artifact.fields ?? {}).filter(([key]) => key !== "source_path");
}

function missingGovernanceMarkers(artifact: Artifact | null) {
  if (!artifact) return [];
  const tags = new Set((artifact.tags ?? []).map((tag) => tag.trim().toLowerCase()).filter(Boolean));
  return ["safety", "security", "legal"].filter((tag) => !tags.has(tag));
}
</script>

<template>
  <div class="extension-pane extension-pane--secondary">
    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Requirements Inspector</strong>
        <span class="muted">{{ selectedArtifact ? selectedArtifact.publicId : "No selection" }}</span>
      </div>

      <template v-if="selectedArtifact">
        <div class="extension-detail-grid">
          <div class="extension-detail">
            <span class="extension-detail__label">Kind</span>
            <strong>{{ formatLabel(selectedArtifact.artifactKind) }}</strong>
          </div>
          <div class="extension-detail">
            <span class="extension-detail__label">Project</span>
            <strong>{{ selectedArtifact.projectKey }}</strong>
          </div>
          <div class="extension-detail">
            <span class="extension-detail__label">Status</span>
            <strong>{{ selectedArtifact.status || "draft" }}</strong>
          </div>
          <div class="extension-detail">
            <span class="extension-detail__label">Workspace Source</span>
            <strong>{{ sourcePathForArtifact(selectedArtifact) || "No linked source file yet" }}</strong>
          </div>
        </div>

        <div class="extension-subsection">
          <strong>{{ selectedArtifact.title }}</strong>
          <div class="extension-tag-row">
            <span v-for="tag in selectedArtifact.tags" :key="tag" class="extension-tag">{{ tag }}</span>
            <span v-if="!selectedArtifact.tags.length" class="muted">No governance tags yet.</span>
          </div>
        </div>

        <div class="extension-subsection">
          <div class="extension-card__header">
            <strong>Missing Tags</strong>
            <span class="muted">{{ missingGovernanceMarkers(selectedArtifact).length }} gap(s)</span>
          </div>
          <div v-if="missingGovernanceMarkers(selectedArtifact).length" class="extension-tag-row">
            <span v-for="tag in missingGovernanceMarkers(selectedArtifact)" :key="tag" class="extension-tag extension-tag--warning">
              Missing {{ tag }}
            </span>
          </div>
          <p v-else class="muted">Core governance tags are present for this artifact.</p>
        </div>

        <div class="extension-subsection">
          <div class="extension-card__header">
            <strong>Field Set</strong>
            <span class="muted">{{ renderedFieldEntries(selectedArtifact).length }} field(s)</span>
          </div>
          <div v-if="renderedFieldEntries(selectedArtifact).length" class="extension-list">
            <div v-for="[key, value] in renderedFieldEntries(selectedArtifact)" :key="key" class="extension-list__item">
              <strong>{{ key }}</strong>
              <span>{{ String(value) }}</span>
            </div>
          </div>
          <p v-else class="muted">No extension-defined fields are attached yet.</p>
        </div>

        <div class="extension-inline-actions">
          <button
            class="button button--small"
            type="button"
            :disabled="!sourcePathForArtifact(selectedArtifact)"
            @click="emit('open-source', selectedArtifact)"
          >
            Open Source
          </button>
          <button class="button button--small" type="button" @click="emit('navigate-artifact', selectedArtifact.publicId)">
            Focus In Explorer
          </button>
        </div>
      </template>

      <p v-else class="muted">Select a requirement from the explorer contribution or a recent gap item to inspect its properties and missing markers here.</p>
    </section>

    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Workspace Gap Summary</strong>
        <span class="muted">{{ validationSummary?.total ?? 0 }} issue(s)</span>
      </div>
      <div class="extension-stats">
        <div class="extension-stat">
          <strong>{{ validationSummary?.errors ?? 0 }}</strong>
          <span>Errors</span>
        </div>
        <div class="extension-stat">
          <strong>{{ validationSummary?.warnings ?? 0 }}</strong>
          <span>Warnings</span>
        </div>
        <div class="extension-stat">
          <strong>{{ validationSummary?.orphanCount ?? 0 }}</strong>
          <span>Orphans</span>
        </div>
        <div class="extension-stat">
          <strong>{{ validationSummary?.unsatisfiedCount ?? 0 }}</strong>
          <span>Unsatisfied</span>
        </div>
        <div class="extension-stat">
          <strong>{{ validationSummary?.unverifiedCount ?? 0 }}</strong>
          <span>Unverified</span>
        </div>
      </div>
    </section>

    <section class="extension-card">
      <div class="extension-card__header">
        <strong>Selected Artifact Issues</strong>
        <span class="muted">{{ selectedArtifactIssues().length }} issue(s)</span>
      </div>
      <div v-if="selectedArtifactIssues().length" class="extension-list">
        <button
          v-for="(issue, index) in selectedArtifactIssues()"
          :key="gapRowKey(issue, index)"
          class="extension-list__item extension-list__item--button"
          type="button"
          @click="issue.artifact?.publicId && emit('navigate-artifact', issue.artifact.publicId)"
        >
          <div class="extension-list__head">
            <span class="extension-badge" :class="`extension-badge--${normalizeSeverity(issue.severity)}`">
              {{ normalizeSeverity(issue.severity).toUpperCase() }}
            </span>
            <strong>{{ formatLabel(issue.gapKind) }}</strong>
          </div>
          <span>{{ issue.summary }}</span>
          <span class="muted">{{ issue.sourcePath || "Use the requirement ID link to navigate." }}</span>
        </button>
      </div>
      <p v-else class="muted">No selected-artifact gap rows are returned by the current dashboard query.</p>
    </section>
  </div>
</template>
