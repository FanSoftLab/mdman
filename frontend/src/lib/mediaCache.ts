import { resolveMediaURL } from './platform';

/**
 * Cross-render cache for resolved media data URLs, so unchanged images do not
 * cross the Go bridge on every render. Bounded by entries and by size.
 * Cleared when the window regains focus, because images may have been edited in
 * another app; the Go side still answers unchanged files from its own cache.
 */
const cache = new Map<string, string>();
const MAX_ENTRIES = 256;
const MAX_CHARS = 64 * 1024 * 1024;
let chars = 0;

export function clearMediaCache(): void {
	cache.clear();
	chars = 0;
}

export async function resolveMediaCached(markdownFile: string, mediaPath: string): Promise<string> {
	const key = markdownFile + '|' + mediaPath;
	const hit = cache.get(key);
	if (hit !== undefined) {
		// re-insert to mark as most recently used
		cache.delete(key);
		cache.set(key, hit);
		return hit;
	}
	const url = await resolveMediaURL(markdownFile, mediaPath);
	// Failures are not cached: the image may appear later.
	if (url === mediaPath || cache.has(key)) return url;
	cache.set(key, url);
	chars += url.length;
	for (const [oldKey, oldUrl] of cache) {
		if (cache.size <= 1 || (cache.size <= MAX_ENTRIES && chars <= MAX_CHARS)) break;
		cache.delete(oldKey);
		chars -= oldUrl.length;
	}
	return url;
}
