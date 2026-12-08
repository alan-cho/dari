import DOMPurify, { type DOMPurify as Purifier } from "dompurify";
import { Marked } from "marked";

const markdown = new Marked({ breaks: true, gfm: true, async: false });
const forbiddenTags = ["img", "picture", "video", "audio", "source", "iframe", "object", "embed", "style", "form"];

export type MarkdownRenderer = (text: string) => string | undefined;

export function createMarkdownRenderer(purifier: Purifier): MarkdownRenderer {
  purifier.addHook("afterSanitizeAttributes", (node) => {
    if (node.tagName === "A" && node.hasAttribute("href")) {
      node.setAttribute("target", "_blank");
      node.setAttribute("rel", "noopener noreferrer");
    }
  });
  return (text) => {
    try {
      const html = markdown.parse(text) as string;
      return purifier.sanitize(html, { FORBID_TAGS: forbiddenTags, ADD_ATTR: ["target"] });
    } catch {
      return undefined;
    }
  };
}

let browserRenderer: MarkdownRenderer | undefined;

export function renderMarkdown(text: string): string | undefined {
  browserRenderer ??= createMarkdownRenderer(DOMPurify);
  return browserRenderer(text);
}
