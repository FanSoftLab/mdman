import type { RenderResult } from './markdownCore';

export type { MarkdownBlock, TocEntry, RenderResult } from './markdownCore';

interface Pending {
  resolve: (value: RenderResult) => void;
  reject: (reason: Error) => void;
  timer: ReturnType<typeof setTimeout>;
}

const WORKER_TIMEOUT_MS = 30000;
const pending = new Map<number, Pending>();
let worker: Worker | null = null;
let workerInit: Promise<Worker> | null = null;
let requestId = 0;

function settle(id: number): Pending | undefined {
  const request = pending.get(id);
  if (request) {
    clearTimeout(request.timer);
    pending.delete(id);
  }
  return request;
}

/** Drop the worker; the next render starts a new one. */
function resetWorker(reason: string) {
  worker?.terminate();
  worker = null;
  workerInit = null;
  for (const id of [...pending.keys()]) settle(id)?.reject(new Error(reason));
}

function getWorker(): Promise<Worker> {
  workerInit ??= import('./markdownWorker.ts?worker').then(({ default: MarkdownWorker }) => {
    const instance = new MarkdownWorker();
    instance.onmessage = (event: MessageEvent<{ id: number; result?: RenderResult; error?: string }>) => {
      const { id, result, error } = event.data;
      const request = settle(id);
      if (result) request?.resolve(result);
      else request?.reject(new Error(error || 'Worker error'));
    };
    instance.onerror = (event) => resetWorker(event.message || 'Worker failed');
    worker = instance;
    return instance;
  });
  return workerInit;
}

async function renderInWorker(markdown: string): Promise<RenderResult> {
  const target = await getWorker();
  return new Promise((resolve, reject) => {
    const id = ++requestId;
    const timer = setTimeout(() => resetWorker('Worker timeout'), WORKER_TIMEOUT_MS);
    pending.set(id, { resolve, reject, timer });
    target.postMessage({ id, markdown });
  });
}

/** Render markdown into blocks in the worker, or on the main thread if it fails. */
export async function renderDocument(markdown: string): Promise<RenderResult> {
  try {
    return await renderInWorker(markdown);
  } catch (error) {
    console.warn('Worker render failed, falling back to main thread:', error);
    const { renderMarkdown } = await import('./markdownCore');
    return renderMarkdown(markdown);
  }
}
