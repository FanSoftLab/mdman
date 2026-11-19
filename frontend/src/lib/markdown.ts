import type { MarkdownBlock, TocEntry, RenderResult } from './markdownWorker';

// Type for the worker message/response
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

// Worker instance (lazy-initialized)
let worker: Worker | null = null;
let workerReady = false;
let initPromise: Promise<void> | null = null;
const pendingRequests = new Map<string, { resolve: (value: any) => void; reject: (reason: any) => void }>();
let requestId = 0;

/**
 * Initialize the web worker for markdown processing
 */
async function initWorker(): Promise<void> {
  if (workerReady || initPromise) return initPromise;

  initPromise = (async () => {
    try {
      // Dynamic import to create worker - Vite will handle this
      const workerModule = await import('./markdownWorker.ts?worker');
      worker = new workerModule.default();

      worker.onmessage = (event: MessageEvent<WorkerResponse>) => {
        const { id, type, payload, error } = event.data;
        const pending = pendingRequests.get(id);
        if (pending) {
          pendingRequests.delete(id);
          if (type === 'result') {
            pending.resolve(payload);
          } else {
            pending.reject(new Error(error || 'Worker error'));
          }
        }
      };

      worker.onerror = (error) => {
        console.error('Markdown worker error:', error);
        // Reject all pending requests
        for (const [, pending] of pendingRequests) {
          pending.reject(new Error('Worker disconnected'));
        }
        pendingRequests.clear();
        workerReady = false;
        worker = null;
      };

      workerReady = true;
    } catch (error) {
      console.warn('Failed to initialize markdown worker, falling back to main thread:', error);
      workerReady = false;
      worker = null;
    }
  })();

  return initPromise;
}

/**
 * Send a message to the worker and wait for response
 */
async function sendToWorker<T>(type: WorkerMessage['type'], payload: any): Promise<T> {
  await initWorker();

  // If worker failed to initialize, throw to trigger fallback
  if (!worker || !workerReady) {
    throw new Error('Worker not available');
  }

  const id = `${type}-${++requestId}`;
  return new Promise<T>((resolve, reject) => {
    pendingRequests.set(id, { resolve, reject });
    worker!.postMessage({ type, id, payload } as WorkerMessage);

    // Timeout fallback
    setTimeout(() => {
      if (pendingRequests.has(id)) {
        pendingRequests.delete(id);
        reject(new Error('Worker timeout'));
      }
    }, 30000); // 30 second timeout
  });
}

/**
 * Fallback: process markdown on main thread (same as original implementation)
 */
let fallbackProcessor: any = null;
let fallbackParser: any = null;
let fallbackBlockProcessor: any = null;

async function getFallbackProcessors() {
  if (fallbackProcessor) return;

  // Dynamic imports for main-thread fallback
  const { unified } = await import('unified');
  const remarkParse = (await import('remark-parse')).default;
  const remarkGfm = (await import('remark-gfm')).default;
  const remarkMath = (await import('remark-math')).default;
  const remarkRehype = (await import('remark-rehype')).default;
  const rehypeKatex = (await import('rehype-katex')).default;
  const rehypeHighlight = (await import('rehype-highlight')).default;
  const rehypeSlug = (await import('rehype-slug')).default;
  const rehypeStringify = (await import('rehype-stringify')).default;
  const { visit } = await import('unist-util-visit');
  const GithubSlugger = (await import('github-slugger')).default;

  // Custom plugin to inject source line numbers into HTML elements
  function rehypeSourceLines() {
    return (tree: any) => {
      visit(tree, 'element', (node: any) => {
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
    return (tree: any) => {
      visit(tree, 'code', (node: any) => {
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

  fallbackProcessor = unified()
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

  fallbackParser = unified()
    .use(remarkParse)
    .use(remarkGfm)
    .use(remarkMath);

  fallbackBlockProcessor = unified()
    .use(remarkParse)
    .use(remarkGfm)
    .use(remarkMath)
    .use(remarkMermaid)
    .use(remarkRehype, { allowDangerousHtml: true })
    .use(rehypeKatex)
    .use(rehypeHighlight, { detect: true, ignoreMissing: true })
    .use(rehypeSourceLines)
    .use(rehypeStringify, { allowDangerousHtml: true });
}

// Fallback implementations
function fallbackBlocksFromTree(tree: any, markdown: string): { source: string; startLine: number; endLine: number }[] {
  const lines = markdown.split('\n');
  const blocks: { source: string; startLine: number; endLine: number }[] = [];
  for (const node of tree.children) {
    if (node.position) {
      const startLine = node.position.start.line;
      const endLine = node.position.end.line;
      const source = lines.slice(startLine - 1, endLine).join('\n');
      blocks.push({ source, startLine, endLine });
    }
  }
  return blocks;
}

function fallbackGenerateBlockId(source: string, startLine: number, index: number): string {
  let hash = 0;
  const str = source + '|' + startLine;
  for (let i = 0; i < str.length; i++) {
    const char = str.charCodeAt(i);
    hash = ((hash << 5) - hash) + char;
    hash = hash & hash;
  }
  return `b${index}-${Math.abs(hash).toString(36)}-${startLine}`;
}

async function fallbackBuildSlugMapAndToc(tree: any, blocks: { source: string; startLine: number; endLine: number }[]): Promise<{
  slugMap: Map<string, any>;
  toc: TocEntry[];
}> {
  const headingInfoMap = new Map<string, any>();
  const toc: TocEntry[] = [];
  const { default: GithubSlugger } = await import('github-slugger');
  const slugger = new GithubSlugger();
  const headingOccurrences = new Map<string, number>();

  const { visit } = await import('unist-util-visit');

  visit(tree, 'heading', (node: any) => {
    let text = '';
    visit(node, 'text', (textNode: any) => {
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

function fallbackDecodeHtmlEntities(text: string): string {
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

function fallbackApplySlugsToBlockHTML(blockHTML: string, slugMap: Map<string, any>, blockId: string): string {
  const headingRegex = /<h([1-6])(\s+[^>]*)?>(.+?)<\/h\1>/g;
  let result = blockHTML;

  result = result.replace(headingRegex, (match, level, attrs, content) => {
    let plainText = content.replace(/<[^>]+>/g, '');
    plainText = fallbackDecodeHtmlEntities(plainText);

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

// LRU cache for pre-slug block HTML (shared between worker and fallback)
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

/**
 * Render markdown into blocks with worker (with fallback to main thread).
 */
export async function renderDocument(
  prevBlocks: MarkdownBlock[] | null,
  markdown: string
): Promise<RenderResult> {
  // Try worker first
  try {
    return await sendToWorker<RenderResult>('renderBlocks', { prevBlocks, markdown });
  } catch (error) {
    console.warn('Worker render failed, falling back to main thread:', error);
  }

  // Fallback to main thread
  await getFallbackProcessors();

  if (!markdown.trim()) {
    return { blocks: [], changedIndexes: [], toc: [] };
  }

  const tree = fallbackParser.parse(markdown);
  const rawBlocks = fallbackBlocksFromTree(tree, markdown);
  const { slugMap, toc } = await fallbackBuildSlugMapAndToc(tree, rawBlocks);

  const blocks: MarkdownBlock[] = [];
  const changed = new Set<number>();

  for (let i = 0; i < rawBlocks.length; i++) {
    const raw = rawBlocks[i];
    const id = fallbackGenerateBlockId(raw.source, raw.startLine, i);
    const prev = prevBlocks && prevBlocks[i] && prevBlocks[i].id === id ? prevBlocks[i] : null;
    if (!prev) changed.add(i);

    let preSlugHtml = getCachedBlockHtml(raw.source);
    if (preSlugHtml === null) {
      const preprocessed = fallbackPreprocessDisplayMath(raw.source);
      const result = await fallbackBlockProcessor.process(preprocessed);
      preSlugHtml = String(result);
      putCachedBlockHtml(raw.source, preSlugHtml);
      changed.add(i);
    }

    const html = fallbackApplySlugsToBlockHTML(preSlugHtml, slugMap, `block-${i}`);

    blocks.push({
      id,
      source: raw.source,
      html,
      startLine: raw.startLine,
      endLine: raw.endLine
    });
  }

  return { blocks, changedIndexes: [...changed], toc };
}

/**
 * Fallback preprocess display math (duplicate to avoid circular deps)
 */
function fallbackPreprocessDisplayMath(markdown: string): string {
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

/**
 * Split markdown into top-level blocks (uses worker with fallback)
 */
export async function splitIntoBlocks(markdown: string): Promise<{ source: string; startLine: number; endLine: number }[]> {
  try {
    return await sendToWorker('splitBlocks', { markdown });
  } catch (error) {
    console.warn('Worker splitBlocks failed, falling back:', error);
    await getFallbackProcessors();
    if (!markdown.trim()) return [];
    const tree = fallbackParser.parse(markdown);
    return fallbackBlocksFromTree(tree, markdown);
  }
}

/**
 * Extract table of contents from markdown (uses worker with fallback)
 */
export async function extractTableOfContents(markdown: string): Promise<TocEntry[]> {
  try {
    return await sendToWorker('extractToc', { markdown });
  } catch (error) {
    console.warn('Worker extractToc failed, falling back:', error);
    await getFallbackProcessors();
    if (!markdown.trim()) return [];
    const tree = fallbackParser.parse(markdown);
    const blocks = fallbackBlocksFromTree(tree, markdown);
    const { toc } = await fallbackBuildSlugMapAndToc(tree, blocks);
    return toc;
  }
}

/**
 * Process markdown string to HTML (legacy full render, uses worker with fallback)
 */
export async function processMarkdown(markdown: string): Promise<string> {
  try {
    return await sendToWorker('render', { markdown });
  } catch (error) {
    console.warn('Worker processMarkdown failed, falling back:', error);
    await getFallbackProcessors();
    const preprocessed = fallbackPreprocessDisplayMath(markdown);
    const result = await fallbackProcessor.process(preprocessed);
    return String(result);
  }
}

/**
 * Synchronous version for when async isn't needed (main thread only)
 */
export function processMarkdownSync(markdown: string): string {
  // For sync version, we can't use worker, so we'd need synchronous fallback
  // This is kept for compatibility but shouldn't be used in hot paths
  console.warn('processMarkdownSync runs on main thread - consider using async version');
  // Note: This would need the fallback processors initialized synchronously
  // which isn't possible with dynamic imports. Kept for API compatibility.
  return markdown; // Placeholder - actual sync impl would need sync processor
}

/**
 * Check if web worker is available and working
 */
export function isWorkerAvailable(): boolean {
  return workerReady && worker !== null;
}

/**
 * Terminate the worker (for cleanup)
 */
export function terminateWorker(): void {
  if (worker) {
    worker.terminate();
    worker = null;
    workerReady = false;
    initPromise = null;
    pendingRequests.clear();
  }
}