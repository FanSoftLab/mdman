// Runs the markdown pipeline off the main thread.
import { renderMarkdown } from './markdownCore';

self.onmessage = async (event: MessageEvent<{ id: number; markdown: string }>) => {
  const { id, markdown } = event.data;
  try {
    self.postMessage({ id, result: await renderMarkdown(markdown) });
  } catch (error) {
    self.postMessage({ id, error: error instanceof Error ? error.message : String(error) });
  }
};
