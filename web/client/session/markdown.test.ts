import { describe, expect, test } from "bun:test";
import createDOMPurify from "dompurify";
import { JSDOM } from "jsdom";
import { createMarkdownRenderer } from "./markdown.ts";

const window = new JSDOM("").window;
const renderMarkdown = createMarkdownRenderer(createDOMPurify(window as unknown as Parameters<typeof createDOMPurify>[0]));

function parse(html: string): DocumentFragment {
  const template = window.document.createElement("template");
  template.innerHTML = html;
  return template.content;
}

describe("renderMarkdown", () => {
  test("removes scripts, event handlers, images, and javascript links", () => {
    const html = renderMarkdown('hi <script>alert(1)</script><b onmouseover="steal()">bold</b> <img src="http://x/leak?cash=1"> [click](javascript:alert(1))')!;
    const fragment = parse(html);
    expect(fragment.querySelector("script")).toBeNull();
    expect(fragment.querySelector("img")).toBeNull();
    expect(fragment.querySelector("[onmouseover]")).toBeNull();
    expect(fragment.querySelector("a")?.getAttribute("href") ?? "").not.toContain("javascript");
    expect(fragment.querySelector("b")?.textContent).toBe("bold");
  });

  test("keeps single line breaks", () => {
    expect(parse(renderMarkdown("AAPL 101.5\nBOLT 231.5")!).querySelectorAll("br")).toHaveLength(1);
  });

  test("opens links in a new tab without an opener", () => {
    const link = parse(renderMarkdown("[docs](https://example.com)")!).querySelector("a")!;
    expect(link.getAttribute("target")).toBe("_blank");
    expect(link.getAttribute("rel")).toBe("noopener noreferrer");
  });

  test("renders tables and code", () => {
    const fragment = parse(renderMarkdown("| a | b |\n| - | - |\n| 1 | 2 |\n\n`x`")!);
    expect(fragment.querySelectorAll("td")).toHaveLength(2);
    expect(fragment.querySelector("code")?.textContent).toBe("x");
  });
});
