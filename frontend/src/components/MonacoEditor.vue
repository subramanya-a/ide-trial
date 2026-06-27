<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import * as monaco from "monaco-editor";
import editorWorker from "monaco-editor/esm/vs/editor/editor.worker?worker";
import jsonWorker from "monaco-editor/esm/vs/language/json/json.worker?worker";
import cssWorker from "monaco-editor/esm/vs/language/css/css.worker?worker";
import htmlWorker from "monaco-editor/esm/vs/language/html/html.worker?worker";
import tsWorker from "monaco-editor/esm/vs/language/typescript/ts.worker?worker";

const props = withDefaults(
  defineProps<{
    modelValue: string;
    language?: string;
    theme?: string;
    readOnly?: boolean;
  }>(),
  {
    language: "markdown",
    theme: "vs-dark",
    readOnly: false,
  },
);

const emit = defineEmits<{
  (e: "update:modelValue", value: string): void;
}>();

const rootEl = ref<HTMLElement | null>(null);
let editor: monaco.editor.IStandaloneCodeEditor | null = null;
let model: monaco.editor.ITextModel | null = null;
let suppressChange = false;

self.MonacoEnvironment = {
  getWorker(_: unknown, label: string) {
    if (label === "json") return new jsonWorker();
    if (label === "css" || label === "scss" || label === "less") return new cssWorker();
    if (label === "html" || label === "handlebars" || label === "razor") return new htmlWorker();
    if (label === "typescript" || label === "javascript") return new tsWorker();
    return new editorWorker();
  },
};

function mountEditor() {
  if (!rootEl.value) return;
  model = monaco.editor.createModel(props.modelValue, props.language);
  editor = monaco.editor.create(rootEl.value, {
    model,
    theme: props.theme,
    readOnly: props.readOnly,
    minimap: { enabled: false },
    fontSize: 13,
    lineHeight: 20,
    wordWrap: "on",
    automaticLayout: true,
    scrollBeyondLastLine: false,
    smoothScrolling: true,
    padding: { top: 12, bottom: 12 },
    tabSize: 2,
  });
  editor.onDidChangeModelContent(() => {
    if (suppressChange || !model) return;
    emit("update:modelValue", model.getValue());
  });
}

function focus() {
  editor?.focus();
}

function revealLine(lineNumber: number) {
  if (!editor || !model) return;
  const safeLine = Math.max(1, Math.min(lineNumber, model.getLineCount()));
  const column = model.getLineFirstNonWhitespaceColumn(safeLine) || 1;
  editor.revealLineInCenter(safeLine);
  editor.setPosition({ lineNumber: safeLine, column });
  editor.focus();
}

function runEditorAction(actionId: string) {
  focus();
  void editor?.getAction(actionId)?.run();
}

function undo() {
  focus();
  editor?.trigger("safecore", "undo", null);
}

function redo() {
  focus();
  editor?.trigger("safecore", "redo", null);
}

function find() {
  runEditorAction("actions.find");
}

function replace() {
  runEditorAction("editor.action.startFindReplaceAction");
}

function selectAll() {
  focus();
  editor?.trigger("safecore", "editor.action.selectAll", null);
}

function copy() {
  focus();
  document.execCommand("copy");
}

function cut() {
  focus();
  document.execCommand("cut");
}

async function paste() {
  focus();
  document.execCommand("paste");
}

defineExpose({
  focus,
  revealLine,
  undo,
  redo,
  find,
  replace,
  selectAll,
  copy,
  cut,
  paste,
});

watch(
  () => props.modelValue,
  (nextValue) => {
    if (!model || nextValue === model.getValue()) return;
    suppressChange = true;
    model.pushEditOperations(
      [],
      [{ range: model.getFullModelRange(), text: nextValue }],
      () => null,
    );
    suppressChange = false;
  },
);

watch(
  () => props.language,
  (nextLanguage) => {
    if (model) {
      monaco.editor.setModelLanguage(model, nextLanguage);
    }
  },
);

watch(
  () => props.theme,
  (nextTheme) => {
    monaco.editor.setTheme(nextTheme);
  },
);

watch(
  () => props.readOnly,
  (nextReadOnly) => {
    editor?.updateOptions({ readOnly: nextReadOnly });
  },
);

onMounted(() => {
  mountEditor();
});

onBeforeUnmount(() => {
  editor?.dispose();
  model?.dispose();
});
</script>

<template>
  <div ref="rootEl" class="monaco-editor-root"></div>
</template>
