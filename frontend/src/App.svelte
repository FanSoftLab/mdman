<script lang="ts">
	import { onMount } from 'svelte';
	import { appState } from './lib/appState.svelte';
	import type { TocEntry } from './lib/markdown';
	import Editor from './lib/components/Editor.svelte';
	import Preview from './lib/components/Preview.svelte';
	import Toolbar from './lib/components/Toolbar.svelte';
	import { t, initLocale, setLocale, getLocale, type Locale } from './lib/i18n/index.svelte';
	import * as platform from './lib/platform';
	import type { RecentFile } from './lib/platform';
	import Sidebar from './lib/components/Sidebar.svelte';
	import SettingsPanel from './lib/components/SettingsPanel.svelte';
	import HelpPanel from './lib/components/HelpPanel.svelte';
	import RecentPanel from './lib/components/RecentPanel.svelte';
	import TabBar, { type Tab } from './lib/components/TabBar.svelte';
	import FindReplace from './lib/components/FindReplace.svelte';
	import 'katex/dist/katex.min.css';
	import 'github-markdown-css/github-markdown-dark.css';
	import 'highlight.js/styles/github-dark.css';

	let editorRef = $state<Editor | undefined>(undefined);
	let previewRef = $state<Preview | undefined>(undefined);

	// Auto-hide UI state
	let showSidebar = $state(true);
	let showToolbar = $state(true);
	let mouseNearSidebar = $state(false);
	let mouseNearToolbar = $state(false);

	// Table of Contents state (persisted)
	let showTOC = $state(false);
	let activeHeadingId = $state<string | null>(null);
	let tocItems = $state.raw<TocEntry[]>([]);
	let themeApp = $state<'dark' | 'light' | 'system'>('system');
	let themePreview = $state<'dark' | 'light' | 'system'>('system');
	let settingsOpen = $state(false);
	let helpOpen = $state(false);
	let recentOpen = $state(false);
	let findOpen = $state(false);
	let findRef = $state<FindReplace>();
	let recentFiles = $state<RecentFile[]>([]);
	let workspace = $state('');
	let tabs = $state<Tab[]>([{ id: 'boot', title: 'untitled.md', path: '', dirty: false }]);
	let activeTabId = $state('boot');
	let recentMax = $state(20);
	const dirtyTabs = $derived(tabs.some((t) => t.dirty));
	const activeTab = $derived(tabs.find((t) => t.id === activeTabId));

	// Load TOC state from platform settings
	async function loadTOCState(): Promise<boolean | null> {
		try {
			const settings = await platform.getSettings();
			if (typeof settings.showTOC === 'boolean') {
				showTOC = settings.showTOC;
				return showTOC;
			}
		} catch {
			// ignore
		}
		return null;
	}

	// Save TOC state to platform settings
	async function saveTOCState() {
		try {
			await platform.saveSettings({ showTOC });
		} catch {
			// ignore
		}
	}

	// Track active heading on scroll.
	// rAF-throttled: this was previously called on EVERY preview scroll event and
	// performed getElementById + getBoundingClientRect per heading (layout thrash).
	let headingRAF: number | null = null;
	function scheduleActiveHeading() {
		if (headingRAF !== null) return;
		headingRAF = requestAnimationFrame(() => {
			headingRAF = null;
			updateActiveHeading();
		});
	}

	function updateActiveHeading() {
		if (tocItems.length === 0) return;

		const previewPane = document.querySelector('.preview-pane');
		if (!previewPane) return;

		const headings = tocItems.map(item => previewPane.querySelector(`#${CSS.escape(item.id)}`)).filter(Boolean) as HTMLElement[];
		if (headings.length === 0) return;

		let currentActive: string | null = null;
		const previewRect = previewPane.getBoundingClientRect();
		const offset = 100; // Offset from top of preview pane to consider heading as active

		for (const heading of headings) {
			const rect = heading.getBoundingClientRect();
			// Calculate position relative to the preview pane
			const relativeTop = rect.top - previewRect.top;
			if (relativeTop <= offset) {
				currentActive = heading.id;
			}
		}

		// If no heading is above the threshold, use the first one
		if (!currentActive && headings.length > 0) {
			currentActive = headings[0].id;
		}

		activeHeadingId = currentActive;
	}

	// Auto-hide UI effect: hide sidebar/toolbar when enabled, show when disabled.
	// Note: never touch showDesktopSidebar here — it is the user's persisted choice.
	$effect(() => {
		if (appState.autoHideUI) {
			// When auto-hide is enabled, hide the UI elements
			showSidebar = false;
			showToolbar = false;
		} else {
			// When auto-hide is disabled, show the UI elements
			showSidebar = true;
			showToolbar = true;
		}
	});

	// Scroll to heading in preview
	function scrollToHeading(id: string) {
		const element = document.querySelector(`.preview-container #${CSS.escape(id)}`);
		if (element) {
			// Find the scrollable preview container (the div with overflow)
			const previewContainer = element.closest('.preview-container');
			if (previewContainer) {
				// Calculate position relative to the scroll container
				const containerRect = previewContainer.getBoundingClientRect();
				const elementRect = element.getBoundingClientRect();
				const scrollTop = previewContainer.scrollTop + (elementRect.top - containerRect.top) - 20;
				previewContainer.scrollTo({
					top: scrollTop,
					behavior: 'smooth'
				});
			}
		}
		// The panel covers the preview here, so uncover the heading.
		if (narrow && tocVisible) toggleTOC();
	}

	function toggleTOC() {
		showTOC = !tocVisible;
		if (showTOC && narrow) settingsOpen = recentOpen = false;
		saveTOCState();
		void persistUiSettings();
	}

	// Responsive state
	let isMobile = $state(false);
	let showMobileSidebar = $state(false);
	let showDesktopSidebar = $state(true);


	function resolveTheme(pref: 'dark' | 'light' | 'system'): 'dark' | 'light' {
		if (pref === 'system') {
			return window.matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark';
		}
		return pref;
	}
	function applyThemes() {
		appState.resolvedAppTheme = resolveTheme(themeApp);
		appState.resolvedPreviewTheme = resolveTheme(themePreview);
		const appTheme = appState.resolvedAppTheme;
		document.documentElement.dataset.theme = appTheme;
		document.documentElement.classList.toggle('theme-light', appTheme === 'light');
		document.documentElement.classList.toggle('theme-dark', appTheme === 'dark');
		document.documentElement.style.colorScheme = appTheme;
		document.body?.classList.toggle('theme-light', appTheme === 'light');
		document.body?.classList.toggle('theme-dark', appTheme === 'dark');
		// Toggle markdown CSS class for preview
		document.documentElement.classList.toggle('preview-theme-light', appState.resolvedPreviewTheme === 'light');
	}
	function newTabId() {
		return 'tab-' + Math.random().toString(36).slice(2, 10);
	}
	function basename(path: string) {
		const norm = path.replace(/\\/g, '/');
		const parts = norm.split('/').filter(Boolean);
		return parts[parts.length - 1] || path;
	}
	/** Contents of the open tabs. The active one is live in appState.buffer. */
	interface OpenDoc {
		content: string;
		/** Content as last read from or written to disk */
		saved: string;
		/** The editor works with \n only; the file's own style is restored on save */
		eol: '\n' | '\r\n';
		/** Reading failed: saving in place would destroy the file */
		unreadable?: boolean;
	}
	const docs = new Map<string, OpenDoc>();
	let switchSeq = 0;
	let ready = false;

	function toDoc(raw: string): OpenDoc {
		const content = raw.replace(/\r\n?/g, '\n');
		return { content, saved: content, eol: raw.includes('\r\n') ? '\r\n' : '\n' };
	}

	function patchTab(id: string, patch: Partial<Tab>) {
		tabs = tabs.map((t) => (t.id === id ? { ...t, ...patch } : t));
	}

	/** Move the editor content into the active tab's document. */
	function stashActive() {
		editorRef?.flush();
		const doc = docs.get(activeTabId);
		if (doc) doc.content = appState.buffer;
	}

	function showDoc(id: string, doc: OpenDoc) {
		docs.set(id, doc);
		activeTabId = id;
		appState.buffer = doc.content;
	}

	async function loadDoc(tab: Tab): Promise<OpenDoc> {
		if (!tab.path) return toDoc('');
		try {
			const [stat] = await platform.statFiles([tab.path]);
			const doc = toDoc(await platform.readFile(tab.path));
			patchTab(tab.id, { lastModNs: stat?.modNs, lastSize: stat?.size });
			return doc;
		} catch (err) {
			void platform.showError(String(err));
			return { ...toDoc(''), unreadable: true };
		}
	}

	async function activateTab(id: string) {
		const seq = ++switchSeq;
		const tab = tabs.find((t) => t.id === id);
		if (!tab) return;
		let doc = docs.get(id);
		if (!doc || (doc.unreadable && !tab.dirty)) doc = await loadDoc(tab);
		// Another switch or a close may have happened during the read.
		if (seq !== switchSeq || !tabs.some((t) => t.id === id)) return;
		stashActive();
		showDoc(id, doc);
		await checkActiveFileExternalChange();
		await persistUiSettings();
	}

	function addTab(path: string, title: string, doc: OpenDoc) {
		switchSeq++;
		stashActive();
		const id = newTabId();
		tabs = [...tabs, { id, title, path, dirty: false }];
		showDoc(id, doc);
		return id;
	}

	async function newTab() {
		addTab('', 'untitled.md', toDoc(''));
		await persistUiSettings();
	}

	async function openInTab(path: string, title: string, content: string) {
		const existing = tabs.find((t) => t.path && t.path === path);
		if (existing) {
			await activateTab(existing.id);
			return;
		}
		const id = addTab(path, title || t('untitled'), toDoc(content));
		await refreshTabStat(id, path);
	}

	async function closeTab(id: string) {
		if (id === activeTabId) stashActive();
		const index = tabs.findIndex((t) => t.id === id);
		const tab = tabs[index];
		if (!tab) return;
		if (tab.dirty && !(await platform.confirm(t('confirmCloseTab', { name: tab.title })))) return;
		const rest = tabs.filter((t) => t.id !== id);
		tabs = rest;
		docs.delete(id);
		editorRef?.forget(id);
		if (id !== activeTabId) await persistUiSettings();
		else if (rest.length) await activateTab(rest[Math.min(index, rest.length - 1)].id);
		else await newTab();
	}

	/** Remember the file's mtime and size after we read or wrote it. */
	async function refreshTabStat(tabId: string, path: string) {
		try {
			const [st] = await platform.statFiles([path]);
			if (st?.exists) patchTab(tabId, { lastModNs: st.modNs, lastSize: st.size });
		} catch {
			/* ignore */
		}
	}

	/** Has the file changed on disk since this tab last read or wrote it? */
	async function changedOnDisk(tab: Tab): Promise<boolean> {
		if (!tab.path || tab.lastModNs === undefined) return false;
		const [st] = await platform.statFiles([tab.path]);
		return !!st?.exists && (st.modNs !== tab.lastModNs || st.size !== tab.lastSize);
	}

	/** Reload the active tab if its file changed on disk and it has no edits. */
	async function checkActiveFileExternalChange(): Promise<void> {
		const tab = activeTab;
		if (!tab?.path || tab.dirty || document.hidden || saving) return;
		try {
			if (!(await changedOnDisk(tab))) return;
			const [st] = await platform.statFiles([tab.path]);
			const doc = toDoc(await platform.readFile(tab.path));
			// The user may have typed, saved or switched tabs during the read.
			editorRef?.flush();
			if (activeTabId !== tab.id || activeTab?.dirty || activeTab?.lastModNs !== tab.lastModNs) return;
			showDoc(tab.id, doc);
			patchTab(tab.id, { lastModNs: st.modNs, lastSize: st.size });
		} catch (err) {
			console.warn('external change check failed', err);
		}
	}

	async function persistUiSettings() {
		// Before the session is restored this would overwrite it with defaults.
		if (!ready) return;
		await platform.saveSettings({
			themeApp,
			themePreview,
			locale: getLocale(),
			showTOC,
			showDesktopSidebar,
			viewOnlyMode: appState.viewOnlyMode,
			sidebarWidth,
			editorWidthPercent,
			tocWidth,
			session: {
				tabs: tabs.map((t) => ({ id: t.id, title: t.title, path: t.path })),
				activeTabId,
			},
		});
	}

	let saving = $state(false);

	async function saveCurrent(as = false) {
		if (saving) return;
		saving = true;
		try {
			stashActive();
			const tab = activeTab;
			const doc = docs.get(activeTabId);
			if (!tab || !doc) return;
			const { content } = doc;
			const raw = doc.eol === '\n' ? content : content.replaceAll('\n', doc.eol);
			let path = tab.path;
			if (as || !path || doc.unreadable) {
				path = await platform.saveFileAs(raw, tab.title || t('untitled'));
				if (!path) return;
			} else {
				if ((await changedOnDisk(tab)) && !(await platform.confirm(t('confirmOverwrite', { name: tab.title })))) return;
				await platform.writeFile(path, raw);
			}
			doc.saved = content;
			doc.unreadable = false;
			// The file may already be open in another tab, which is now outdated.
			// Keep that tab only if it holds edits of its own.
			tabs = tabs.filter((t) => t.id === tab.id || t.path !== path || t.dirty);
			// Typing may have continued while the file was being written.
			const current = activeTabId === tab.id ? appState.buffer : doc.content;
			patchTab(tab.id, { path, title: basename(path), dirty: current !== content });
			await refreshTabStat(tab.id, path);
			await loadRecentList();
			await persistUiSettings();
		} catch (err) {
			await platform.showError(`${t('saveFailed')}: ${err}`);
		} finally {
			saving = false;
		}
	}

	/** Keep links from navigating the app window away from the app. */
	function handleLinkClick(event: MouseEvent) {
		const link = (event.target as Element | null)?.closest?.('a, area');
		const href = link?.getAttribute('href') ?? link?.getAttribute('xlink:href'); // the latter in SVG
		if (!href) return;
		event.preventDefault();
		if (/^(https?|mailto|tel):/i.test(href)) {
			platform.openExternal(href);
			return;
		}
		if (event.button !== 0) return;
		let target = href;
		try {
			target = decodeURIComponent(href);
		} catch {
			/* not percent-encoded */
		}
		if (target.startsWith('#')) {
			scrollToHeading(target.slice(1));
			return;
		}
		const file = target.replace(/[?#].*$/, '');
		if (/\.(md|markdown|mdown|txt)$/i.test(file)) {
			const base = activeTab?.path ?? '';
			if (base || /^([a-z]:)?[\\/]/i.test(file)) void openPaths([joinPath(base, file)]);
		}
	}

	/** Resolve a link target against the file that contains it. */
	function joinPath(baseFile: string, target: string): string {
		if (/^([a-z]:)?[\\/]/i.test(target)) return target;
		const parts = baseFile.replace(/\\/g, '/').split('/').slice(0, -1);
		for (const part of target.replace(/\\/g, '/').split('/')) {
			if (part === '..') {
				if (parts.length > 1) parts.pop();
			} else if (part && part !== '.') parts.push(part);
		}
		return parts.join('/');
	}

	async function loadRecentList() {
		recentFiles = await platform.listRecent();
	}
	async function openPaths(paths: string[]) {
		for (const pth of paths || []) {
			if (!pth || pth.startsWith('-')) continue;
			try {
				const content = await platform.readFile(pth);
				await openInTab(pth, basename(pth), content);
			} catch (err) {
				await platform.showError(String(err));
			}
		}
		await loadRecentList();
		await persistUiSettings();
	}

	onMount(() => {
		// Check if mobile on mount
		const checkMobile = () => {
			isMobile = window.innerWidth < 768;
			if (!isMobile) {
				showMobileSidebar = false;
			}
		};
		checkMobile();
		window.addEventListener('resize', checkMobile);

		// Re-measure sections on window resize (affects wrapped text)
		let resizeTimeout: ReturnType<typeof setTimeout> | null = null;
		const handleResize = () => {
			if (resizeTimeout) clearTimeout(resizeTimeout);
			resizeTimeout = setTimeout(() => {
				syncSectionDimensions();
			}, 200);
		};
		window.addEventListener('resize', handleResize);

		return () => {
			window.removeEventListener('resize', checkMobile);
			window.removeEventListener('resize', handleResize);
			if (resizeTimeout) clearTimeout(resizeTimeout);
		};
	});


// Resizable pane state (persisted in platform settings)
const DEFAULT_SIDEBAR_WIDTH = 250;
const DEFAULT_EDITOR_PERCENT = 50;
const DEFAULT_SHOW_SIDEBAR = true;
const DEFAULT_TOC_WIDTH = 250;

let sidebarWidth = $state(DEFAULT_SIDEBAR_WIDTH);
let editorWidthPercent = $state(DEFAULT_EDITOR_PERCENT);
let tocWidth = $state(DEFAULT_TOC_WIDTH);
let isResizingSidebar = $state(false);
let isResizingEditor = $state(false);
let isResizingTOC = $state(false);

	let panelAreaWidth = $state(0);
	/** Too narrow for the editor, the preview and two side panels: show one panel, over the preview. */
	const narrow = $derived(panelAreaWidth > 0 && panelAreaWidth < tocWidth + 700);
	const tocVisible = $derived(showTOC && tocItems.length > 0 && !(narrow && (settingsOpen || recentOpen)));

// Load saved layout from platform settings
function clamp(value: number, min: number, max: number, fallback: number): number {
	if (!Number.isFinite(value)) return fallback;
	return Math.max(min, Math.min(max, value));
}

async function loadLayoutState(): Promise<{
	sidebarWidth?: number;
	editorWidthPercent?: number;
	showDesktopSidebar?: boolean;
	tocWidth?: number;
}> {
	const found: {
		sidebarWidth?: number;
		editorWidthPercent?: number;
		showDesktopSidebar?: boolean;
		tocWidth?: number;
	} = {};
	try {
		const settings = await platform.getSettings();
		if (typeof settings.sidebarWidth === 'number') {
			sidebarWidth = clamp(settings.sidebarWidth, 150, 500, DEFAULT_SIDEBAR_WIDTH);
			found.sidebarWidth = sidebarWidth;
		}
		if (typeof settings.editorWidthPercent === 'number') {
			editorWidthPercent = clamp(settings.editorWidthPercent, 20, 80, DEFAULT_EDITOR_PERCENT);
			found.editorWidthPercent = editorWidthPercent;
		}
		if (typeof settings.showDesktopSidebar === 'boolean') {
			showDesktopSidebar = settings.showDesktopSidebar;
			found.showDesktopSidebar = showDesktopSidebar;
		}
		if (typeof settings.tocWidth === 'number') {
			tocWidth = clamp(settings.tocWidth, 150, 400, DEFAULT_TOC_WIDTH);
			found.tocWidth = tocWidth;
		}
	} catch {
		// ignore
	}
	return found;
}

// Save layout state to platform settings
async function saveLayoutState() {
	try {
		await platform.saveSettings({
			sidebarWidth,
			editorWidthPercent,
			showDesktopSidebar,
			tocWidth
		});
	} catch {
		// ignore
	}
}

// Reset layout to defaults
async function resetLayout() {
	sidebarWidth = DEFAULT_SIDEBAR_WIDTH;
	editorWidthPercent = DEFAULT_EDITOR_PERCENT;
	showDesktopSidebar = DEFAULT_SHOW_SIDEBAR;
	tocWidth = DEFAULT_TOC_WIDTH;
	await saveLayoutState();
	void persistUiSettings();
}

	let externalPoll: ReturnType<typeof setInterval> | null = null;
	let unsubscribeOpenFiles: (() => void) | null = null;

	onMount(() => {
		void initDesktop();
		window.addEventListener('keydown', onKey, true);
		const systemTheme = window.matchMedia('(prefers-color-scheme: light)');
		systemTheme.addEventListener('change', applyThemes);
		return () => {
			if (externalPoll) clearInterval(externalPoll);
			unsubscribeOpenFiles?.();
			window.removeEventListener('keydown', onKey, true);
			systemTheme.removeEventListener('change', applyThemes);
		};
	});

	// The backend asks before closing the window while there are unsaved edits.
	$effect(() => {
		void platform.setDirty(dirtyTabs);
	});

	function openFind() {
		findOpen = true;
		findRef?.focus();
	}

	function onKey(e: KeyboardEvent) {
		if (e.key === 'F1' && !e.shiftKey) {
			e.preventDefault();
			helpOpen = !helpOpen;
			return;
		}
		if (helpOpen) return;
		if (!(e.ctrlKey || e.metaKey) || e.altKey) return;
		// On a non-Latin layout e.key is the local letter; use the physical key.
		const key = /^[a-z]$/i.test(e.key) ? e.key.toLowerCase() : e.code.replace(/^Key/, '').toLowerCase();
		const run = (action: () => unknown) => {
			e.preventDefault();
			e.stopPropagation(); // the editor has its own Ctrl+F
			void action();
		};
		if (key === 's') run(() => saveCurrent(e.shiftKey));
		else if (e.shiftKey) return;
		else if (key === 'o') run(openFile);
		else if (key === 'f' || key === 'h') run(openFind);
		else if (key === 't') run(newTab);
		else if (key === 'w') run(() => closeTab(activeTabId));
		else if (key === 'p') run(handlePrint);
	}

	async function openFile() {
		try {
			const r = await platform.openFileDialog();
			if (!r) return;
			await openInTab(r.path, r.name, r.content);
			await loadRecentList();
			await persistUiSettings();
		} catch (err) {
			await platform.showError(String(err));
		}
	}

	async function initDesktop() {
		const layoutFromLS = await loadLayoutState();
		const tocFromLS = await loadTOCState();
		await appState.initialize();

		try {
		await initLocale(); // Load locale from IndexedDB
		const settings = await platform.getSettings();
		if (settings.themeApp === 'dark' || settings.themeApp === 'light' || settings.themeApp === 'system') themeApp = settings.themeApp as any;
		if (settings.themePreview === 'dark' || settings.themePreview === 'light' || settings.themePreview === 'system') themePreview = settings.themePreview as any;
		if (settings.locale === 'en' || settings.locale === 'uk') await setLocale(settings.locale as Locale);
		if (typeof settings.recentFileMax === 'number') recentMax = settings.recentFileMax;
		applyThemes();
		workspace = (await platform.getWorkspace()) || '';
		// UI layout state from platform settings
		if (!tocFromLS && typeof settings.showTOC === 'boolean') showTOC = settings.showTOC as boolean;
		if (layoutFromLS.showDesktopSidebar === undefined && typeof settings.showDesktopSidebar === 'boolean') showDesktopSidebar = settings.showDesktopSidebar as boolean;
		if (layoutFromLS.sidebarWidth === undefined && typeof settings.sidebarWidth === 'number') sidebarWidth = clamp(settings.sidebarWidth as number, 150, 500, DEFAULT_SIDEBAR_WIDTH);
		if (layoutFromLS.editorWidthPercent === undefined && typeof settings.editorWidthPercent === 'number') editorWidthPercent = clamp(settings.editorWidthPercent as number, 20, 80, DEFAULT_EDITOR_PERCENT);
		if (layoutFromLS.tocWidth === undefined && typeof settings.tocWidth === 'number') tocWidth = clamp(settings.tocWidth as number, 150, 400, DEFAULT_TOC_WIDTH);
		await loadRecentList();
		const session = (settings.session as any) || (await platform.getSession());
		if (session && Array.isArray(session.tabs) && session.tabs.length) {
			tabs = session.tabs.map((tab: any) => ({ id: tab.id || newTabId(), title: tab.title || t('untitled'), path: tab.path || '', dirty: false }));
			const active = tabs.find((t) => t.id === session.activeTabId) ?? tabs[0];
			showDoc(active.id, await loadDoc(active));
		} else {
			const id = newTabId();
			tabs = [{ id, title: 'untitled.md', path: '', dirty: false }];
			showDoc(id, toDoc(''));
		}
		ready = true;
		const pending = await platform.consumePendingFiles();
		if (pending?.length) await openPaths(pending);
		unsubscribeOpenFiles = platform.onOpenFiles((paths) => { void openPaths(paths); });

		// Poll active tab for external disk changes (only when not dirty).
		// Inactive tabs are checked when they are activated.
		const EXTERNAL_POLL_MS = 1500;
		externalPoll = setInterval(() => {
			void checkActiveFileExternalChange();
		}, EXTERNAL_POLL_MS);

		// Window geometry is persisted only on app close (Go BeforeClose/Shutdown).

		} catch (err) {
			console.error('desktop init failed', err);
			if (!docs.has(activeTabId)) {
				const id = newTabId();
				tabs = [{ id, title: 'untitled.md', path: '', dirty: false }];
				showDoc(id, toDoc(''));
			}
			ready = true;
		}

		// Initial section measurement after a short delay to ensure DOM is ready
		setTimeout(() => {
			syncSectionDimensions();
		}, 500);

	}

	// Re-measure sections when word wrap changes (line heights change with wrapping)
	$effect(() => {
		// Access wordWrap to create dependency
		const _wordWrap = appState.wordWrap;

		// Use animation frames to allow editor to update its layout
		requestAnimationFrame(() => {
			requestAnimationFrame(() => {
				requestAnimationFrame(() => {
					syncSectionDimensions();
				});
			});
		});
	});

	// Re-measure sections when sidebar or view mode changes (affects editor width)
	$effect(() => {
		// Create dependencies on layout changes that affect width
		const _showDesktopSidebar = showDesktopSidebar;
		const _viewOnlyMode = appState.viewOnlyMode;

		// Skip initial run
		if (!editorRef || !previewRef) return;

		// Use animation frames to allow layout to settle
		requestAnimationFrame(() => {
			requestAnimationFrame(() => {
				requestAnimationFrame(() => {
					syncSectionDimensions();
				});
			});
		});
	});

	// Track which pane initiated the scroll to prevent feedback loops
	let activePane = $state<'editor' | 'preview' | null>(null);
	function handleEditorPointerOver() { activePane = 'editor'; }
	function handlePreviewPointerOver() { activePane = 'preview'; }

	let measureSectionsTimeout: ReturnType<typeof setTimeout> | null = null;
	let isResizingLayout = $derived(isResizingSidebar || isResizingEditor || isResizingTOC);

	let cachedScrollMapping: ScrollMappingData | null = null;

	function refreshScrollMapping() {
		cachedScrollMapping = buildScrollMapping();
	}

	function handleEditorChange(content: string) {
		appState.buffer = content;
		const dirty = content !== docs.get(activeTabId)?.saved;
		if (activeTab && !!activeTab.dirty !== dirty) patchTab(activeTabId, { dirty });

		// Schedule section measurement after content changes
		if (measureSectionsTimeout) {
			clearTimeout(measureSectionsTimeout);
		}
		measureSectionsTimeout = setTimeout(() => {
			syncSectionDimensions();
		}, 100);
	}

	// Sync section dimensions between editor and preview
	function syncSectionDimensions() {
		if (!editorRef || !previewRef) return;

		// Get section info from preview (which has the block line ranges)
		const previewSections = previewRef.getSectionInfo?.() || [];

		if (previewSections.length > 0) {
			// Measure corresponding sections in editor
			const sections = previewSections.map(s => ({
				startLine: s.startLine,
				endLine: s.endLine
			}));
			editorRef.measureSections?.(sections);
		}

		// Refresh the stable map after DOM measurements are complete
		refreshScrollMapping();
	}

	// Track last scroll positions to avoid micro-updates
	let lastEditorScrollTop = 0;
	let lastPreviewScrollTop = 0;

	let editorScrollRAF: number | null = null;
	let previewScrollRAF: number | null = null;

	function applyPreviewScroll(scrollTop: number, isPercent = false) {
		if (previewScrollRAF) cancelAnimationFrame(previewScrollRAF);
		previewScrollRAF = requestAnimationFrame(() => {
			if (isPercent) {
				previewRef?.scrollToPercent(scrollTop);
			} else {
				previewRef?.scrollToOffset(scrollTop);
			}
			previewScrollRAF = null;
		});
	}

	function applyEditorScroll(scrollTop: number, isPercent = false) {
		if (editorScrollRAF) cancelAnimationFrame(editorScrollRAF);
		editorScrollRAF = requestAnimationFrame(() => {
			if (isPercent) {
				editorRef?.scrollToPercent(scrollTop);
			} else {
				editorRef?.scrollToOffset(scrollTop);
			}
			editorScrollRAF = null;
		});
	}

	// Dynamic scroll threshold based on viewport (0.05% of client height, min 0.5px, max 2px)
	function getScrollSyncThreshold(): number {
		const editorDims = editorRef?.getScrollDimensions?.();
		if (!editorDims) return 0.5;
		return Math.max(0.5, Math.min(2, editorDims.clientHeight * 0.0005));
	}

	// Section descriptor linking editor and preview dimensions
	interface SectionDesc {
		editorDimension: { startOffset: number; endOffset: number; height: number };
		previewDimension: { startOffset: number; endOffset: number; height: number };
	}

	// Build section descriptors for scroll mapping
	interface ScrollMappingData {
		sections: SectionDesc[];
	}

	// Build scroll mapping data
	function buildScrollMapping(): ScrollMappingData | null {
		const editorSections = editorRef?.getEditorSections?.() || [];
		const previewSections = previewRef?.getSectionInfo?.() || [];

		if (editorSections.length === 0 || previewSections.length === 0) return null;

		const numSections = Math.min(editorSections.length, previewSections.length);
		const sections: SectionDesc[] = [];

		for (let i = 0; i < numSections; i++) {
			sections.push({
				editorDimension: editorSections[i].editorDimension,
				previewDimension: previewSections[i].previewDimension
			});
		}

		return { sections };
	}

	// Map scroll position from editor to preview using viewport-relative anchors
	// The key insight: we create anchor points where each section's START reaches the viewport TOP.
	// For the editor, scrollTop = section.startOffset means that section is at viewport top.
	// For the preview, scrollTop = section.startOffset means that section is at viewport top.
	// We also need to ensure scrolling to the END of editor maps to END of preview.
	function syncEditorToPreview(editorScrollTop: number): number | null {
		const mapping = cachedScrollMapping;
		if (!mapping || mapping.sections.length === 0) return null;

		const editorDims = editorRef?.getScrollDimensions?.();
		const previewDims = previewRef?.getScrollDimensions?.();
		if (!editorDims || !previewDims) return null;

		const editorMaxScroll = editorDims.scrollHeight - editorDims.clientHeight;
		const previewMaxScroll = previewDims.scrollHeight - previewDims.clientHeight;
		const { sections } = mapping;

		if (editorScrollTop <= 0) return 0;
		if (editorScrollTop >= editorMaxScroll - 1) return previewMaxScroll;

		// Find section where editorScrollTop is within [startOffset, nextSectionStartOffset]
		let i = 0;
		while (i < sections.length - 1 && editorScrollTop >= sections[i+1].editorDimension.startOffset) {
			i++;
		}

		const curr = sections[i];
		const next = sections[i + 1];

		const editorStart = curr.editorDimension.startOffset;
		const previewStart = curr.previewDimension.startOffset;

		if (next) {
			const editorEnd = next.editorDimension.startOffset;
			const previewEnd = next.previewDimension.startOffset;
			const editorDiff = editorEnd - editorStart;
			const ratio = editorDiff > 0 ? (editorScrollTop - editorStart) / editorDiff : 0;
			return previewStart + ratio * (previewEnd - previewStart);
			} else {
			// Last section interpolation to end of doc
			const editorRange = editorMaxScroll - editorStart;
			const editorRatio = editorRange > 0 ? (editorScrollTop - editorStart) / editorRange : 0;
			return previewStart + editorRatio * (previewMaxScroll - previewStart);
			}
			}

			// Map scroll position from preview to editor (mirror of above)
			function syncPreviewToEditor(previewScrollTop: number): number | null {
			const mapping = cachedScrollMapping;
			if (!mapping || mapping.sections.length === 0) return null;

			const editorDims = editorRef?.getScrollDimensions?.();
			const previewDims = previewRef?.getScrollDimensions?.();
			if (!editorDims || !previewDims) return null;

			const editorMaxScroll = editorDims.scrollHeight - editorDims.clientHeight;
			const previewMaxScroll = previewDims.scrollHeight - previewDims.clientHeight;
			const { sections } = mapping;

			if (previewScrollTop <= 0) return 0;
			if (previewScrollTop >= previewMaxScroll - 1) return editorMaxScroll;

			// Find section i where previewScrollTop is within [startOffset, nextStartOffset]
			let i = 0;
			while (i < sections.length - 1 && previewScrollTop >= sections[i+1].previewDimension.startOffset) {
			i++;
			}

			const curr = sections[i];
			const next = sections[i + 1];

			const previewStart = curr.previewDimension.startOffset;
			const editorStart = curr.editorDimension.startOffset;

			if (next) {
			const previewEnd = next.previewDimension.startOffset;
			const editorEnd = next.editorDimension.startOffset;
			const previewDiff = previewEnd - previewStart;
			const ratio = previewDiff > 0 ? (previewScrollTop - previewStart) / previewDiff : 0;
			return editorStart + ratio * (editorEnd - editorStart);
			} else {
			// Last section interpolation to end of doc
			const previewRange = previewMaxScroll - previewStart;
			const previewRatio = previewRange > 0 ? (previewScrollTop - previewStart) / previewRange : 0;
			return editorStart + previewRatio * (editorMaxScroll - editorStart);
			}
			}
	// Real-time scroll sync: Editor → Preview
	function handleEditorScroll(scrollInfo: { scrollTop: number; scrollHeight: number; clientHeight: number }) {
		if (!appState.syncScrollEnabled || activePane !== 'editor' || isResizingLayout) return;

		// Skip micro-updates
		const threshold = getScrollSyncThreshold();
		if (Math.abs(scrollInfo.scrollTop - lastEditorScrollTop) < threshold) return;
		lastEditorScrollTop = scrollInfo.scrollTop;

		// Use StackEdit-style section-based sync
		const targetScroll = syncEditorToPreview(scrollInfo.scrollTop);
		if (targetScroll !== null && previewRef) {
			applyPreviewScroll(targetScroll);
		} else {
			// Fallback to percentage-based
			const maxScroll = scrollInfo.scrollHeight - scrollInfo.clientHeight;
			const percent = maxScroll > 0 ? scrollInfo.scrollTop / maxScroll : 0;
			applyPreviewScroll(percent, true);
		}
	}

	// Real-time scroll sync: Preview → Editor (StackEdit-style)
	function handlePreviewScroll(scrollInfo: { scrollTop: number; scrollHeight: number; clientHeight: number }) {
		if (!appState.syncScrollEnabled || activePane !== 'preview' || isResizingLayout) return;

		// Skip micro-updates
		const threshold = getScrollSyncThreshold();
		if (Math.abs(scrollInfo.scrollTop - lastPreviewScrollTop) < threshold) return;
		lastPreviewScrollTop = scrollInfo.scrollTop;

		// Use StackEdit-style section-based sync
		const targetScroll = syncPreviewToEditor(scrollInfo.scrollTop);
		if (targetScroll !== null && editorRef) {
			applyEditorScroll(targetScroll);
		} else {
			// Fallback to percentage-based
			const maxScroll = scrollInfo.scrollHeight - scrollInfo.clientHeight;
			const percent = maxScroll > 0 ? scrollInfo.scrollTop / maxScroll : 0;
			applyEditorScroll(percent, true);
		}
	}

	// Handle mouse movement for auto-hide
	function handleMouseMove(event: MouseEvent) {
		if (!appState.autoHideUI) {
			showSidebar = true;
			showToolbar = true;
			return;
		}

		const x = event.clientX;
		const y = event.clientY;

		// Check if hovering over a dropdown menu or toolbar
		const target = event.target as HTMLElement;
		const isInDropdown = target.closest('.dropdown-menu') !== null ||
		                     target.closest('.toolbar') !== null ||
		                     target.closest('.toolbar-row') !== null;

		// Sidebar: trigger at the very edge (10px), stay visible while hovering over sidebar
		const isInSidebar = target.closest('.sidebar-wrapper') !== null;
		const atLeftEdge = x <= 10;
		mouseNearSidebar = atLeftEdge || isInSidebar;
		showSidebar = atLeftEdge || isInSidebar;

		// Toolbar: trigger at the very top edge (10px), stay visible while hovering over toolbar
		const atTopEdge = y <= 10;
		mouseNearToolbar = atTopEdge || isInDropdown;
		showToolbar = atTopEdge || isInDropdown;
	}

	// Print the preview from a hidden container in this document (see app.css), so
	// that only bundled styles and fonts are used and nothing is downloaded.
	async function handlePrint() {
		const content = await previewRef?.getHTMLForPrint?.();
		if (!content) return;
		let root = document.getElementById('print-root');
		if (!root) {
			root = document.createElement('div');
			root.id = 'print-root';
			root.className = 'markdown-body';
			document.body.append(root);
		}
		root.innerHTML = content;
		await Promise.all([...root.querySelectorAll('img')].map((img) => img.decode().catch(() => {})));
		window.print();
	}

	// Formatting shortcuts when the focus is outside the editor. Inside it,
	// CodeMirror has already handled the key.
	function handleKeydown(event: KeyboardEvent) {
		if (event.defaultPrevented || helpOpen) return;
		if (event.key === 'Escape') {
			if (settingsOpen || recentOpen) settingsOpen = recentOpen = false;
			else if (narrow && tocVisible) toggleTOC();
			return;
		}
		if (event.altKey || !(event.ctrlKey || event.metaKey)) return;
		const key = event.key.toLowerCase();
		if (key !== 'b' && key !== 'i') return;
		event.preventDefault();
		if (key === 'b') editorRef?.toggleBold();
		else editorRef?.toggleItalic();
	}

	// Sidebar resize handlers
	function startSidebarResize(event: MouseEvent) {
		event.preventDefault();
		isResizingSidebar = true;
		document.body.style.cursor = 'col-resize';
		document.body.style.userSelect = 'none';
	}

	// Editor/Preview resize handlers
	function startEditorResize(event: MouseEvent) {
		event.preventDefault();
		isResizingEditor = true;
		document.body.style.cursor = 'col-resize';
		document.body.style.userSelect = 'none';
	}

	// TOC resize handlers
	function startTOCResize(event: MouseEvent) {
		event.preventDefault();
		isResizingTOC = true;
		document.body.style.cursor = 'col-resize';
		document.body.style.userSelect = 'none';
	}

	// Handle mouse move for resizing
	function handleResizeMove(event: MouseEvent) {
		if (isResizingSidebar) {
			const newWidth = Math.max(150, Math.min(500, event.clientX));
			sidebarWidth = newWidth;
		}

		if (isResizingEditor) {
			const container = document.querySelector('.editor-preview-container') as HTMLElement;
			if (container) {
				const rect = container.getBoundingClientRect();
				const relativeX = event.clientX - rect.left;
				const percent = (relativeX / rect.width) * 100;
				editorWidthPercent = Math.max(20, Math.min(80, percent));
			}
		}

		if (isResizingTOC) {
			// Calculate width from right edge of window
			const newWidth = Math.max(150, Math.min(400, window.innerWidth - event.clientX));
			tocWidth = newWidth;
		}
	}

	/** Move a pane border with the arrow keys. */
	function handleResizeKey(event: KeyboardEvent, pane: 'sidebar' | 'editor' | 'toc') {
		const step = event.key === 'ArrowLeft' ? -1 : event.key === 'ArrowRight' ? 1 : 0;
		if (!step) return;
		event.preventDefault();
		if (pane === 'sidebar') sidebarWidth = Math.max(150, Math.min(500, sidebarWidth + step * 20));
		else if (pane === 'editor') editorWidthPercent = Math.max(20, Math.min(80, editorWidthPercent + step * 2));
		else tocWidth = Math.max(150, Math.min(400, tocWidth - step * 20));
		finishResize(pane !== 'toc');
	}

	// Handle mouse up to stop resizing
	function handleResizeEnd() {
		if (isResizingSidebar || isResizingEditor || isResizingTOC) {
			const needsRemeasure = isResizingSidebar || isResizingEditor;
			isResizingSidebar = false;
			isResizingEditor = false;
			isResizingTOC = false;
			document.body.style.cursor = '';
			document.body.style.userSelect = '';
			finishResize(needsRemeasure);
		}
	}

	function finishResize(needsRemeasure: boolean) {
		saveLayoutState();
		void persistUiSettings();

		// Re-measure sections after resize (affects wrapped text width)
		if (needsRemeasure) {
			// Use multiple animation frames to ensure layout has settled
			requestAnimationFrame(() => {
				requestAnimationFrame(() => {
					requestAnimationFrame(() => {
						syncSectionDimensions();
					});
				});
			});
		}
	}

</script>

<svelte:window
	onkeydown={handleKeydown}
	onmousemove={(e) => { handleMouseMove(e); handleResizeMove(e); }}
	onmouseup={handleResizeEnd}
	onclick={handleLinkClick}
	onauxclick={handleLinkClick}
	onbeforeunload={() => { void persistUiSettings(); }}
/>

<div class="app" data-theme={appState.resolvedAppTheme} class:theme-light={appState.resolvedAppTheme === "light"} class:auto-hide={appState.autoHideUI} class:resizing={isResizingSidebar || isResizingEditor} class:mobile={isMobile} class:sidebar-collapsed={!showDesktopSidebar && !isMobile}>
		<!-- Mobile sidebar overlay -->
		{#if isMobile && showMobileSidebar}
			<!-- svelte-ignore a11y_click_events_have_key_events -->
			<div
				class="mobile-overlay"
				onclick={() => { showMobileSidebar = false; }}
				role="button"
				tabindex="-1"
				aria-label="Close sidebar"
			></div>
		{/if}

		<div
			class="sidebar-wrapper"
			class:hidden={isMobile ? !showMobileSidebar : (!showDesktopSidebar && !appState.autoHideUI)}
			class:auto-hidden={!isMobile && appState.autoHideUI && !showSidebar}
			class:mobile-sidebar={isMobile}
			style={isMobile ? '' : `width: ${showDesktopSidebar ? sidebarWidth : 0}px;`}
		>
			<Sidebar
					workspace={workspace}
					onworkspace={(path) => { workspace = path; void persistUiSettings(); }}
					onopenfile={(path, content) => {
						void openInTab(path, basename(path), content).then(() => {
							void persistUiSettings();
							void loadRecentList();
						});
					}}
				/>
			{#if !isMobile && (appState.autoHideUI ? showSidebar : showDesktopSidebar)}
				<!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
				<div
					class="resize-handle resize-handle-sidebar"
					onmousedown={startSidebarResize}
					onkeydown={(e) => handleResizeKey(e, 'sidebar')}
					role="separator"
					tabindex="0"
					aria-orientation="vertical"
					aria-label={t('resizePane')}
					aria-valuenow={Math.round(sidebarWidth)}
				></div>
			{/if}
		</div>

	<main class="main-content">
			<div class="toolbar-row" class:hidden={appState.autoHideUI && !showToolbar}>
				<button
					class="sidebar-toggle-btn"
					title={isMobile ? t('toggleSidebar') : (showDesktopSidebar ? t('hideSidebar') : t('showSidebar'))}
					onclick={() => {
						if (isMobile) {
							showMobileSidebar = !showMobileSidebar;
						} else {
							showDesktopSidebar = !showDesktopSidebar;
							saveLayoutState();
							void persistUiSettings();
						}
					}}
				>
					<svg viewBox="0 0 16 16" fill="currentColor" width="16" height="16">
						<path d="M1 2.75A.75.75 0 011.75 2h12.5a.75.75 0 010 1.5H1.75A.75.75 0 011 2.75zm0 5A.75.75 0 011.75 7h12.5a.75.75 0 010 1.5H1.75A.75.75 0 011 7.75zM1.75 12a.75.75 0 000 1.5h12.5a.75.75 0 000-1.5H1.75z"/>
					</svg>
				</button>
				<Toolbar editor={editorRef} onPrint={handlePrint} onResetLayout={resetLayout} />
				<div class="status-area">
					<button
						class="toc-btn"
						class:active={tocVisible}
						title={t('tableOfContents')}
						onclick={toggleTOC}
						disabled={tocItems.length === 0}
					>
						<svg viewBox="0 0 16 16" fill="currentColor" width="14" height="14">
							<path d="M2 4a1 1 0 100-2 1 1 0 000 2zm3.75-1.5a.75.75 0 000 1.5h8.5a.75.75 0 000-1.5h-8.5zm0 5a.75.75 0 000 1.5h8.5a.75.75 0 000-1.5h-8.5zm0 5a.75.75 0 000 1.5h8.5a.75.75 0 000-1.5h-8.5zM3 8a1 1 0 11-2 0 1 1 0 012 0zm-1 6a1 1 0 100-2 1 1 0 000 2z"/>
						</svg>
					</button>
					<button class="toc-btn" class:active={recentOpen} title={t('recent')} onclick={() => { recentOpen = !recentOpen; settingsOpen = false; }}>
						<svg viewBox="0 0 16 16" fill="currentColor" width="14" height="14"><path d="M8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0ZM1.5 8a6.5 6.5 0 1 0 13 0 6.5 6.5 0 0 0-13 0Zm7-3.25v2.992l2.028.812a.75.75 0 0 1-.557 1.392l-2.5-1A.751.751 0 0 1 7 8.25v-3.5a.75.75 0 0 1 1.5 0Z"/></svg>
					</button>
					<button class="toc-btn" class:active={settingsOpen} title={t('settings')} onclick={() => { settingsOpen = !settingsOpen; recentOpen = false; }}>
						<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
							<path d="M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z"/>
							<path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.65 1.65 0 0 0 4.68 15a1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.65 1.65 0 0 0 9 4.68a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.65 1.65 0 0 0 19.4 9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"/>
						</svg>
					</button>
					<button class="toc-btn" class:active={helpOpen} title={t('help')} onclick={() => { helpOpen = !helpOpen; }}>
						<svg viewBox="0 0 16 16" fill="currentColor" width="14" height="14"><path d="M8 1.5a6.5 6.5 0 100 13 6.5 6.5 0 000-13zM0 8a8 8 0 1116 0A8 8 0 010 8zm9 3a1 1 0 11-2 0 1 1 0 012 0zM6.92 6.085c.081-.16.19-.31.354-.443.143-.119.34-.22.585-.287.27-.073.56-.08.824-.018.3.07.582.217.78.421.2.206.332.456.378.74.03.18.018.35-.027.516-.05.18-.144.34-.27.47-.13.135-.29.242-.47.314-.16.065-.33.1-.5.1h-.25a.75.75 0 000 1.5h.25c.292 0 .575-.06.84-.17.28-.115.54-.29.77-.52.23-.23.41-.5.54-.81.13-.32.19-.67.16-1.03a2.49 2.49 0 00-.7-1.55 2.49 2.49 0 00-1.49-.74 2.57 2.57 0 00-1.42.1 2.34 2.34 0 00-1.06.69 2.2 2.2 0 00-.45 1.08.75.75 0 001.48.2c.03-.19.1-.36.2-.5z"/></svg>
					</button>
					<button class="toc-btn" title={t('findReplace')} onclick={() => { findOpen = !findOpen; }}>
						<svg viewBox="0 0 16 16" fill="currentColor" width="14" height="14"><path d="M10.68 11.74a6 6 0 0 1-7.922-8.982 6 6 0 0 1 8.982 7.922l3.04 3.04a.749.749 0 0 1-.326 1.275.749.749 0 0 1-.734-.215ZM11.5 7a4.499 4.499 0 1 0-8.997 0A4.499 4.499 0 0 0 11.5 7Z"/></svg>
					</button>
					<button class="toc-btn" title={t('save')} onclick={() => saveCurrent()}>
						<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 448 512" fill="currentColor" width="14" height="14"><path d="M64 80c-8.8 0-16 7.2-16 16l0 320c0 8.8 7.2 16 16 16l320 0c8.8 0 16-7.2 16-16l0-242.7c0-4.2-1.7-8.3-4.7-11.3L320 86.6 320 176c0 17.7-14.3 32-32 32l-160 0c-17.7 0-32-14.3-32-32l0-96-32 0zm80 0l0 80 128 0 0-80-128 0zM0 96C0 60.7 28.7 32 64 32l242.7 0c17 0 33.3 6.7 45.3 18.7L429.3 128c12 12 18.7 28.3 18.7 45.3L448 416c0 35.3-28.7 64-64 64L64 480c-35.3 0-64-28.7-64-64L0 96zM160 320a64 64 0 1 1 128 0 64 64 0 1 1 -128 0z"/></svg>
					</button>
					<button class="toc-btn" title={t('saveAs')} onclick={() => saveCurrent(true)}>
						<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512" fill="currentColor" width="14" height="14"><path d="M64 48l224 0c8.8 0 16 7.2 16 16l0 48 48 0 0-48c0-35.3-28.7-64-64-64L64 0C28.7 0 0 28.7 0 64L0 384c0 35.3 28.7 64 64 64l112 0 0-48-112 0c-8.8 0-16-7.2-16-16L48 64c0-8.8 7.2-16 16-16zm176 72c0-13.3-10.7-24-24-24L104 96c-13.3 0-24 10.7-24 24s10.7 24 24 24l105.6 0c8.8-8.6 19-15.8 30.2-21.1 .1-.9 .2-1.9 .2-2.9zM448 464l-160 0c-8.8 0-16-7.2-16-16l0-224c0-8.8 7.2-16 16-16l101.5 0c4.2 0 8.3 1.7 11.3 4.7l58.5 58.5c3 3 4.7 7.1 4.7 11.3L464 448c0 8.8-7.2 16-16 16zM224 224l0 224c0 35.3 28.7 64 64 64l160 0c35.3 0 64-28.7 64-64l0-165.5c0-17-6.7-33.3-18.7-45.3l-58.5-58.5c-12-12-28.3-18.7-45.3-18.7L288 160c-35.3 0-64 28.7-64 64z"/></svg>
					</button>
					<button
						class="view-toggle-btn"
						class:active={appState.viewOnlyMode}
						title={appState.viewOnlyMode ? t('editMode') : t('viewOnly')}
						onclick={() => { appState.toggleViewOnlyMode(); void persistUiSettings(); }}
					>
						{#if appState.viewOnlyMode}
							<svg viewBox="0 0 16 16" fill="currentColor" width="14" height="14">
								<path d="M8 2c1.981 0 3.671.992 4.933 2.078 1.27 1.091 2.187 2.345 2.637 3.023a1.62 1.62 0 010 1.798c-.45.678-1.367 1.932-2.637 3.023C11.67 13.008 9.981 14 8 14c-1.981 0-3.671-.992-4.933-2.078C1.797 10.831.88 9.577.43 8.9a1.62 1.62 0 010-1.798c.45-.678 1.367-1.932 2.637-3.023C4.33 2.992 6.019 2 8 2zM1.679 7.932a.12.12 0 000 .136c.411.622 1.241 1.75 2.366 2.717C5.176 11.758 6.527 12.5 8 12.5c1.473 0 2.825-.742 3.955-1.715 1.124-.967 1.954-2.096 2.366-2.717a.12.12 0 000-.136c-.412-.621-1.242-1.75-2.366-2.717C10.824 4.242 9.473 3.5 8 3.5c-1.473 0-2.825.742-3.955 1.715-1.124.967-1.954 2.096-2.366 2.717zM8 10a2 2 0 110-4 2 2 0 010 4z"/>
							</svg>
						{:else}
							<svg viewBox="0 0 16 16" fill="currentColor" width="14" height="14">
								<path d="M11.013 1.427a1.75 1.75 0 012.474 0l1.086 1.086a1.75 1.75 0 010 2.474l-8.61 8.61c-.21.21-.47.364-.756.445l-3.251.93a.75.75 0 01-.927-.928l.929-3.25a1.75 1.75 0 01.445-.758l8.61-8.61zm1.414 1.06a.25.25 0 00-.354 0L3.46 11.1a.25.25 0 00-.064.108l-.457 1.6 1.6-.457a.25.25 0 00.108-.064l8.61-8.61a.25.25 0 000-.354l-1.086-1.086z"/>
							</svg>
						{/if}
					</button>
					{#if appState.viewOnlyMode}
						<span class="view-mode-badge">{t('viewOnly')}</span>
					{:else}
						<span class="view-mode-badge edit-mode">{t('editMode')}</span>
					{/if}
					<span class="file-name">{activeTab?.title || t('untitled')}</span>
					{#if activeTab?.dirty}
						<span class="unsaved-dot" title={t('unsavedChanges')}>●</span>
					{/if}
					{#if saving}
						<span class="saving">{t('saving')}</span>
					{:else if !appState.viewOnlyMode && !activeTab?.dirty}
						<span class="saved">✓</span>
					{/if}
					</div>
				</div>

			<TabBar
				tabs={tabs}
				activeId={activeTabId}
				onselect={activateTab}
				onclose={closeTab}
				onnew={newTab}
			/>
			<FindReplace
				bind:this={findRef}
				open={findOpen}
				onclose={() => (findOpen = false)}
				onfind={(q, opts) => {
					if (editorRef) editorRef.find(q, opts.caseSensitive, opts.backwards);
					// Without an editor (view-only mode) search the preview text.
					else (window as any).find?.(q, opts.caseSensitive, opts.backwards, true, false, true, false);
				}}
				onreplace={(q, rep, opts) => editorRef?.replace(q, rep, opts.caseSensitive, !!opts.all)}
			/>
			<div class="editor-preview-wrapper" class:narrow bind:clientWidth={panelAreaWidth}>
				<div class="editor-preview-container">
						{#if !appState.viewOnlyMode && !isMobile}
							<!-- Desktop: split view — editor and preview side by side -->
							<div class="editor-pane" style="flex: 0 0 {editorWidthPercent}%;" onpointerover={handleEditorPointerOver}>
								<Editor
									bind:this={editorRef}
									value={appState.buffer}
									docId={activeTabId}
									onchange={handleEditorChange}
									onscroll={handleEditorScroll}
								/>
							</div>
							<!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
							<div
								class="resize-handle resize-handle-editor"
								onmousedown={startEditorResize}
								onkeydown={(e) => handleResizeKey(e, 'editor')}
								role="separator"
								tabindex="0"
								aria-orientation="vertical"
								aria-label={t('resizePane')}
								aria-valuenow={Math.round(editorWidthPercent)}
							></div>
							<div class="preview-pane" onpointerover={handlePreviewPointerOver}>
								<Preview
									baseFilePath={activeTab?.path || ''}
									ontoc={(toc) => (tocItems = toc)}
									bind:this={previewRef}
									content={appState.buffer}
									onscroll={(e) => { handlePreviewScroll(e); scheduleActiveHeading(); }}
									ondimensionschange={syncSectionDimensions}
								/>
							</div>
						{:else if isMobile}
							<!-- Mobile: Show either editor or preview based on view mode -->
							{#if appState.viewOnlyMode}
								<div class="preview-pane full-width" onpointerover={handlePreviewPointerOver}>
									<Preview
										baseFilePath={activeTab?.path || ''}
										ontoc={(toc) => (tocItems = toc)}
										bind:this={previewRef}
										content={appState.buffer}
										onscroll={(e) => { handlePreviewScroll(e); scheduleActiveHeading(); }}
										ondimensionschange={syncSectionDimensions}
									/>
								</div>
							{:else}
								<div class="editor-pane full-width" onpointerover={handleEditorPointerOver}>
									<Editor
										bind:this={editorRef}
										value={appState.buffer}
										docId={activeTabId}
										onchange={handleEditorChange}
										onscroll={handleEditorScroll}
										ondimensionschange={syncSectionDimensions}
									/>
								</div>
							{/if}
						{:else}
							<!-- Desktop: Always show preview (viewOnlyMode && !isMobile) -->
							<div class="preview-pane" class:full-width={appState.viewOnlyMode} onpointerover={handlePreviewPointerOver}>
								<Preview
									baseFilePath={activeTab?.path || ''}
									ontoc={(toc) => (tocItems = toc)}
									bind:this={previewRef}
									content={appState.buffer}
									onscroll={(e) => { handlePreviewScroll(e); scheduleActiveHeading(); }}
									ondimensionschange={syncSectionDimensions}
								/>
							</div>
						{/if}
				</div>

				<!-- Table of Contents Panel (Right side) -->
				{#if tocVisible}
					<aside class="toc-panel" style="width: {tocWidth}px;">
						<!-- svelte-ignore a11y_no_noninteractive_element_interactions, a11y_no_noninteractive_tabindex -->
						<div
							class="toc-resize-handle"
							onmousedown={startTOCResize}
							onkeydown={(e) => handleResizeKey(e, 'toc')}
							role="separator"
							tabindex="0"
							aria-orientation="vertical"
							aria-label={t('resizePane')}
							aria-valuenow={Math.round(tocWidth)}
						></div>
						<div class="toc-header">
							<span>{t('tableOfContents')}</span>
							<button
								class="toc-close"
								onclick={toggleTOC}
								aria-label={t('closeTableOfContents')}
							>
								<svg viewBox="0 0 16 16" fill="currentColor" width="14" height="14">
									<path d="M3.72 3.72a.75.75 0 011.06 0L8 6.94l3.22-3.22a.75.75 0 111.06 1.06L9.06 8l3.22 3.22a.75.75 0 11-1.06 1.06L8 9.06l-3.22 3.22a.75.75 0 01-1.06-1.06L6.94 8 3.72 4.78a.75.75 0 010-1.06z"/>
								</svg>
							</button>
						</div>
						<nav class="toc-list">
							{#each tocItems as item (item.id)}
								<button
									class="toc-item toc-level-{item.level}"
									class:active={activeHeadingId === item.id}
									onclick={() => scrollToHeading(item.id)}
								>
									{item.text}
								</button>
							{/each}
						</nav>
					</aside>
				{/if}
				{#if settingsOpen}
					<SettingsPanel
						open={settingsOpen}
						bind:themeApp
						bind:themePreview
						bind:recentMax
						onclose={() => (settingsOpen = false)}
						onapply={async (v) => {
							themeApp = v.themeApp;
							themePreview = v.themePreview;
							setLocale(v.locale);
							applyThemes();
							await platform.saveSettings({
								themeApp: v.themeApp,
								themePreview: v.themePreview,
								locale: v.locale,
								recentFileMax: v.recentMax,
							});
						}}
					/>
				{/if}
				{#if recentOpen}
					<RecentPanel
						open={recentOpen}
						files={recentFiles}
						workspace={workspace}
						onclose={() => (recentOpen = false)}
						onclear={async () => { await platform.clearRecent(); recentFiles = []; }}
						onopen={async (path) => {
							try {
								const content = await platform.readFile(path);
								await openInTab(path, basename(path), content);
								recentOpen = false;
								await loadRecentList();
								await persistUiSettings();
							} catch (e) { await platform.showError(String(e)); }
						}}
					/>
				{/if}
			</div>
	</main>
</div>


<HelpPanel open={helpOpen} onclose={() => (helpOpen = false)} />

<style>
	:global(html, body) {
		margin: 0;
		padding: 0;
		height: 100%;
		width: 100%;
		font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, sans-serif;
		background: var(--bg, #0d1117);
		color: var(--fg, #e6edf3);
		overflow: hidden;
	}

	:global(*) {
		box-sizing: border-box;
		scroll-behavior: smooth;

	}

	/* GitHub dark scrollbar */
	:global(*::-webkit-scrollbar) {
		width: 12px;
		height: 12px;
	}

	:global(*::-webkit-scrollbar-track) {
		background: var(--bg, #0d1117);
	}

	:global(*::-webkit-scrollbar-thumb) {
		background: var(--border, #30363d);
		border-radius: 6px;
		border: 3px solid var(--bg, #0d1117);
	}

	:global(*::-webkit-scrollbar-thumb:hover) {
		background: var(--scrollbar-thumb-hover, #484f58);
	}

	.app {
		display: flex;
		height: 100%;
		width: 100%;
		overflow: hidden;
		position: absolute;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background: var(--bg, #0d1117);
		color: var(--fg, #e6edf3);
	}

	/* Sidebar wrapper for auto-hide */
	.sidebar-wrapper {
		height: 100%;
		display: flex;
		position: relative;
		flex-shrink: 0;
		transition: width 0.2s ease, transform 0.2s ease, opacity 0.2s ease;
		overflow: hidden;
	}

	/* When auto-hide is active and sidebar is hidden, collapse width to 0 */
	.sidebar-wrapper.auto-hidden {
		width: 0 !important;
		min-width: 0;
		transform: translateX(-100%);
		opacity: 0;
		pointer-events: none;
	}

	/* Legacy hidden class for mobile */
	.sidebar-wrapper.hidden {
		transform: translateX(-100%);
		opacity: 0;
		position: absolute;
		z-index: 100;
		height: 100%;
		pointer-events: none;
	}

	/* Disable transitions while resizing */
	.app.resizing .sidebar-wrapper,
	.app.resizing .editor-pane,
	.app.resizing .preview-pane {
		transition: none;
	}

	/* Resize handles */
	.resize-handle {
		cursor: col-resize;
		flex-shrink: 0;
		transition: background-color 0.15s;
		z-index: 10;
	}

	.resize-handle:hover,
	.resize-handle:active,
	.resize-handle:focus-visible {
		background: var(--accent, #58a6ff);
		outline: 1px solid var(--accent, #58a6ff);
	}

	.resize-handle-sidebar {
		position: absolute;
		right: 0;
		top: 0;
		bottom: 0;
		width: 6px;
	}

	.resize-handle-editor {
		position: relative;
		width: 2px;
		background: var(--border, #30363d);
	}

	/* The visible line is thin; the area that takes the mouse is 8px wide. */
	.resize-handle-editor::before {
		content: '';
		position: absolute;
		inset: 0 -3px;
	}

	/* Toolbar auto-hide */
	.toolbar-row.hidden {
		transform: translateY(-100%);
		opacity: 0;
		pointer-events: none;
		height: 0;
		min-height: 0;
		padding-top: 0;
		padding-bottom: 0;
		border-bottom: none;
		transition: transform 0.2s ease, opacity 0.2s ease, height 0.2s ease, padding 0.2s ease;
	}

	.main-content {
		flex: 1;
		display: flex;
		flex-direction: column;
		min-width: 0;
		overflow: visible;
	}

	.toolbar-row {
		display: flex;
		align-items: center;
		background: var(--bg-elevated, #161b22);
		border-bottom: 1px solid var(--border, #30363d);
		height: 41px;
		min-height: 41px;
		box-sizing: border-box;
		transition: transform 0.2s ease, opacity 0.2s ease;
		position: relative;
		z-index: 100;
		overflow: visible;
	}

	.status-area {
		display: flex;
		align-items: center;
		gap: 4px;
		padding: 0 12px 0 4px;
		font-size: 12px;
		flex-shrink: 0;
		margin-left: auto;
		position: relative;
		z-index: 10;
	}

	/* View toggle button */
	.view-toggle-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 28px;
		height: 28px;
		padding: 0;
		border: none;
		background: #1f6feb;
		color: #ffffff;
		cursor: pointer;
		border-radius: 4px;
		transition: background-color 0.15s, color 0.15s;
		-webkit-tap-highlight-color: transparent;
		touch-action: manipulation;
	}

	.view-toggle-btn:hover {
		background: var(--bg-hover, #21262d);
		color: var(--fg, #c9d1d9);
	}

	.view-toggle-btn.active {
		background: #238636;
		color: #ffffff;
	}

	/* Desktop/Mobile visibility helpers */
	.desktop-only {
		display: flex;
	}

	.mobile-only {
		display: none;
	}

	.view-mode-badge {
		background: #1f6feb;
		color: #ffffff;
		padding: 2px 8px;
		border-radius: 4px;
		font-size: 11px;
		font-weight: 500;
	}

	.view-mode-badge.edit-mode {
		background: #238636;
	}

	.file-name {
		color: var(--fg-muted, #8b949e);
		max-width: 200px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.unsaved-dot {
		color: var(--warning, #d29922);
		font-size: 14px;
	}

	.saving {
		color: var(--warning, #d29922);
	}

	/* The tab and the view button show the same; the tools need the space. */
	@media (max-width: 1400px) {
		.view-mode-badge,
		.file-name {
			display: none;
		}
	}

	.saved {
		color: #3fb950;
	}

	/* Editor/Preview wrapper with TOC */
	.editor-preview-wrapper {
		background-color: var(--bg, #0d1117);
		flex: 1;
		display: flex;
		overflow: hidden;
		position: relative;
	}

	.editor-preview-wrapper.narrow > :global(aside) {
		position: absolute;
		top: 0;
		right: 0;
		bottom: 0;
		z-index: 20;
		box-shadow: -8px 0 24px rgba(0, 0, 0, 0.3);
	}

	.editor-preview-container {
		flex: 1;
		display: flex;
		min-width: 0; /* Prevent flex item overflow */
	}

	.editor-pane {
		min-width: 200px;
		overflow: hidden;
		border-right: none;
		flex-shrink: 0; /* Prevent editor from shrinking below min-width */
	}

	.editor-pane.full-width {
		flex: 1;
		min-width: 0;
	}

	.preview-pane {
		flex: 1;
		min-width: 200px;
		overflow: hidden;
		display: flex;
		flex-direction: column;
	}

	.preview-pane.full-width {
		flex: 0 1 900px; /* Don't grow beyond 900px, shrink if needed */
		max-width: 900px;
		width: 100%;
	}

	/* View-only mode: center the preview pane */
	.editor-preview-container:has(.preview-pane.full-width) {
		justify-content: center;
	}

	/* Table of Contents Panel (Right side) */
	.toc-panel {
		min-width: 150px;
		max-width: 400px;
		background: var(--bg-elevated, #161b22);
		border-left: 1px solid var(--border, #30363d);
		display: flex;
		flex-direction: column;
		overflow: hidden;
		flex-shrink: 0;
		position: relative;
	}

	.toc-resize-handle {
		position: absolute;
		left: 0;
		top: 0;
		bottom: 0;
		width: 6px;
		cursor: col-resize;
		background: transparent;
		transition: background-color 0.15s;
		z-index: 10;
	}

	.toc-resize-handle:hover,
	.toc-resize-handle:focus-visible {
		background: var(--accent, #58a6ff);
	}

	.toc-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 12px;
		font-size: 12px;
		font-weight: 600;
		color: var(--fg-muted, #8b949e);
		border-bottom: 1px solid var(--border, #30363d);
		text-transform: uppercase;
		letter-spacing: 0.5px;
	}

	.toc-close {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 24px;
		height: 24px;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--fg-muted, #8b949e);
		cursor: pointer;
		border-radius: 4px;
		transition: background-color 0.15s, color 0.15s;
	}

	.toc-close:hover {
		background: var(--bg-hover, #21262d);
		color: var(--fg, #c9d1d9);
	}

	.toc-list {
		flex: 1;
		overflow-y: auto;
		padding: 8px 0;
	}

	.toc-item {
		display: block;
		width: 100%;
		padding: 6px 12px;
		border: none;
		background: transparent;
		color: var(--fg, #c9d1d9);
		font-size: 13px;
		text-align: left;
		cursor: pointer;
		transition: background-color 0.15s, color 0.15s;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.toc-item:hover {
		background: var(--bg-hover, #21262d);
		color: var(--accent, #58a6ff);
	}

	.toc-item.active {
		background: var(--accent-soft, #1f6feb22);
		color: var(--accent, #58a6ff);
		border-left: 2px solid var(--accent, #58a6ff);
	}

	.toc-level-1 { padding-left: 12px; font-weight: 600; }
	.toc-level-2 { padding-left: 24px; }
	.toc-level-3 { padding-left: 36px; font-size: 12px; }
	.toc-level-4 { padding-left: 48px; font-size: 12px; color: var(--fg-muted, #8b949e); }
	.toc-level-5 { padding-left: 60px; font-size: 11px; color: var(--fg-muted, #8b949e); }
	.toc-level-6 { padding-left: 72px; font-size: 11px; color: var(--fg-muted, #8b949e); }

	.toc-level-1.active { padding-left: 10px; }
	.toc-level-2.active { padding-left: 22px; }
	.toc-level-3.active { padding-left: 34px; }
	.toc-level-4.active { padding-left: 46px; }
	.toc-level-5.active { padding-left: 58px; }
	.toc-level-6.active { padding-left: 70px; }

	/* TOC button in status area */
	.toc-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 28px;
		height: 28px;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--fg-muted, #8b949e);
		cursor: pointer;
		border-radius: 4px;
		transition: background-color 0.15s, color 0.15s;
	}

	.toc-btn:hover:not(:disabled) {
		background: var(--bg-hover, #21262d);
		color: var(--fg, #c9d1d9);
	}

	.toc-btn.active {
		background: var(--bg-hover, #21262d);
		color: var(--accent, #58a6ff);
	}

	.toc-btn:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	/* Mobile styles */
	.mobile-overlay {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		bottom: 0;
		background: rgba(0, 0, 0, 0.5);
		z-index: 1000;
	}

	.mobile-sidebar {
		position: fixed !important;
		top: 0;
		left: 0;
		bottom: 0;
		width: 280px !important;
		z-index: 1001;
		transform: translateX(0) !important;
		opacity: 1 !important;
	}

	.mobile-sidebar.hidden {
		transform: translateX(-100%) !important;
	}

	.mobile-menu-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 32px;
		height: 32px;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--fg, #c9d1d9);
		cursor: pointer;
		border-radius: 6px;
		margin-right: 8px;
		flex-shrink: 0;
	}

	.mobile-menu-btn:hover {
		background: var(--bg-hover, #21262d);
	}

	/* Sidebar toggle button */
	.sidebar-toggle-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 32px;
		height: 32px;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--fg-muted, #8b949e);
		cursor: pointer;
		border-radius: 6px;
		margin-left: 8px;
		flex-shrink: 0;
		transition: background-color 0.15s, color 0.15s;
		position: relative;
		z-index: 10;
		-webkit-tap-highlight-color: transparent;
		touch-action: manipulation;
	}

	.sidebar-toggle-btn:hover {
		background: var(--bg-hover, #21262d);
		color: var(--fg, #c9d1d9);
	}

	.sidebar-toggle-btn:active {
		background: var(--border, #30363d);
	}

	.sidebar-collapsed .sidebar-toggle-btn {
		color: var(--accent, #58a6ff);
	}

	/* Responsive breakpoints */
	@media (max-width: 768px) {
		.sidebar-wrapper:not(.mobile-sidebar) {
			display: none;
		}

		.toc-panel {
			position: fixed;
			top: 41px;
			right: 0;
			bottom: 0;
			width: 280px !important;
			max-width: 80vw;
			z-index: 50;
			box-shadow: -2px 0 10px rgba(0, 0, 0, 0.3);
		}

		.toc-resize-handle {
			display: none;
		}

		.status-area {
			padding: 0 6px;
			gap: 4px;
		}

		.file-name {
			max-width: 100px;
		}

		.preview-pane.full-width,
		.editor-pane.full-width {
			max-width: 100%;
			padding: 0;
		}

		.sidebar-toggle-btn {
			width: 32px;
			height: 32px;
			margin-left: 4px;
		}

		/* Show view toggle, hide reset on mobile */
		.desktop-only {
			display: none !important;
		}

		.mobile-only {
			display: flex !important;
		}

		.toc-btn {
			width: 28px;
			height: 28px;
		}
	}

	@media (max-width: 600px) {
		.file-name {
			max-width: 60px;
		}

		.status-area {
			gap: 2px;
			padding: 0 4px;
		}

		.toc-btn,
		.view-toggle-btn {
			width: 26px;
			height: 26px;
		}

		.sidebar-toggle-btn {
			width: 30px;
			height: 30px;
			margin-left: 2px;
		}
	}

	@media (max-width: 480px) {
		.file-name {
			display: none;
		}

		.view-mode-badge {
			display: none;
		}

		.sidebar-toggle-btn {
			margin-left: 2px;
		}

		.status-area {
			padding: 0 4px;
		}
	}

	.empty-state {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		background: var(--bg, #0d1117);
	}

	.empty-content {
		text-align: center;
	}

	.empty-icon {
		color: var(--border, #30363d);
		margin-bottom: 16px;
	}

	.empty-content h2 {
		font-size: 24px;
		font-weight: 400;
		margin-bottom: 8px;
		color: var(--fg, #c9d1d9);
	}

	.empty-content p {
		color: var(--fg-muted, #8b949e);
		margin: 8px 0;
	}

	.empty-content .hint {
		font-size: 12px;
		margin-top: 16px;
	}

	.empty-actions {
		display: flex;
		gap: 12px;
		justify-content: center;
		margin-top: 24px;
	}

	.empty-btn {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 10px 20px;
		border-radius: 6px;
		font-size: 14px;
		font-weight: 500;
		cursor: pointer;
		transition: all 0.15s;
		border: 1px solid transparent;
	}

	.empty-btn.primary {
		background: #238636;
		color: #ffffff;
		border-color: #238636;
	}

	.empty-btn.primary:hover {
		background: #2ea043;
		border-color: #2ea043;
	}

	.empty-btn.secondary {
		background: var(--bg-hover, #21262d);
		color: var(--fg, #c9d1d9);
		border-color: var(--border, #30363d);
	}

	.empty-btn.secondary:hover {
		background: var(--border, #30363d);
		border-color: var(--accent, #58a6ff);
		color: var(--accent, #58a6ff);
	}
</style>
