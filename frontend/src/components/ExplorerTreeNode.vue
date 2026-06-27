<script setup lang="ts">
import { computed } from "vue";
import AppIcon from "./AppIcon.vue";
import type { WorkspaceTreeNode } from "../types/backend";

const props = defineProps<{
  node: WorkspaceTreeNode;
  expandedPaths: string[];
  selectedPath: string;
}>();

const emit = defineEmits<{
  (e: "toggle", path: string): void;
  (e: "select", node: WorkspaceTreeNode): void;
  (e: "create-folder", node: WorkspaceTreeNode): void;
  (e: "create-doc", node: WorkspaceTreeNode): void;
  (e: "rename", node: WorkspaceTreeNode): void;
  (e: "delete", node: WorkspaceTreeNode): void;
  (e: "move", payload: { sourceRelative: string; targetParentPath: string }): void;
  (e: "contextmenu", payload: { node: WorkspaceTreeNode; x: number; y: number }): void;
}>();

const isFolderLike = computed(() => props.node.nodeType === "folder" || props.node.nodeType === "workspace");
const isExpanded = computed(() =>
  props.node.nodeType === "workspace" || props.expandedPaths.includes(props.node.relativePath),
);
const isSelected = computed(() => props.selectedPath === props.node.relativePath);
function toggleNode() {
  if (isFolderLike.value && props.node.nodeType !== "workspace") {
    emit("toggle", props.node.relativePath);
  }
}

function handleDrop(event: DragEvent) {
  event.preventDefault();
  if (!isFolderLike.value) {
    return;
  }
  const sourceRelative = event.dataTransfer?.getData("text/workspace-path");
  if (!sourceRelative || sourceRelative === props.node.relativePath) {
    return;
  }
  emit("move", { sourceRelative, targetParentPath: props.node.relativePath });
}

function handleDragStart(event: DragEvent) {
  event.dataTransfer?.setData("text/workspace-path", props.node.relativePath);
  event.dataTransfer!.effectAllowed = "move";
}

function handleContextMenu(event: MouseEvent) {
  emit("contextmenu", { node: props.node, x: event.clientX, y: event.clientY });
}
</script>

<template>
  <div class="tree-node">
    <div
      class="tree-node__row"
      :class="{
        'tree-node__row--selected': isSelected,
        'tree-node__row--folder': isFolderLike,
      }"
      draggable="true"
      @dragstart="handleDragStart"
      @dragover.prevent
      @drop="handleDrop"
      @contextmenu.prevent="handleContextMenu"
    >
      <button
        v-if="isFolderLike"
        class="tree-node__toggle"
        type="button"
        @click="toggleNode"
      >
        <AppIcon :name="isExpanded ? 'chevron-down' : 'chevron-right'" :size="14" />
      </button>
      <span v-else class="tree-node__toggle tree-node__toggle--empty"></span>

      <button class="tree-node__label" type="button" @click="emit('select', node)">
        <AppIcon class="tree-node__icon" :name="isFolderLike ? 'folder' : 'file'" :size="14" />
        <span>{{ node.name }}</span>
      </button>
    </div>

    <div v-if="isFolderLike && isExpanded && node.children?.length" class="tree-node__children">
      <ExplorerTreeNode
        v-for="child in node.children"
        :key="child.relativePath || child.name"
        :node="child"
        :expanded-paths="expandedPaths"
        :selected-path="selectedPath"
        @toggle="emit('toggle', $event)"
        @select="emit('select', $event)"
        @create-folder="emit('create-folder', $event)"
        @create-doc="emit('create-doc', $event)"
        @rename="emit('rename', $event)"
        @delete="emit('delete', $event)"
        @move="emit('move', $event)"
        @contextmenu="emit('contextmenu', $event)"
      />
    </div>
  </div>
</template>
