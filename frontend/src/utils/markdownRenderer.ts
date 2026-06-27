import DOMPurify from "dompurify";
import { marked } from "marked";
import type { WorkspaceTreeNode } from "../types/backend";

export type ValidationLevel = "error" | "warning" | "info";

export interface PreviewValidation {
  level: ValidationLevel;
  message: string;
}

export interface RenderedPreview {
  html: string;
  validations: PreviewValidation[];
  requirementIds: string[];
}

const requirementIdRegex = /^[A-Z0-9]+-[A-Z0-9]+-\d+$/;
const artifactBlockOpenRegex = /^:::(artifact|requirement|architecture|testcase)(.*)$/;
const legacyArtifactHeaderRegex = /^\[([A-Za-z0-9-]+)\]\s*(.*)$/;

marked.setOptions({
  gfm: true,
  breaks: false,
});

export function renderMarkdownPreview(markdown: string, tree: WorkspaceTreeNode | null): RenderedPreview {
  const validations: PreviewValidation[] = [];
  const knownPaths = buildPathSet(tree);

  const requirementIds: string[] = [];
  const requirementSeen = new Set<string>();

  let transformed = markdown;

  transformed = transformArtifactBlocks(transformed, validations, requirementIds, requirementSeen);
  transformed = transformAdmonitions(transformed);
  transformed = transformDocMacros(transformed, knownPaths, validations);
  transformed = transformSectionMacros(transformed, knownPaths, validations);
  transformed = transformArtifactRefs(transformed, requirementIds, validations);

  const html = DOMPurify.sanitize(marked.parse(transformed) as string);
  return { html, validations, requirementIds };
}

function buildPathSet(tree: WorkspaceTreeNode | null): Set<string> {
  const set = new Set<string>();
  if (!tree) return set;
  walkTree(tree, set);
  return set;
}

function walkTree(node: WorkspaceTreeNode, set: Set<string>) {
  if (node.relativePath) {
    set.add(normalizePath(node.relativePath));
  }
  for (const child of node.children ?? []) {
    walkTree(child, set);
  }
}

function normalizePath(value: string): string {
  return value.replace(/\\/g, "/").replace(/^\/+/, "");
}

function escapeHtml(value: string): string {
  return value
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function slugify(value: string): string {
  return value
    .trim()
    .toLowerCase()
    .replace(/[`~!@#$%^&*()+=[\]{};:'",.<>/?\\|]/g, "")
    .replace(/\s+/g, "-");
}

function transformAdmonitions(markdown: string): string {
  return markdown.replace(
    /^:::(note|tip|info|warning|danger)(?:\s+([^\n]+))?\n([\s\S]*?)\n:::$/gm,
    (_match, kind: string, title: string | undefined, body: string) => {
      const heading = title?.trim() || kind.toUpperCase();
      return `<div class="sc-admonition sc-admonition--${kind}">
<div class="sc-admonition__title">${escapeHtml(heading)}</div>
<div class="sc-admonition__body">

${body.trim()}

</div>
</div>`;
    },
  );
}

function transformArtifactBlocks(
  markdown: string,
  validations: PreviewValidation[],
  requirementIds: string[],
  seen: Set<string>,
): string {
  const lines = markdown.split(/\r?\n/);
  const output: string[] = [];

  for (let index = 0; index < lines.length; index += 1) {
    const match = lines[index].trim().match(artifactBlockOpenRegex);
    if (!match) {
      output.push(lines[index]);
      continue;
    }

    const directiveKind = match[1].trim();
    const headerRemainder = match[2].trim();
    const lineNumber = index + 1;

    if (headerRemainder) {
      const closing = findArtifactBlockTerminator(lines, index + 1);
      if (closing === -1) {
        validations.push({ level: "error", message: `Legacy artifact block on line ${lineNumber} is missing a closing ::: marker.` });
        output.push(lines[index]);
        continue;
      }

      const legacyHeader = headerRemainder.match(legacyArtifactHeaderRegex);
      const requirementId = legacyHeader?.[1]?.trim() || "";
      const title = legacyHeader?.[2]?.trim() || headerRemainder || "Artifact";
      const body = lines.slice(index + 1, closing).join("\n").trim();
      output.push(renderArtifactBlock(requirementId, title, defaultArtifactKindForDirective(directiveKind), body, validations, requirementIds, seen));
      index = closing;
      continue;
    }

    const metadata = new Map<string, string>();
    let separator = -1;
    for (let metaIndex = index + 1; metaIndex < lines.length; metaIndex += 1) {
      const trimmed = lines[metaIndex].trim();
      if (trimmed === ":::") {
        separator = metaIndex;
        break;
      }
      if (!trimmed || lines[metaIndex].startsWith("  ") || lines[metaIndex].startsWith("\t") || trimmed.startsWith("#")) {
        continue;
      }
      const delimiterIndex = trimmed.indexOf(":");
      if (delimiterIndex <= 0) {
        continue;
      }
      const key = trimmed.slice(0, delimiterIndex).trim();
      const value = trimmed.slice(delimiterIndex + 1).trim();
      if (key) {
        metadata.set(key, value);
      }
    }

    if (separator === -1) {
      validations.push({ level: "error", message: `Artifact block on line ${lineNumber} is missing the metadata/body separator ::: marker.` });
      output.push(lines[index]);
      continue;
    }

    const closing = findArtifactBlockTerminator(lines, separator + 1);
    if (closing === -1) {
      validations.push({ level: "error", message: `Artifact block on line ${lineNumber} is missing a closing ::: marker.` });
      output.push(lines.slice(index, separator + 1).join("\n"));
      index = separator;
      continue;
    }

    const requirementId = metadata.get("id")?.trim() || "";
    const title = metadata.get("title")?.trim() || "Artifact";
    const artifactKind = metadata.get("kind")?.trim() || defaultArtifactKindForDirective(directiveKind);
    const body = lines.slice(separator + 1, closing).join("\n").trim();
    output.push(renderArtifactBlock(requirementId, title, artifactKind, body, validations, requirementIds, seen));
    index = closing;
  }

  return output.join("\n");
}

function renderArtifactBlock(
  requirementId: string,
  title: string,
  artifactKind: string,
  body: string,
  validations: PreviewValidation[],
  requirementIds: string[],
  seen: Set<string>,
): string {
  const cleanedId = requirementId.trim();
  const cleanedTitle = title.trim() || "Artifact";

  if (!cleanedId) {
    validations.push({ level: "error", message: `Artifact block "${cleanedTitle}" is missing an ID.` });
  } else if (!requirementIdRegex.test(cleanedId)) {
    validations.push({ level: "error", message: `Artifact ID "${cleanedId}" does not match the project-scoped format.` });
  } else if (seen.has(cleanedId)) {
    validations.push({ level: "error", message: `Artifact ID "${cleanedId}" is duplicated in this document.` });
  } else {
    requirementIds.push(cleanedId);
    seen.add(cleanedId);
  }

  const safeId = cleanedId || "MISSING-ID";
  return `<div class="sc-requirement">
<div class="sc-requirement__head">
<span class="sc-requirement__id">${escapeHtml(safeId)}</span>
<span class="sc-requirement__title">${escapeHtml(cleanedTitle)}</span>
</div>
<div class="sc-requirement__body">
<div class="preview-line"><strong>Kind:</strong> ${escapeHtml(formatArtifactKindLabel(artifactKind))}</div>

${body}

</div>
</div>`;
}

function findArtifactBlockTerminator(lines: string[], startIndex: number): number {
  for (let index = startIndex; index < lines.length; index += 1) {
    if (lines[index].trim() === ":::") {
      return index;
    }
  }
  return -1;
}

function defaultArtifactKindForDirective(directiveKind: string): string {
  if (directiveKind === "architecture") return "architecture_item";
  if (directiveKind === "testcase") return "test_case";
  return directiveKind;
}

function formatArtifactKindLabel(value: string): string {
  return value
    .split("_")
    .filter(Boolean)
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

function transformDocMacros(markdown: string, knownPaths: Set<string>, validations: PreviewValidation[]): string {
  return markdown.replace(/\{\{doc:([^}]+)\}\}/g, (_match, rawTarget: string) => {
    const target = normalizePath(rawTarget.trim());
    const exists = knownPaths.has(target);
    if (!exists) {
      validations.push({ level: "warning", message: `Document macro target "${target}" was not found in the workspace.` });
    }
    const label = target.split("/").pop() || target;
    return exists
      ? `<a class="sc-macro-link" href="#doc-${escapeHtml(target)}">${escapeHtml(label)}</a>`
      : `<span class="sc-macro-link sc-macro-link--broken">${escapeHtml(label)} (missing)</span>`;
  });
}

function transformSectionMacros(markdown: string, knownPaths: Set<string>, validations: PreviewValidation[]): string {
  return markdown.replace(/\{\{section:([^}#]+)#([^}]+)\}\}/g, (_match, rawTarget: string, rawHeading: string) => {
    const target = normalizePath(rawTarget.trim());
    const heading = rawHeading.trim();
    const exists = knownPaths.has(target);
    if (!exists) {
      validations.push({ level: "warning", message: `Section macro target "${target}" was not found in the workspace.` });
    }
    const href = `${target}#${slugify(heading)}`;
    return exists
      ? `<a class="sc-macro-link" href="#section-${escapeHtml(href)}">${escapeHtml(heading)}</a>`
      : `<span class="sc-macro-link sc-macro-link--broken">${escapeHtml(heading)} (missing section)</span>`;
  });
}

function transformArtifactRefs(markdown: string, requirementIds: string[], validations: PreviewValidation[]): string {
  const replaceReference = (rawId: string, label: string) => {
    const id = rawId.trim();
    if (!requirementIdRegex.test(id)) {
      validations.push({ level: "warning", message: `${label} "${id}" does not match the expected format.` });
      return `<span class="sc-req-ref sc-req-ref--broken">${escapeHtml(id)}</span>`;
    }
    const local = requirementIds.includes(id);
    if (!local) {
      validations.push({ level: "info", message: `${label} "${id}" is not defined in the current document.` });
    }
    return local
      ? `<span class="sc-req-ref">${escapeHtml(id)}</span>`
      : `<span class="sc-req-ref sc-req-ref--external">${escapeHtml(id)}</span>`;
  };

  let transformed = markdown.replace(/\{\{req:([^}]+)\}\}/g, (_match, rawId: string) => replaceReference(rawId, "Requirement reference"));
  transformed = transformed.replace(/@(?:req|arch|test|id)\(([^)]+)\)/g, (_match, rawId: string) => replaceReference(rawId, "Artifact reference"));
  return transformed;
}
