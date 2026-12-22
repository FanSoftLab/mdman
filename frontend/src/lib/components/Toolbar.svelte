<script lang="ts">
	import type Editor from './Editor.svelte';
	import { appState } from '../appState.svelte';
	import { t } from '../i18n/index.svelte';

	interface Props {
		editor?: Editor;
		onPrint?: () => void;
		onResetLayout?: () => void;
	}

	let { editor, onPrint, onResetLayout }: Props = $props();

	interface Tool {
		label: string;
		run: () => void;
		/** SVG path data; tools without an icon show `text`. */
		icon?: string;
		text?: string;
		/** Starts a new group, after a divider. */
		group?: boolean;
	}

	const tools: Tool[] = [
		{ label: 'boldShortcut', run: () => editor?.toggleBold(), icon: 'M15.6 10.79c.97-.67 1.65-1.77 1.65-2.79 0-2.26-1.75-4-4-4H7v14h7.04c2.09 0 3.71-1.7 3.71-3.79 0-1.52-.86-2.82-2.15-3.42zM10 6.5h3c.83 0 1.5.67 1.5 1.5s-.67 1.5-1.5 1.5h-3v-3zm3.5 9H10v-3h3.5c.83 0 1.5.67 1.5 1.5s-.67 1.5-1.5 1.5z' },
		{ label: 'italicShortcut', run: () => editor?.toggleItalic(), icon: 'M10 4v3h2.21l-3.42 8H6v3h8v-3h-2.21l3.42-8H18V4z' },
		{ label: 'strikethrough', run: () => editor?.wrapSelection('~~', '~~'), icon: 'M10 19h4v-3h-4v3zM5 4v3h5v3h4V7h5V4H5zM3 14h18v-2H3v2z' },
		{ label: 'inlineCode', run: () => editor?.toggleCode(), icon: 'M9.4 16.6L4.8 12l4.6-4.6L8 6l-6 6 6 6 1.4-1.4zm5.2 0l4.6-4.6-4.6-4.6L16 6l6 6-6 6-1.4-1.4z' },
		{ label: 'heading1', run: () => editor?.insertHeading(1), text: 'H1', group: true },
		{ label: 'heading2', run: () => editor?.insertHeading(2), text: 'H2' },
		{ label: 'heading3', run: () => editor?.insertHeading(3), text: 'H3' },
		{ label: 'bulletList', run: () => insert('\n- Item 1\n- Item 2\n- Item 3\n'), group: true, icon: 'M4 10.5c-.83 0-1.5.67-1.5 1.5s.67 1.5 1.5 1.5 1.5-.67 1.5-1.5-.67-1.5-1.5-1.5zm0-6c-.83 0-1.5.67-1.5 1.5S3.17 7.5 4 7.5 5.5 6.83 5.5 6 4.83 4.5 4 4.5zm0 12c-.83 0-1.5.68-1.5 1.5s.68 1.5 1.5 1.5 1.5-.68 1.5-1.5-.67-1.5-1.5-1.5zM7 19h14v-2H7v2zm0-6h14v-2H7v2zm0-8v2h14V5H7z' },
		{ label: 'numberedList', run: () => insert('\n1. Item 1\n2. Item 2\n3. Item 3\n'), icon: 'M2 17h2v.5H3v1h1v.5H2v1h3v-4H2v1zm1-9h1V4H2v1h1v3zm-1 3h1.8L2 13.1v.9h3v-1H3.2L5 10.9V10H2v1zm5-6v2h14V5H7zm0 14h14v-2H7v2zm0-6h14v-2H7v2z' },
		{ label: 'taskList', run: () => insert('\n- [ ] Task 1\n- [ ] Task 2\n- [x] Completed task\n'), icon: 'M22 7h-9v2h9V7zm0 8h-9v2h9v-2zM5.54 11 2 7.46l1.41-1.41 2.12 2.12 4.24-4.24 1.41 1.41L5.54 11zm0 8L2 15.46l1.41-1.41 2.12 2.12 4.24-4.24 1.41 1.41L5.54 19z' },
		{ label: 'insertLink', run: () => editor?.insertLink(), group: true, icon: 'M3.9 12c0-1.71 1.39-3.1 3.1-3.1h4V7H7c-2.76 0-5 2.24-5 5s2.24 5 5 5h4v-1.9H7c-1.71 0-3.1-1.39-3.1-3.1zM8 13h8v-2H8v2zm9-6h-4v1.9h4c1.71 0 3.1 1.39 3.1 3.1s-1.39 3.1-3.1 3.1h-4V17h4c2.76 0 5-2.24 5-5s-2.24-5-5-5z' },
		{ label: 'insertImage', run: () => editor?.insertImage(), icon: 'M21 19V5c0-1.1-.9-2-2-2H5c-1.1 0-2 .9-2 2v14c0 1.1.9 2 2 2h14c1.1 0 2-.9 2-2zM8.5 13.5l2.5 3.01L14.5 12l4.5 6H5l3.5-4.5z' },
		{ label: 'codeBlock', run: () => editor?.insertCodeBlock(), icon: 'M4 7v2c0 .55-.45 1-1 1H2v4h1c.55 0 1 .45 1 1v2c0 1.65 1.35 3 3 3h3v-2H7c-.55 0-1-.45-1-1v-2c0-1.3-.84-2.42-2-2.83v-.34C5.16 11.42 6 10.3 6 9V7c0-.55.45-1 1-1h3V4H7C5.35 4 4 5.35 4 7zm17 3c-.55 0-1-.45-1-1V7c0-1.65-1.35-3-3-3h-3v2h3c.55 0 1 .45 1 1v2c0 1.3.84 2.42 2 2.83v.34c-1.16.41-2 1.52-2 2.83v2c0 .55-.45 1-1 1h-3v2h3c1.65 0 3-1.35 3-3v-2c0-.55.45-1 1-1h1v-4h-1z' },
		{ label: 'insertTable', run: () => insert('\n| Header 1 | Header 2 | Header 3 |\n|----------|----------|----------|\n| Cell 1   | Cell 2   | Cell 3   |\n| Cell 4   | Cell 5   | Cell 6   |\n'), icon: 'M10 10.02h5V21h-5zM17 21h3c1.1 0 2-.9 2-2v-9h-5v11zm3-18H5c-1.1 0-2 .9-2 2v3h19V5c0-1.1-.9-2-2-2zM3 19c0 1.1.9 2 2 2h3V10.02H3V19z' },
		{ label: 'blockquote', run: () => insert('\n> '), icon: 'M6 17h3l2-4V7H5v6h3zm8 0h3l2-4V7h-6v6h3z' },
		{ label: 'horizontalRule', run: () => insert('\n---\n'), icon: 'M19 13H5v-2h14v2z' },
		{ label: 'inlineMath', run: () => editor?.wrapSelection('$', '$'), text: '∑', group: true },
		{ label: 'mathBlock', run: () => insert('\n$$\n\\int_{a}^{b} f(x) \\, dx\n$$\n'), text: '∫' },
	];

	const diagrams = [
		{ label: 'basicDiagram', icon: 'M13 22h8v-7h-3v-4h-5V9h3V2H8v7h3v2H6v4H3v7h8v-7H8v-2h8v2h-3z', code: 'graph TD\n    A[Start] --> B[Process]\n    B --> C[End]' },
		{ label: 'flowchart', icon: 'M14 9v2h-3V9H8.5V7H11V1H4v6h2.5v2H4v6h2.5v2H4v6h7v-6H8.5v-2H11v-2h3v2h7V9h-7z', code: 'flowchart LR\n    A[Start] --> B{Decision}\n    B -->|Yes| C[Do something]\n    B -->|No| D[Do something else]\n    C --> E[End]\n    D --> E' },
		{ label: 'sequenceDiagram', icon: 'm18 12 4-4-4-4v3H3v2h15zM6 12l-4 4 4 4v-3h15v-2H6z', code: 'sequenceDiagram\n    Alice->>Bob: Hello Bob\n    Bob-->>Alice: Hi Alice' },
		{ label: 'pieChart', icon: 'M11 2v20c-5.07-.5-9-4.79-9-10s3.93-9.5 9-10zm2.03 0v8.99H22c-.47-4.74-4.24-8.52-8.97-8.99zm0 11.01V22c4.74-.47 8.5-4.25 8.97-8.99h-8.97z', code: 'pie title Distribution\n    "Category A" : 40\n    "Category B" : 35\n    "Category C" : 25' },
	];

	function insert(text: string) {
		editor?.insertText(text);
	}

	// Widths in px, equal to the CSS below: button and gap, divider, diagram
	// button, and the bar's padding with the "more" button.
	const TOOL = 30;
	const DIVIDER = 19;
	const DIAGRAMS = 42;
	const FIXED = 24 + 30;

	let barWidth = $state(0);

	/** How many tools fit in the bar; the others go to the "more" menu. */
	const visibleCount = $derived.by(() => {
		let left = barWidth - FIXED;
		for (let i = 0; i < tools.length; i++) {
			left -= TOOL + (tools[i].group ? DIVIDER : 0);
			if (left < 0) return i;
		}
		return left >= DIVIDER + DIAGRAMS ? tools.length + 1 : tools.length;
	});
	const visibleTools = $derived(tools.slice(0, visibleCount));
	const hiddenTools = $derived(tools.slice(visibleCount));
	const showDiagramButton = $derived(visibleCount > tools.length);

	let openMenu = $state<'diagrams' | 'more' | null>(null);
	let menuPos = $state({ top: 0, right: 0 });
	let menuButton: HTMLElement | null = null;

	function toggleMenu(event: MouseEvent, menu: 'diagrams' | 'more') {
		event.stopPropagation();
		menuButton = event.currentTarget as HTMLElement;
		const rect = menuButton.getBoundingClientRect();
		menuPos = { top: rect.bottom + 4, right: Math.min(window.innerWidth - rect.right, window.innerWidth - 260) };
		openMenu = openMenu === menu ? null : menu;
	}

	function closeMenus() {
		openMenu = null;
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key !== 'Escape' || !openMenu) return;
		event.preventDefault();
		event.stopPropagation();
		closeMenus();
		menuButton?.focus();
	}
</script>

<svelte:window onclick={closeMenus} onresize={closeMenus} />

{#snippet svgIcon(path: string)}
	<svg viewBox="0 0 24 24" fill="currentColor" width="16" height="16" aria-hidden="true"><path d={path} /></svg>
{/snippet}

{#snippet toolIcon(tool: Tool)}
	{#if tool.icon}
		{@render svgIcon(tool.icon)}
	{:else}
		<span class="text-btn" class:symbol={tool.text?.length === 1}>{tool.text}</span>
	{/if}
{/snippet}

{#snippet diagramItems()}
	{#each diagrams as diagram}
		<button class="dropdown-item" disabled={appState.viewOnlyMode} onclick={() => insert(`\n\`\`\`mermaid\n${diagram.code}\n\`\`\`\n`)}>
			<span class="dropdown-icon">{@render svgIcon(diagram.icon)}</span>
			{t(diagram.label)}
		</button>
	{/each}
{/snippet}

{#snippet toggleItem(label: string, checked: boolean, toggle: () => void)}
	<button class="dropdown-item" aria-pressed={checked} onclick={toggle}>
		<span class="dropdown-icon check-mark">{checked ? '✓' : ''}</span>
		{t(label)}
	</button>
{/snippet}

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="toolbar" bind:clientWidth={barWidth} onkeydown={handleKeydown}>
	{#each visibleTools as tool (tool.label)}
		{#if tool.group}<div class="toolbar-divider"></div>{/if}
		<button class="toolbar-btn" title={t(tool.label)} aria-label={t(tool.label)} onclick={tool.run} disabled={appState.viewOnlyMode}>
			{@render toolIcon(tool)}
		</button>
	{/each}

	{#if showDiagramButton}
		<div class="toolbar-divider"></div>
		<button
			class="toolbar-btn dropdown-btn"
			title={t('insertDiagram')}
			aria-label={t('insertDiagram')}
			aria-expanded={openMenu === 'diagrams'}
			onclick={(e) => toggleMenu(e, 'diagrams')}
			disabled={appState.viewOnlyMode}
		>
			{@render svgIcon('M22 11V3h-7v3H9V3H2v8h7V8h2v10h4v3h7v-8h-7v3h-2V8h2v3z')}
			<svg viewBox="0 0 24 24" fill="currentColor" width="10" height="10" class="dropdown-arrow" aria-hidden="true">
				<path d="M7 10l5 5 5-5z"/>
			</svg>
		</button>
	{/if}

	<button
		class="toolbar-btn"
		title={t('moreOptions')}
		aria-label={t('moreOptions')}
		aria-expanded={openMenu === 'more'}
		onclick={(e) => toggleMenu(e, 'more')}
	>
		<svg viewBox="0 0 24 24" fill="currentColor" width="16" height="16" aria-hidden="true">
			<path d="M12 8c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm0 2c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2zm0 6c-1.1 0-2 .9-2 2s.9 2 2 2 2-.9 2-2-.9-2-2-2z"/>
		</svg>
	</button>

	{#if openMenu}
		<div class="dropdown-menu" style="top: {menuPos.top}px; right: {menuPos.right}px; max-height: calc(100% - {menuPos.top + 12}px);">
			{#if openMenu === 'diagrams'}
				{@render diagramItems()}
			{:else}
				{#each hiddenTools as tool (tool.label)}
					<button class="dropdown-item" onclick={tool.run} disabled={appState.viewOnlyMode}>
						<span class="dropdown-icon">{@render toolIcon(tool)}</span>
						{t(tool.label)}
					</button>
				{/each}
				{#if !showDiagramButton}
					{@render diagramItems()}
					<div class="dropdown-divider"></div>
				{/if}
				<button class="dropdown-item" onclick={() => onPrint?.()}>
					<span class="dropdown-icon">
						{@render svgIcon('M19 8H5c-1.66 0-3 1.34-3 3v6h4v4h12v-4h4v-6c0-1.66-1.34-3-3-3zm-3 11H8v-5h8v5zm3-7c-.55 0-1-.45-1-1s.45-1 1-1 1 .45 1 1-.45 1-1 1zm-1-9H6v4h12V3z')}
					</span>
					{t('print')}
				</button>
				<div class="dropdown-divider"></div>
				{@render toggleItem('autoHideUI', appState.autoHideUI, () => appState.toggleAutoHideUI())}
				{@render toggleItem('wordWrap', appState.wordWrap, () => appState.toggleWordWrap())}
				{@render toggleItem('syncScroll', appState.syncScrollEnabled, () => appState.toggleSyncScroll())}
				<button class="dropdown-item" onclick={() => onResetLayout?.()}>
					<span class="dropdown-icon">
						{@render svgIcon('M12 5V2L8 6l4 4V7c3.31 0 6 2.69 6 6 0 2.97-2.17 5.43-5 5.91v2.02c3.95-.49 7-3.85 7-7.93 0-4.42-3.58-8-8-8zm-6 8c0-1.65.67-3.15 1.76-4.24L6.34 7.34A8.014 8.014 0 0 0 4 13c0 4.08 3.05 7.44 7 7.93v-2.02c-2.83-.48-5-2.94-5-5.91z')}
					</span>
					{t('resetLayout')}
				</button>
			{/if}
		</div>
	{/if}
</div>

<style>
	.toolbar {
		display: flex;
		align-items: center;
		gap: 2px;
		padding: 6px 12px;
		height: 100%;
		background: var(--bg-elevated, #161b22);
		flex: 1;
		min-width: 0;
		overflow: hidden;
	}

	.toolbar-divider {
		width: 1px;
		height: 20px;
		background: var(--border, #30363d);
		margin: 0 8px;
		flex-shrink: 0;
	}

	.toolbar-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 28px;
		height: 28px;
		padding: 0;
		border: none;
		background: transparent;
		color: var(--fg-muted, #c9d1d9);
		cursor: pointer;
		border-radius: 6px;
		flex-shrink: 0;
		transition: background-color 0.1s;
	}

	.toolbar-btn:hover:not(:disabled) {
		background: var(--bg-hover, #21262d);
		color: var(--fg, #c9d1d9);
	}

	.toolbar-btn:active:not(:disabled) {
		background: var(--border, #30363d);
	}

	.toolbar-btn:disabled,
	.dropdown-item:disabled {
		opacity: 0.4;
		cursor: not-allowed;
	}

	.text-btn {
		font-size: 11px;
		font-weight: 600;
	}

	.symbol {
		font-size: 15px;
		line-height: 16px;
	}

	.dropdown-btn {
		width: 40px;
		gap: 2px;
	}

	.dropdown-arrow {
		opacity: 0.7;
	}

	.dropdown-menu {
		position: fixed;
		overflow-y: auto;
		background: var(--bg-elevated, #161b22);
		border: 1px solid var(--border, #30363d);
		border-radius: 6px;
		padding: 4px 0;
		min-width: 220px;
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.4);
		z-index: 1000;
	}

	.dropdown-item {
		display: flex;
		align-items: center;
		gap: 8px;
		width: 100%;
		padding: 7px 12px;
		border: none;
		background: transparent;
		color: var(--fg, #c9d1d9);
		font-size: 13px;
		font-family: inherit;
		text-align: left;
		cursor: pointer;
	}

	.dropdown-item:hover:not(:disabled) {
		background: var(--bg-hover, #21262d);
	}

	.dropdown-item:focus-visible {
		outline-offset: -2px;
	}

	.dropdown-divider {
		height: 1px;
		background: var(--border, #30363d);
		margin: 4px 0;
	}

	.dropdown-icon {
		display: flex;
		justify-content: center;
		width: 20px;
		flex-shrink: 0;
		color: var(--fg-muted, #8b949e);
	}

	.check-mark {
		color: var(--accent, #58a6ff);
	}
</style>
