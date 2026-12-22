// Markdown pipeline shared by the web worker and the main-thread fallback.
// Output is NOT sanitized: raw HTML passes through and must go through
// prepareBlockHtml (previewHtml.ts) before it reaches the DOM.

import { unified } from 'unified';
import remarkParse from 'remark-parse';
import remarkGfm from 'remark-gfm';
import remarkMath from 'remark-math';
import remarkRehype from 'remark-rehype';
import rehypeKatex from 'rehype-katex';
import rehypeHighlight from 'rehype-highlight';
import rehypeStringify from 'rehype-stringify';
import type { Root as MdastRoot, RootContent } from 'mdast';
import type { Root as HastRoot, Element } from 'hast';
import { visit } from 'unist-util-visit';
import GithubSlugger from 'github-slugger';

export interface MarkdownBlock {
  id: string;
  source: string;
  html: string;
  startLine: number;
  endLine: number;
}

export interface TocEntry {
  level: number;
  text: string;
  id: string;
}

export interface RenderResult {
  blocks: MarkdownBlock[];
  toc: TocEntry[];
}

// Custom plugin to inject source line numbers into HTML elements
function rehypeSourceLines() {
  return (tree: HastRoot) => {
    visit(tree, 'element', (node: Element) => {
      if (node.position?.start?.line) {
        node.properties = node.properties || {};
        node.properties['data-source-line'] = node.position.start.line;
      }
    });
  };
}

// Transform mermaid node labels to use markdown strings for auto text wrapping
function transformMermaidForAutoWrap(code: string): string {
  const lines = code.split('\n');
  let inFrontmatter = false;

  const processedLines = lines.map((line) => {
    const trimmedLine = line.trim();

    if (trimmedLine === '---') {
      inFrontmatter = !inFrontmatter;
      return line;
    }

    if (inFrontmatter || trimmedLine.startsWith('%%') || line.includes('"`')) {
      return line;
    }

    let processedLine = line;

    processedLine = processedLine.replace(/(\b\w+)\[([^\]"'`]+)\]/g, (match, id, text) => {
      if (text.startsWith('fa:') || text.startsWith('fab:') || text.startsWith('fas:')) return match;
      return `${id}["\`${text}\`"]`;
    });

    processedLine = processedLine.replace(/(\b\w+)\(([^()"'`]+)\)(?!\))/g, (match, id, text) => {
      if (text.startsWith('[') || text.includes('|')) return match;
      return `${id}("\`${text}\`")`;
    });

    processedLine = processedLine.replace(/(\b\w+)\{([^{}"'`]+)\}(?!\})/g, (match, id, text) => {
      return `${id}{"\`${text}\`"}`;
    });

    processedLine = processedLine.replace(/(\b\w+)\(\[([^\]"'`]+)\]\)/g, (match, id, text) => {
      return `${id}(["\`${text}\`"])`;
    });

    processedLine = processedLine.replace(/(\b\w+)\[\[([^\]"'`]+)\]\]/g, (match, id, text) => {
      return `${id}[["\`${text}\`"]]`;
    });

    processedLine = processedLine.replace(/(\b\w+)\{\{([^}"'`]+)\}\}/g, (match, id, text) => {
      return `${id}{{"\`${text}\`"}}`;
    });

    processedLine = processedLine.replace(/(\b\w+)\(\(\(([^)"'`]+)\)\)\)/g, (match, id, text) => {
      return `${id}((("\`${text}\`")))`;
    });

    return processedLine;
  });

  return processedLines.join('\n');
}

// Custom plugin to handle mermaid code blocks
function remarkMermaid() {
  return (tree: MdastRoot) => {
    visit(tree, 'code', (node: { lang?: string | null; meta?: string | null; value: string; type: string; data?: { hName?: string; hProperties?: Record<string, unknown> } }) => {
      if (node.lang === 'mermaid') {
        const transformedCode = transformMermaidForAutoWrap(node.value);

        node.type = 'code';
        node.data = node.data || {};
        node.data.hName = 'div';
        node.data.hProperties = {
          className: ['mermaid'],
          // Encoded because the sanitizer drops attributes containing "-->".
          'data-mermaid': encodeURIComponent(transformedCode)
        };
      }
    });
  };
}

// Preprocess markdown to convert inline $$...$$ on its own line to proper block math
function preprocessDisplayMath(markdown: string): string {
  const lines = markdown.split('\n');
  const result: string[] = [];
  let inBracketMath = false;
  const bracketMathLines: string[] = [];
  let bracketMathIndent = '';

  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const trimmed = line.trim();
    const leadingWhitespace = line.match(/^(\s*)/)?.[1] || '';

    if (trimmed === '\\[') {
      inBracketMath = true;
      bracketMathLines.length = 0;
      bracketMathIndent = leadingWhitespace;
      continue;
    }

    if (inBracketMath) {
      if (trimmed === '\\]') {
        inBracketMath = false;
        result.push(bracketMathIndent + '$$');
        result.push(...bracketMathLines);
        result.push(bracketMathIndent + '$$');
        continue;
      } else {
        bracketMathLines.push(line);
        continue;
      }
    }

    const inlineDisplayMatch = trimmed.match(/^\$\$(.+)\$\$$/);

    if (inlineDisplayMatch) {
      const dollarMatches = trimmed.match(/\$\$/g);
      if (dollarMatches && dollarMatches.length === 2) {
        const mathContent = inlineDisplayMatch[1].trim();
        result.push(leadingWhitespace + '$$');
        result.push(leadingWhitespace + mathContent);
        result.push(leadingWhitespace + '$$');
        continue;
      }
    }

    result.push(line);
  }

  return result.join('\n');
}

// Mark the headings of a block in document order. Blocks are cached without
// knowledge of the rest of the document, so the real slug is filled in later.
function rehypeHeadingSlots() {
  return (tree: HastRoot) => {
    let n = 0;
    visit(tree, 'element', (node: Element) => {
      if (/^h[1-6]$/.test(node.tagName) && !node.properties?.id) {
        node.properties = { ...node.properties, id: `mdman-slot-${n++}` };
      }
    });
  };
}

const parser = unified().use(remarkParse).use(remarkGfm).use(remarkMath);

const blockProcessor = unified()
  .use(remarkParse)
  .use(remarkGfm)
  .use(remarkMath)
  .use(remarkMermaid)
  .use(remarkRehype, { allowDangerousHtml: true })
  .use(rehypeKatex)
  .use(rehypeHighlight, { detect: true })
  .use(rehypeHeadingSlots)
  .use(rehypeSourceLines)
  .use(rehypeStringify, { allowDangerousHtml: true });

function hashSource(source: string): string {
  let hash = 0;
  for (let i = 0; i < source.length; i++) {
    hash = ((hash << 5) - hash + source.charCodeAt(i)) | 0;
  }
  return (hash >>> 0).toString(36);
}

// LRU cache for pre-slug block HTML. The entry limit must exceed the number of
// blocks in a large document: blocks are visited in order, so a smaller LRU
// would evict every entry before its next use.
const blockHtmlCache = new Map<string, { html: string; size: number }>();
const BLOCK_CACHE_MAX_ENTRIES = 20000;
const BLOCK_CACHE_MAX_BYTES = 64 * 1024 * 1024;
let blockCacheBytes = 0;

function getCachedBlockHtml(source: string): string | null {
  const entry = blockHtmlCache.get(source);
  if (entry === undefined) return null;
  blockHtmlCache.delete(source);
  blockHtmlCache.set(source, entry);
  return entry.html;
}

function putCachedBlockHtml(source: string, html: string): void {
  const prev = blockHtmlCache.get(source);
  if (prev !== undefined) {
    blockCacheBytes -= prev.size;
    blockHtmlCache.delete(source);
  }
  const size = source.length + html.length;
  blockHtmlCache.set(source, { html, size });
  blockCacheBytes += size;
  while (
    blockHtmlCache.size > 1 &&
    (blockHtmlCache.size > BLOCK_CACHE_MAX_ENTRIES || blockCacheBytes > BLOCK_CACHE_MAX_BYTES)
  ) {
    const oldest = blockHtmlCache.keys().next().value;
    if (oldest === undefined) break;
    const evicted = blockHtmlCache.get(oldest);
    blockCacheBytes -= evicted?.size ?? 0;
    blockHtmlCache.delete(oldest);
  }
}

export async function processBlock(source: string): Promise<string> {
  if (!source.trim()) return '';
  // Leave code fences alone: "$$x$$" inside them is literal text.
  const input = /^\s*(```|~~~)/.test(source) ? source : preprocessDisplayMath(source);
  return String(await blockProcessor.process(input));
}

/** Slugs of the headings in each top-level node, plus the table of contents. */
function collectHeadings(nodes: RootContent[]): { slugs: string[][]; toc: TocEntry[] } {
  const slugger = new GithubSlugger();
  const toc: TocEntry[] = [];
  const slugs = nodes.map((root) => {
    const own: string[] = [];
    visit(root, 'heading', (heading) => {
      let text = '';
      visit(heading, (node) => {
        if (node.type === 'text' || node.type === 'inlineCode' || (node.type as string) === 'inlineMath') {
          text += (node as { value: string }).value;
        }
      });
      text = text.trim();
      const id = text ? slugger.slug(text) : '';
      own.push(id);
      if (id) toc.push({ level: heading.depth, text, id });
    });
    return own;
  });
  return { slugs, toc };
}

/** Render a document block by block; unchanged blocks come from the cache. */
export async function renderMarkdown(markdown: string): Promise<RenderResult> {
  if (!markdown.trim()) return { blocks: [], toc: [] };

  const tree = parser.parse(markdown) as MdastRoot;
  const lines = markdown.split('\n');
  const nodes = tree.children.filter((node) => node.position);
  const { slugs, toc } = collectHeadings(nodes);

  // Reference links may be defined in another block, so blocks that could use
  // one are rendered together with all the definitions.
  const definitions: string[] = [];
  visit(tree, 'definition', (node) => {
    if (node.position) {
      definitions.push(markdown.slice(node.position.start.offset, node.position.end.offset));
    }
  });
  const suffix = definitions.length ? '\n\n' + definitions.join('\n') : '';

  const seen = new Map<string, number>();
  const blocks: MarkdownBlock[] = [];
  for (let i = 0; i < nodes.length; i++) {
    const node = nodes[i];
    const startLine = node.position!.start.line;
    const endLine = node.position!.end.line;
    const source = lines.slice(startLine - 1, endLine).join('\n');
    const needsDefinitions =
      suffix !== '' && node.type !== 'code' && node.type !== 'definition' && source.includes('[');
    const input = needsDefinitions ? source + suffix : source;

    let html = getCachedBlockHtml(input);
    if (html === null) {
      html = await processBlock(input);
      putCachedBlockHtml(input, html);
    }
    if (slugs[i].length) {
      html = html.replace(/ id="mdman-slot-(\d+)"/g, (_, n) => {
        const slug = slugs[i][Number(n)];
        return slug ? ` id="${slug}"` : '';
      });
    }

    // The id depends on content, not position: inserting a line at the top must
    // not make the preview rebuild every block below it.
    const hash = hashSource(source);
    const occurrence = seen.get(hash) ?? 0;
    seen.set(hash, occurrence + 1);
    blocks.push({ id: `${hash}-${occurrence}`, source, html, startLine, endLine });
  }

  return { blocks, toc };
}
