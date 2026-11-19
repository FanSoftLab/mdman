// Web Worker for offloading markdown processing from the main thread
// This file runs in a separate thread and communicates via postMessage

import { unified } from 'unified';
import remarkParse from 'remark-parse';
import remarkGfm from 'remark-gfm';
import remarkMath from 'remark-math';
import remarkRehype from 'remark-rehype';
import rehypeKatex from 'rehype-katex';
import rehypeHighlight from 'rehype-highlight';
import rehypeSlug from 'rehype-slug';
import rehypeStringify from 'rehype-stringify';
import type { Root as MdastRoot, RootContent } from 'mdast';
import type { Root as HastRoot, Element } from 'hast';
import { visit } from 'unist-util-visit';
import GithubSlugger from 'github-slugger';

// Types for worker communication
interface WorkerMessage {
  type: 'render' | 'renderBlocks' | 'splitBlocks' | 'extractToc';
  id: string;
  payload: any;
}

interface WorkerResponse {
  id: string;
  type: 'result' | 'error';
  payload?: any;
  error?: string;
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
          'data-mermaid': transformedCode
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

// Create the unified processor
const processor = unified()
  .use(remarkParse)
  .use(remarkGfm)
  .use(remarkMath)
  .use(remarkMermaid)
  .use(remarkRehype, { allowDangerousHtml: true })
  .use(rehypeKatex)
  .use(rehypeHighlight, { detect: true, ignoreMissing: true })
  .use(rehypeSlug)
  .use(rehypeSourceLines)
  .use(rehypeStringify, { allowDangerousHtml: true });

// Parser-only processor for splitting into blocks
const parser = unified()
  .use(remarkParse)
  .use(remarkGfm)
  .use(remarkMath);

// Block processor for individual blocks (WITHOUT rehypeSlug - slugs are applied from full document context)
const blockProcessor = unified()
  .use(remarkParse)
  .use(remarkGfm)
  .use(remarkMath)
  .use(remarkMermaid)
  .use(remarkRehype, { allowDangerousHtml: true })
  .use(rehypeKatex)
  .use(rehypeHighlight, { detect: true, ignoreMissing: true })
  .use(rehypeSourceLines)
  .use(rehypeStringify, { allowDangerousHtml: true });

// Split a parsed AST into top-level blocks
function blocksFromTree(tree: MdastRoot, markdown: string): { source: string; startLine: number; endLine: number }[] {
  const lines = markdown.split('\n');
  const blocks: { source: string; startLine: number; endLine: number }[] = [];
  for (const node of tree.children as RootContent[]) {
    if (node.position) {
      const startLine = node.position.start.line;
      const endLine = node.position.end.line;
      const source = lines.slice(startLine - 1, endLine).join('\n');
      blocks.push({ source, startLine, endLine });
    }
  }
  return blocks;
}

// Generate a unique ID for a block
function generateBlockId(source: string, startLine: number, index: number): string {
  let hash = 0;
  const str = source + '|' + startLine;
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i);
    hash = ((hash << 5) - hash) + char;
    hash = hash & hash;
  }
  return `b${index}-${Math.abs(hash).toString(36)}-${startLine}`;
}

// Build heading slugs and table of contents from AST
function buildSlugMapAndToc(tree: MdastRoot, blocks: { source: string; startLine: number; endLine: number }[]): {
  slugMap: Map<string, { level: number; text: string; slug: string; blockId: string; occurrenceInBlock: number; globalOccurrence: number }>;
  toc: { level: number; text: string; id: string }[];
} {
  const headingInfoMap = new Map<string, { level: number; text: string; slug: string; blockId: string; occurrenceInBlock: number; globalOccurrence: number }>();
  const toc: { level: number; text: string; id: string }[] = [];
  const slugger = new GithubSlugger();
  const headingOccurrences = new Map<string, number>();

  visit(tree, 'heading', (node: { depth: number; position?: { start: { line: number } }; children?: any[] }) => {
    let text = '';
    visit(node, 'text', (textNode: { value: string }) => {
      text += textNode.value;
    });

    if (text.trim()) {
      const slug = slugger.slug(text);

      const occurrenceKey = `h${node.depth}-${text}`;
      const globalOccurrence = (headingOccurrences.get(occurrenceKey) || 0) + 1;
      headingOccurrences.set(occurrenceKey, globalOccurrence);

      const nodeStart = node.position?.start.line || 0;
      let blockId = 'unknown';
      for (let i = 0; i < blocks.length; i++) {
        if (nodeStart >= blocks[i].startLine && nodeStart <= blocks[i].endLine) {
          blockId = `block-${i}`;
          break;
        }
      }

      const headingInfo = {
        level: node.depth,
        text,
        slug,
        blockId,
        occurrenceInBlock: 1,
        globalOccurrence
      };

      const mapKey = `h${node.depth}-${blockId}-${text}`;
      headingInfoMap.set(mapKey, headingInfo);

      const slugKey = `slug-${slug}`;
      headingInfoMap.set(slugKey, headingInfo);

      toc.push({ level: node.depth, text: text.trim(), id: slug });
    }
  });

  return { slugMap: headingInfoMap, toc };
}

// Decode HTML entities
function decodeHtmlEntities(text: string): string {
  return text
    .replace(/&#x26;/g, '&')
    .replace(/'/g, "'")
    .replace(/&#x22;/g, '"')
    .replace(/&#x3c;/g, '<')
    .replace(/&#x3e;/g, '>')
    .replace(/&/g, '&')
    .replace(/</g, '<')
    .replace(/>/g, '>')
    .replace(/"/g, '"')
    .replace(/'/g, "'")
    .replace(/&#x2F;/g, '/');
}

// Apply slugs from full document to block HTML
function applySlugsToBlockHTML(blockHTML: string, slugMap: Map<string, any>, blockId: string): string {
  const headingRegex = /<h([1-6])(\s+[^>]*)?>(.+?)<\/h\1>/g;
  let result = blockHTML;

  result = result.replace(headingRegex, (match, level, attrs, content) => {
    let plainText = content.replace(/<[^>]+>/g, '');
    plainText = decodeHtmlEntities(plainText);

    const mapKey = `h${level}-${blockId}-${plainText}`;
    const headingInfo = slugMap.get(mapKey);

    if (headingInfo) {
      const slugId = headingInfo.slug;
      if ((attrs || '').includes('id=')) {
        return match.replace(/id="[^"]*"/, `id="${slugId}"`);
      } else {
        return `<h${level}${attrs || ''} id="${slugId}">${content}</h${level}>`;
      }
    }

    return match;
  });

  return result;
}

// LRU cache for pre-slug block HTML
const blockHtmlCache = new Map<string, { html: string; size: number }>();
const BLOCK_CACHE_MAX_ENTRIES = 1000;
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

// Process a single markdown block to HTML
async function processBlock(source: string): Promise<string> {
  if (!source.trim()) return '';
  const preprocessed = preprocessDisplayMath(source);
  const result = await blockProcessor.process(preprocessed);
  return String(result);
}

// Message handler
self.onmessage = async (event: MessageEvent<WorkerMessage>) => {
  const { type, id, payload } = event.data;

  try {
    let result: any;

    switch (type) {
      case 'render': {
        // Full document render (legacy)
        const preprocessed = preprocessDisplayMath(payload.markdown);
        result = await processor.process(preprocessed);
        result = String(result);
        break;
      }

      case 'splitBlocks': {
        // Split markdown into blocks
        if (!payload.markdown.trim()) {
          result = [];
        } else {
          const tree = parser.parse(payload.markdown) as MdastRoot;
          result = blocksFromTree(tree, payload.markdown);
        }
        break;
      }

      case 'extractToc': {
        // Extract TOC from markdown
        if (!payload.markdown.trim()) {
          result = [];
        } else {
          const tree = parser.parse(payload.markdown) as MdastRoot;
          const blocks = blocksFromTree(tree, payload.markdown);
          result = buildSlugMapAndToc(tree, blocks).toc;
        }
        break;
      }

      case 'renderBlocks': {
        // Incremental block rendering
        const { prevBlocks, markdown } = payload;

        if (!markdown.trim()) {
          result = { blocks: [], changedIndexes: [], toc: [] };
          break;
        }

        const tree = parser.parse(markdown) as MdastRoot;
        const rawBlocks = blocksFromTree(tree, markdown);
        const { slugMap, toc } = buildSlugMapAndToc(tree, rawBlocks);

        const blocks: any[] = [];
        const changed = new Set<number>();

        for (let i = 0; i < rawBlocks.length; i++) {
          const raw = rawBlocks[i];
          const blockId = generateBlockId(raw.source, raw.startLine, i);
          const prev = prevBlocks && prevBlocks[i] && prevBlocks[i].id === blockId ? prevBlocks[i] : null;
          if (!prev) changed.add(i);

          let preSlugHtml = getCachedBlockHtml(raw.source);
          if (preSlugHtml === null) {
            preSlugHtml = await processBlock(raw.source);
            putCachedBlockHtml(raw.source, preSlugHtml);
            changed.add(i);
          }

          const html = applySlugsToBlockHTML(preSlugHtml, slugMap, `block-${i}`);

          blocks.push({
            id: blockId,
            source: raw.source,
            html,
            startLine: raw.startLine,
            endLine: raw.endLine
          });
        }

        result = { blocks, changedIndexes: [...changed], toc };
        break;
      }

      default:
        throw new Error(`Unknown message type: ${type}`);
    }

    const response: WorkerResponse = { id, type: 'result', payload: result };
    self.postMessage(response);
  } catch (error) {
    const response: WorkerResponse = {
      id,
      type: 'error',
      error: error instanceof Error ? error.message : String(error)
    };
    self.postMessage(response);
  }
};

// Export empty to make this a module
export {};