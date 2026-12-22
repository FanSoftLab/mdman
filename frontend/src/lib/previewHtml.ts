import DOMPurify from 'dompurify';
import { resolveMediaCached } from './mediaCache';

// Documents are untrusted: a script running in the page could call the Go
// backend and read, change or delete any of the user's files.
const SANITIZE_OPTIONS = {
  // KaTeX keeps the TeX source in <annotation> for copy and accessibility.
  ADD_TAGS: ['semantics', 'annotation'],
  ADD_ATTR: ['encoding'],
  FORBID_TAGS: ['style', 'form'],
  // DOMPurify's default list, plus "C:\\..." paths for local images on Windows.
  ALLOWED_URI_REGEXP: /^(?:(?:https?|mailto|tel):|[a-z]:[\\/]|[^a-z]|[a-z+.-]+(?:[^a-z+.\-:]|$))/i,
  RETURN_DOM: true as const
};

const COPY_ICON =
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path></svg>';

const isRemote = (src: string) => /^(?:https?|data|blob|wails):/i.test(src);

export interface PreparedHtml {
  html: string;
  hasLocalImages: boolean;
}

/** Sanitize rendered markdown, inline local images and add copy buttons. */
export async function prepareBlockHtml(
  html: string,
  baseFilePath: string,
  copyLabel: string
): Promise<PreparedHtml> {
  // The returned body belongs to an inert document: nothing loads or runs here.
  const body = DOMPurify.sanitize(html, SANITIZE_OPTIONS) as unknown as HTMLElement;
  let hasLocalImages = false;

  if (baseFilePath) {
    for (const img of body.querySelectorAll('img[src]')) {
      const src = img.getAttribute('src')!;
      if (!src || isRemote(src)) continue;
      hasLocalImages = true;
      img.setAttribute('src', await resolveMediaCached(baseFilePath, src));
    }
  }

  for (const pre of body.querySelectorAll('pre')) {
    if (pre.querySelector('.mermaid')) continue;
    const wrapper = body.ownerDocument.createElement('div');
    wrapper.className = 'code-block-wrapper';
    pre.replaceWith(wrapper);
    const button = body.ownerDocument.createElement('button');
    button.className = 'copy-code-btn';
    button.title = copyLabel;
    button.innerHTML = COPY_ICON;
    wrapper.append(pre, button);
  }

  return { html: body.innerHTML, hasLocalImages };
}
