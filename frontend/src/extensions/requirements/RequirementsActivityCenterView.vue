<script setup lang="ts">
import { computed } from "vue";
import type { RequirementsGapRow } from "../../types/backend";

type RequirementGapSummary = {
  publicId: string;
  title: string;
  artifactKind: string;
  sourcePath: string;
  severity: "error" | "warning" | "info";
  issueCount: number;
  summaries: string[];
  gapKinds: string[];
};

const props = defineProps<{
  queryBusy: boolean;
  searchQuery: string;
  gapRows: RequirementsGapRow[];
  selectedArtifactPublicId: string;
  focusedArtifactKinds?: string[];
  focusTitle?: string;
}>();

const emit = defineEmits<{
  (event: "select-artifact", publicId: string): void;
  (event: "clear-focus"): void;
}>();

function formatLabel(value: string) {
  return value
    .split("_")
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

function normalizeSeverity(value?: string): "error" | "warning" | "info" {
  const normalized = (value ?? "info").trim().toLowerCase();
  if (normalized === "error" || normalized === "warning") {
    return normalized;
  }
  return "info";
}

function severityRank(value: "error" | "warning" | "info") {
  if (value === "error") return 3;
  if (value === "warning") return 2;
  return 1;
}

const groupedRows = computed<RequirementGapSummary[]>(() => {
  const buckets = new Map<string, RequirementGapSummary>();

  props.gapRows.forEach((row) => {
    const artifact = row.artifact;
    if (!artifact?.publicId) return;

    const severity = normalizeSeverity(row.severity);
    const existing = buckets.get(artifact.publicId);
    if (existing) {
      existing.issueCount += 1;
      if (severityRank(severity) > severityRank(existing.severity)) {
        existing.severity = severity;
      }
      if (row.summary && !existing.summaries.includes(row.summary)) {
        existing.summaries.push(row.summary);
      }
      if (row.gapKind && !existing.gapKinds.includes(row.gapKind)) {
        existing.gapKinds.push(row.gapKind);
      }
      if (!existing.sourcePath && row.sourcePath) {
        existing.sourcePath = row.sourcePath;
      }
      return;
    }

    buckets.set(artifact.publicId, {
      publicId: artifact.publicId,
      title: artifact.title,
      artifactKind: artifact.artifactKind,
      sourcePath: row.sourcePath || "",
      severity,
      issueCount: 1,
      summaries: row.summary ? [row.summary] : [],
      gapKinds: row.gapKind ? [row.gapKind] : [],
    });
  });

  const query = props.searchQuery.trim().toLowerCase();
  return Array.from(buckets.values())
    .filter((item) => {
      if (props.focusedArtifactKinds?.length && !props.focusedArtifactKinds.includes(item.artifactKind)) {
        return false;
      }
      if (!query) return true;
      return [item.publicId, item.title, item.artifactKind, item.sourcePath, ...item.summaries, ...item.gapKinds]
        .join(" ")
        .toLowerCase()
        .includes(query);
    })
    .sort((left, right) => {
      const severityDelta = severityRank(right.severity) - severityRank(left.severity);
      if (severityDelta !== 0) return severityDelta;
      const issueDelta = right.issueCount - left.issueCount;
      if (issueDelta !== 0) return issueDelta;
      return left.publicId.localeCompare(right.publicId);
    });
});
</script>

<template>
  <div class="requirements-activity-center">
    <div class="requirements-activity-center__header">
      <div>
        <strong>Gap Results</strong>
        <p class="muted">{{ focusTitle || "All requirements with current graph or lifecycle gaps." }}</p>
      </div>
      <div class="extension-inline-actions">
        <span class="muted">{{ queryBusy ? "Refreshing..." : `${groupedRows.length} requirement(s)` }}</span>
        <button v-if="focusTitle || focusedArtifactKinds?.length" class="button button--small" type="button" @click="emit('clear-focus')">
          Clear Focus
        </button>
      </div>
    </div>

    <div v-if="groupedRows.length" class="requirements-results">
      <button
        v-for="item in groupedRows"
        :key="item.publicId"
        class="requirements-result"
        :class="{ 'requirements-result--active': selectedArtifactPublicId === item.publicId }"
        type="button"
        @click="emit('select-artifact', item.publicId)"
      >
        <div class="requirements-result__head">
          <div class="requirements-result__identity">
            <span class="extension-badge" :class="`extension-badge--${item.severity}`">{{ item.severity.toUpperCase() }}</span>
            <strong>{{ item.publicId }}</strong>
            <span class="muted">{{ formatLabel(item.artifactKind) }}</span>
          </div>
          <span class="requirements-result__count">{{ item.issueCount }} gap(s)</span>
        </div>
        <strong class="requirements-result__title">{{ item.title }}</strong>
        <div class="extension-tag-row">
          <span v-for="gapKind in item.gapKinds" :key="gapKind" class="extension-tag extension-tag--warning">
            {{ formatLabel(gapKind) }}
          </span>
        </div>
        <p class="requirements-result__summary">
          {{ item.summaries[0] || "Select this requirement to review detailed correction hints." }}
        </p>
        <span class="muted">{{ item.sourcePath || "No source path linked yet." }}</span>
      </button>
    </div>

    <div v-else class="ide-placeholder requirements-activity-center__empty">
      <p>No gap-bearing requirements match the current query.</p>
      <p class="muted">Adjust the left-side search terms or load a workspace with requirement graph data.</p>
    </div>
  </div>
</template>
