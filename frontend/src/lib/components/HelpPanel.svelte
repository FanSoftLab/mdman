<script lang="ts">
  import { t } from '../i18n/index.svelte';
  import { showError } from '../platform';

  interface Props { open?: boolean; onclose?: () => void; }
  let { open = false, onclose }: Props = $props();

  type Section = 'overview' | 'shortcuts' | 'about' | 'licenses';
  let section = $state<Section>('overview');
  let searchQuery = $state('');
  let dialog: HTMLDialogElement;

  // A modal dialog keeps the focus inside, closes on Esc and returns the focus.
  $effect(() => {
    if (open && !dialog.open) dialog.showModal();
    else if (!open && dialog.open) dialog.close();
  });

  // Main components inside the app; third-party-licenses.txt has all of them.
  const licenses = [
    { name: 'SvelteMark', version: 'upstream', description: 'Local Markdown editor that mdman is a port of', license: 'MIT', url: 'https://github.com/MasFana/sveltemark' },
    { name: 'Wails', version: '2.x', description: 'Desktop apps with Go and web technologies', license: 'MIT', url: 'https://github.com/wailsapp/wails' },
    { name: 'Svelte', version: '5.x', description: 'UI framework', license: 'MIT', url: 'https://github.com/sveltejs/svelte' },
    { name: 'CodeMirror', version: '6.x', description: 'Code editor for the browser', license: 'MIT', url: 'https://github.com/codemirror/dev' },
    { name: 'Mermaid', version: '11.x', description: 'Diagrams from text', license: 'MIT', url: 'https://github.com/mermaid-js/mermaid' },
    { name: 'KaTeX', version: '0.16.x', description: 'Math typesetting', license: 'MIT', url: 'https://github.com/KaTeX/KaTeX' },
    { name: 'highlight.js', version: '11.x', description: 'Syntax highlighting for code blocks', license: 'BSD-3-Clause', url: 'https://github.com/highlightjs/highlight.js' },
    { name: 'DOMPurify', version: '3.x', description: 'HTML sanitizer', license: 'MPL-2.0 OR Apache-2.0', url: 'https://github.com/cure53/DOMPurify' },
    { name: 'Dexie.js', version: '4.x', description: 'IndexedDB wrapper', license: 'Apache-2.0', url: 'https://github.com/dexie/Dexie.js' },
    { name: 'github-markdown-css', version: '5.x', description: 'GitHub Markdown styles', license: 'MIT', url: 'https://github.com/sindresorhus/github-markdown-css' },
    { name: 'github-slugger', version: '2.x', description: 'Heading ids', license: 'ISC', url: 'https://github.com/Flet/github-slugger' },
    { name: 'unified', version: '11.x', description: 'Markdown pipeline', license: 'MIT', url: 'https://github.com/unifiedjs/unified' },
    { name: 'remark', version: '11.x', description: 'Markdown parser (remark-parse)', license: 'MIT', url: 'https://github.com/remarkjs/remark' },
    { name: 'remark-rehype', version: '11.x', description: 'Markdown to HTML transformation', license: 'MIT', url: 'https://github.com/remarkjs/remark-rehype' },
    { name: 'remark-gfm', version: '4.x', description: 'GitHub Flavored Markdown support', license: 'MIT', url: 'https://github.com/remarkjs/remark-gfm' },
    { name: 'remark-math, rehype-katex', version: '6.x, 7.x', description: 'Math support', license: 'MIT', url: 'https://github.com/remarkjs/remark-math' },
    { name: 'rehype', version: '10.x', description: 'HTML output (rehype-stringify)', license: 'MIT', url: 'https://github.com/rehypejs/rehype' },
    { name: 'rehype-highlight', version: '7.x', description: 'Syntax highlighting in the pipeline', license: 'MIT', url: 'https://github.com/rehypejs/rehype-highlight' },
    { name: 'unist-util-visit', version: '5.x', description: 'Syntax tree traversal', license: 'MIT', url: 'https://github.com/syntax-tree/unist-util-visit' },
    { name: 'Octicons', version: '', description: 'Icons', license: 'MIT', url: 'https://github.com/primer/octicons' },
    { name: 'Material Icons', version: '', description: 'Icons', license: 'Apache-2.0', url: 'https://github.com/google/material-design-icons' },
    { name: 'Feather', version: '', description: 'Icons', license: 'MIT', url: 'https://github.com/feathericons/feather' },
    { name: 'Font Awesome Free', version: '7.x', description: 'Icons', license: 'CC BY 4.0', url: 'https://github.com/FortAwesome/Font-Awesome' },
  ];

  let licenseTexts = $state('');
  let showTexts = $state(false);

  async function toggleTexts() {
    showTexts = !showTexts;
    if (!showTexts || licenseTexts) return;
    try {
      const res = await fetch('./third-party-licenses.txt');
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      licenseTexts = await res.text();
    } catch (err) {
      showTexts = false;
      await showError(`${t('helpLicenseTexts')}: ${err}`);
    }
  }

  const sections: { id: Section; labelKey: string }[] = [
    { id: 'overview', labelKey: 'helpOverview' },
    { id: 'shortcuts', labelKey: 'helpShortcuts' },
    { id: 'about', labelKey: 'helpAbout' },
    { id: 'licenses', labelKey: 'helpLicenses' },
  ];

  function match(text: string): boolean {
    if (!searchQuery.trim()) return true;
    return text.toLowerCase().includes(searchQuery.toLowerCase());
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
<dialog class="help-dialog" bind:this={dialog} aria-label={t('helpTitle')} {onclose} onclick={(e) => { if (e.target === dialog) onclose?.(); }}>
  {#if open}
    <div class="help-layout">
      <header>
        <h2>{t('helpTitle')}</h2>
        <input class="search" type="search" placeholder={t('search')} bind:value={searchQuery} />
        <button class="icon-close" onclick={onclose} aria-label={t('close')}>✕</button>
      </header>
      <div class="help-body">
        <nav class="help-nav">
          {#each sections as s}
            <button class:active={section === s.id} onclick={() => (section = s.id)}>{t(s.labelKey)}</button>
          {/each}
        </nav>
        <div class="help-content">
          {#if section === 'overview'}
            <h3>{t('helpOverview')}</h3>
            {#if match(t('helpOverviewP1'))}<p>{t('helpOverviewP1')}</p>{/if}
            {#if match(t('helpOverviewP2'))}<p>{t('helpOverviewP2')}</p>{/if}
          {:else if section === 'shortcuts'}
            <h3>{t('helpShortcuts')}</h3>
            <table>
              <tbody>
                <tr><td><kbd>Ctrl</kbd>+<kbd>S</kbd></td><td>{t('shortcutSave')}</td></tr>
                <tr><td><kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>S</kbd></td><td>{t('saveAs')}</td></tr>
                <tr><td><kbd>Ctrl</kbd>+<kbd>O</kbd></td><td>{t('shortcutOpen')}</td></tr>
                <tr><td><kbd>Ctrl</kbd>+<kbd>F</kbd></td><td>{t('shortcutFind')}</td></tr>
                <tr><td><kbd>Ctrl</kbd>+<kbd>H</kbd></td><td>{t('shortcutFindReplace')}</td></tr>
                <tr><td><kbd>Ctrl</kbd>+<kbd>T</kbd></td><td>{t('shortcutNewTab')}</td></tr>
                <tr><td><kbd>Ctrl</kbd>+<kbd>W</kbd></td><td>{t('shortcutCloseTab')}</td></tr>
                <tr><td><kbd>Ctrl</kbd>+<kbd>P</kbd></td><td>{t('print')}</td></tr>
                <tr><td><kbd>F1</kbd></td><td>{t('help')}</td></tr>
                <tr><td><kbd>Shift</kbd>+<kbd>F1</kbd></td><td>{t('shortcutSyntaxHelp')}</td></tr>
              </tbody>
            </table>
          {:else if section === 'about'}
            <h3>{t('helpAbout')}</h3>
            <div class="about-row">
              <div class="about-icon" aria-hidden="true">M</div>
              <div>
                <div class="about-title">mdman</div>
                <div class="about-meta">MIT · desktop SvelteMark</div>
              </div>
            </div>
            <p>{t('helpAboutP1')}</p>
            <p>{t('helpAboutP2')}</p>
            <p>MIT, © 2026 nikolya, © 2025 Fathan (SvelteMark)</p>
            <p><a href="https://github.com/MasFana/sveltemark" target="_blank" rel="noreferrer">SvelteMark on GitHub</a></p>
          {:else}
            <h3>{t('helpLicenses')}</h3>
            <button class="close-btn" aria-expanded={showTexts} onclick={toggleTexts}>{t(showTexts ? 'helpLicenseList' : 'helpLicenseTexts')}</button>
            {#if showTexts}
              <pre class="lic-texts">{licenseTexts}</pre>
            {:else}
              <ul class="lic">
                {#each licenses.filter((l) => match(l.name + ' ' + l.description + ' ' + l.license)) as l}
                  <li>
                    <div class="lic-main">
                      <a href={l.url} target="_blank" rel="noreferrer">{l.name}</a>
                      {#if l.version}<span class="ver">{l.version}</span>{/if}
                      <span class="lic-name">{l.license}</span>
                    </div>
                    <p class="desc">{l.description}</p>
                  </li>
                {/each}
              </ul>
            {/if}
          {/if}
        </div>
      </div>
      <footer>
        <button class="close-btn" onclick={onclose}>{t('close')}</button>
      </footer>
    </div>
  {/if}
</dialog>

<style>
  .help-dialog::backdrop { background: rgba(0,0,0,.55); }
  .help-layout { display: flex; flex-direction: column; height: 100%; }
  .help-dialog {
    padding: 0;
    width: min(960px, 96vw); height: min(680px, 92vh);
    max-width: none; max-height: none;
    background: var(--bg-elevated, #161b22);
    color: var(--fg, #e6edf3);
    border: 1px solid var(--border, #30363d);
    border-radius: 10px;
    overflow: hidden;
    box-shadow: 0 16px 48px rgba(0,0,0,.45);
  }
  header {
    display: flex; align-items: center; gap: 12px;
    padding: 12px 16px;
    border-bottom: 1px solid var(--border, #30363d);
    background: var(--bg-elevated, #161b22);
  }
  h2 { margin: 0; font-size: 15px; font-weight: 600; flex: 0 0 auto; }
  .search {
    flex: 1; max-width: 320px; margin-left: auto;
    background: var(--bg, #0d1117);
    color: var(--fg, #e6edf3);
    border: 1px solid var(--border, #30363d);
    border-radius: 6px; padding: 7px 12px; font-size: 13px;
  }
  .icon-close {
    background: transparent; border: none; color: var(--fg-muted, #8b949e);
    cursor: pointer; font-size: 16px; padding: 4px 8px; border-radius: 4px;
  }
  .icon-close:hover { background: var(--bg-hover, #21262d); color: var(--fg, #e6edf3); }
  .help-body { display: flex; flex: 1; min-height: 0; }
  .help-nav {
    width: 200px;
    border-right: 1px solid var(--border, #30363d);
    padding: 10px 8px;
    display: flex; flex-direction: column; gap: 2px; overflow: auto;
    background: var(--bg-elevated, #161b22);
  }
  .help-nav button {
    text-align: left; background: transparent; border: none;
    color: var(--fg-muted, #8b949e);
    padding: 9px 12px; border-radius: 6px; cursor: pointer; font-size: 13px;
  }
  .help-nav button:hover { background: var(--bg-hover, #21262d); color: var(--fg, #e6edf3); }
  .help-nav button.active {
    background: var(--bg-hover, #21262d);
    color: var(--fg, #e6edf3);
    font-weight: 600;
  }
  .help-content {
    flex: 1; overflow: auto; padding: 18px 22px;
    font-size: 13px; line-height: 1.6;
    background: var(--bg, #0d1117);
  }
  h3 { margin: 0 0 14px; font-size: 16px; font-weight: 600; }
  table { width: 100%; border-collapse: collapse; }
  td {
    padding: 8px 0;
    border-bottom: 1px solid var(--border, #30363d);
  }
  td:first-child { width: 40%; color: var(--fg-muted, #8b949e); }
  kbd {
    background: var(--bg-elevated, #161b22);
    border: 1px solid var(--border, #30363d);
    border-radius: 4px; padding: 1px 6px; font-size: 12px;
  }
  .about-row { display: flex; gap: 14px; align-items: center; margin-bottom: 16px; }
  .about-icon {
    width: 48px; height: 48px; border-radius: 10px;
    background: linear-gradient(135deg, #238636, #1f6feb);
    display: flex; align-items: center; justify-content: center;
    font-weight: 800; font-size: 20px; color: #fff;
  }
  .about-title { font-size: 18px; font-weight: 700; }
  .about-meta { font-size: 12px; color: var(--fg-muted, #8b949e); margin-top: 2px; }
  .lic-texts { margin: 14px 0 0; font-size: 12px; white-space: pre-wrap; overflow-wrap: anywhere; user-select: text; }
  .lic { list-style: none; margin: 0; padding: 0; }
  .lic li {
    padding: 12px 0;
    border-bottom: 1px solid var(--border, #30363d);
  }
  .lic-main { display: flex; gap: 12px; align-items: center; flex-wrap: wrap; }
  .lic a { color: #58a6ff; text-decoration: none; font-weight: 600; min-width: 140px; }
  .lic a:hover { text-decoration: underline; }
  .ver, .lic-name { color: var(--fg-muted, #8b949e); font-size: 12px; }
  .lic-name {
    background: var(--bg-elevated, #161b22);
    border: 1px solid var(--border, #30363d);
    border-radius: 4px; padding: 1px 6px;
  }
  .desc { margin: 6px 0 0; color: var(--fg-muted, #8b949e); font-size: 12px; }
  footer {
    display: flex; justify-content: flex-end;
    padding: 12px 16px;
    border-top: 1px solid var(--border, #30363d);
    background: var(--bg-elevated, #161b22);
  }
  .close-btn {
    background: var(--bg-hover, #21262d);
    color: var(--fg, #e6edf3);
    border: 1px solid var(--border, #30363d);
    border-radius: 6px; padding: 7px 16px; cursor: pointer; font-size: 13px;
  }
  .close-btn:hover { border-color: #58a6ff; }
  a { color: #58a6ff; }
</style>
