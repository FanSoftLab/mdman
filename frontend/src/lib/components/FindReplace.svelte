<script lang="ts">
  import { t } from '../i18n/index.svelte';

  interface Props {
    open?: boolean;
    onclose?: () => void;
    onfind?: (query: string, opts: { caseSensitive: boolean; backwards?: boolean }) => void;
    onreplace?: (query: string, replacement: string, opts: { caseSensitive: boolean; all?: boolean }) => void;
  }

  let { open = false, onclose, onfind, onreplace }: Props = $props();
  let query = $state('');
  let replacement = $state('');
  let caseSensitive = $state(false);
  let queryInput = $state<HTMLInputElement>();

  $effect(() => {
    if (open) focus();
  });

  export function focus() {
    queryInput?.focus();
    queryInput?.select();
  }

  function find(backwards = false) {
    if (!query) return;
    onfind?.(query, { caseSensitive, backwards });
  }
  function replaceOne() {
    if (!query) return;
    onreplace?.(query, replacement, { caseSensitive, all: false });
  }
  function replaceAll() {
    if (!query) return;
    onreplace?.(query, replacement, { caseSensitive, all: true });
  }

  function onKey(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      e.preventDefault();
      onclose?.();
    }
    if (e.key === 'Enter' && e.target instanceof HTMLInputElement && e.target.type !== 'checkbox') {
      e.preventDefault();
      if (e.shiftKey) find(true);
      else find(false);
    }
  }
</script>

{#if open}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="bar" onkeydown={onKey}>
    <div class="groups">
      <div class="group">
        <input class="q" placeholder={t('search')} aria-label={t('search')} bind:value={query} bind:this={queryInput} />
        <button onclick={() => find(true)}>{t('findPrev')}</button>
        <button onclick={() => find(false)}>{t('findNext')}</button>
        <label class="chk"><input type="checkbox" bind:checked={caseSensitive} /> {t('caseSensitive')}</label>
      </div>
      <div class="group">
        <input class="q" placeholder={t('replace')} aria-label={t('replace')} bind:value={replacement} />
        <button onclick={replaceOne}>{t('replaceOne')}</button>
        <button onclick={replaceAll}>{t('replaceAll')}</button>
      </div>
    </div>
    <button class="icon" onclick={onclose} aria-label={t('close')}>✕</button>
  </div>
{/if}

<style>
  .bar {
    display: flex; gap: 6px; align-items: flex-start;
    padding: 6px 10px; background: var(--bg-elevated, #161b22);
    border-bottom: 1px solid var(--border, #30363d); font-size: 12px;
  }
  .groups { display: flex; flex-wrap: wrap; gap: 6px 16px; flex: 1; min-width: 0; }
  .group { display: flex; align-items: center; gap: 6px; min-width: 0; }
  .q {
    background: var(--bg, #0d1117); color: var(--fg, #e6edf3);
    border: 1px solid var(--border, #30363d); border-radius: 5px;
    padding: 5px 8px; width: 200px; min-width: 100px;
  }
  .chk { display: flex; align-items: center; gap: 4px; color: var(--fg-muted, #8b949e); }
  button {
    background: var(--bg, #0d1117); color: var(--fg, #e6edf3);
    border: 1px solid var(--border, #30363d); border-radius: 5px;
    padding: 4px 8px; min-height: 26px; cursor: pointer; font-size: 12px; white-space: nowrap;
  }
  button.icon { border: none; background: transparent; color: var(--fg-muted, #8b949e); }
</style>
