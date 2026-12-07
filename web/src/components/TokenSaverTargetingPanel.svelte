<!-- 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id -->
<!--
  TokenSaverTargetingPanel — bulk-target one tool's settings at a set of keys.
  Eligible keys are ACTIVE keys only: a paused key must never be silently
  reconfigured. Two scopes: "All keys" applies the tool's ON to every eligible
  key; "Selected" applies ON to the selected and an explicit OFF to the other
  eligible keys, so the choice is unambiguous rather than a partial patch.

  Each tool row has an "eye" that lists the keys whose saved per-key config
  currently enables that tool — the operator can load that set into the
  selection and re-apply to update it. There is no bulk endpoint: writes are one
  request per key, and a failing key must not roll back the ones that succeeded,
  so the outcome is a per-key tally the panel keeps visible.
-->
<script lang="ts">
  import { t } from '../lib/i18n.svelte'
  import { api, type APIKey } from '../api/client'
  import Button from '../lib/ui/Button.svelte'
  import { Eye, EyeOff } from 'lucide-svelte'
  import {
    TOKEN_SAVER_TOOLS,
    type TokenSaverTool,
  } from './keys/tokenSaverConfig'
  import {
    activeEligibleKeys,
    computeWritePlan,
    keysWithToolEnabled,
    type ToolTargetMode,
  } from './keys/tokenSaverTargeting'

  interface Props {
    /** The operator's global settings, so each tool's ON entry reflects them. */
    globals: Record<string, unknown>
  }

  const { globals }: Props = $props()

  let keys = $state<APIKey[]>([])
  let isLoadingKeys = $state(false)
  let loadError = $state('')

  // The tool being targeted, and the tool's ON entry. Editing the ON entry is
  // intentionally narrow: the panel applies ONE tool per action, so the operator
  // cannot accidentally rewrite every tool on every key in one click.
  let targetTool = $state<TokenSaverTool>('ponytail')

  // The tool's ON entry reflects the operator's global setting for that tool,
  // so "apply this tool" reproduces what the global page already shows.
  function globalLevel(tool: TokenSaverTool): string {
    const g = globals as Record<string, unknown>
    const settingKey: Partial<Record<TokenSaverTool, string>> = {
      caveman: 'cavemanLevel',
      ponytail: 'ponytailLevel',
      adhd: 'adhdLevel',
      antislop: 'antislopLevel',
    }
    const fallback: Partial<Record<TokenSaverTool, string>> = {
      caveman: 'full',
      ponytail: 'full',
      adhd: 'full',
      antislop: 'off',
    }
    const key = settingKey[tool]
    const raw = key ? g[key] : undefined
    return typeof raw === 'string' && raw ? raw : (fallback[tool] ?? 'full')
  }

  let level = $state(globalLevel(targetTool))

  let mode = $state<ToolTargetMode>('selected')
  let selectedIds = $state<string[]>([])

  let applying = $state(false)
  let outcome = $state<{ ok: number; failed: Array<{ id: string; message: string }> } | null>(null)

  // The eye: which eligible keys currently enable the target tool.
  let eyeOpen = $state(false)

  let eligible = $derived(activeEligibleKeys(keys))
  let eligibleIds = $derived(eligible.map((k) => k.id))
  let eyeKeys = $derived(keysWithToolEnabled(keys, targetTool))

  const TOOL_LABELS: Record<TokenSaverTool, string> = {
    rtk: 'RTK',
    caveman: 'Caveman',
    ponytail: 'Ponytail',
    adhd: 'ADHD',
    antislop: 'Antislop',
    systemPrompt: 'System prompt',
    reaAllow: 'REA allow-list',
    injectionGuard: 'Injection guard',
    semanticCache: 'Semantic cache',
    headroom: 'Headroom',
  }

  const ENABLE_ONLY: readonly TokenSaverTool[] = ['semanticCache', 'headroom']
  const ANTISLOP_LEVELS = ['off', 'lite', 'full', 'ultra'] as const
  const PONYTAIL_LEVELS = ['lite', 'full', 'ultra'] as const
  const ADHD_LEVELS = ['lite', 'full'] as const
  const CAVEMAN_LEVELS = ['lite', 'full', 'ultra'] as const

  let levelChoices = $derived<ReadonlyArray<string>>({
    caveman: CAVEMAN_LEVELS,
    ponytail: PONYTAIL_LEVELS,
    adhd: ADHD_LEVELS,
    antislop: ANTISLOP_LEVELS,
  }[targetTool as 'caveman' | 'ponytail' | 'adhd' | 'antislop'] ?? [])

  function toolHasLevel(tool: TokenSaverTool): boolean {
    return ['caveman', 'ponytail', 'adhd', 'antislop'].includes(tool)
  }

  async function loadKeys() {
    isLoadingKeys = true
    loadError = ''
    try {
      keys = await api.getApiKeys()
    } catch (e) {
      loadError = e instanceof Error ? e.message : String(e)
    } finally {
      isLoadingKeys = false
    }
  }

  $effect(() => {
    void loadKeys()
  })

  function toggleOne(id: string) {
    selectedIds = selectedIds.includes(id) ? selectedIds.filter((x) => x !== id) : [...selectedIds, id]
  }

  function toggleAll() {
    selectedIds = selectedIds.length === eligibleIds.length ? [] : [...eligibleIds]
  }

  function loadEyeSetIntoSelection() {
    mode = 'selected'
    selectedIds = eyeKeys.map((k) => k.id)
  }

  /** Builds the ON and OFF entries for the target tool from the current level. */
  function buildEntries(): { on: Record<string, unknown>; off: Record<string, unknown> } {
    if (ENABLE_ONLY.includes(targetTool)) {
      return { on: { enabled: true }, off: { enabled: false } }
    }
    if (targetTool === 'antislop') {
      return { on: { level }, off: { level: 'off' } }
    }
    if (targetTool === 'systemPrompt') {
      return { on: { enabled: true, prefix: '', suffix: '' }, off: { enabled: false } }
    }
    if (targetTool === 'reaAllow') {
      return { on: { allow: [] }, off: { allow: [] } }
    }
    if (targetTool === 'injectionGuard') {
      return { on: { enabled: true }, off: { enabled: false } }
    }
    // caveman / ponytail / adhd: enabled + level.
    return { on: { enabled: true, level }, off: { enabled: false, level } }
  }

  async function applyToKeys() {
    applying = true
    outcome = null
    const { on, off } = buildEntries()
    const plan = computeWritePlan(keys, mode, selectedIds, targetTool, on, off)
    const failed: Array<{ id: string; message: string }> = []
    let ok = 0
    for (const w of plan.writes) {
      try {
        await api.updateApiKeyPolicy(w.id, { tokenSaver: w.tokenSaver })
        ok += 1
      } catch (e) {
        failed.push({ id: w.id, message: e instanceof Error ? e.message : String(e) })
      }
    }
    outcome = { ok, failed }
    // Refresh each key's stored doc so the eye and a re-apply read the new
    // state. A failed read is not fatal — the write result above is what the
    // operator acts on.
    void loadKeys()
    applying = false
  }

  let canApply = $derived(
    !applying &&
      eligibleIds.length > 0 &&
      (mode === 'all' || selectedIds.length > 0),
  )

  let applyLabel = $derived(
    mode === 'all'
      ? `Apply to ${eligibleIds.length} eligible key${eligibleIds.length === 1 ? '' : 's'}`
      : `Apply ON to ${selectedIds.length}, OFF to ${eligibleIds.length - selectedIds.length}`,
  )
</script>

<section class="rounded-xl border border-border bg-surface p-4">
  <div class="mb-3 flex items-center justify-between gap-3">
    <div>
      <h3 class="text-sm font-semibold text-text-main">{t('Apply a tool to keys')}</h3>
      <p class="text-xs text-text-muted">
        {t('Write one tool\'s settings onto many keys at once. Only ACTIVE keys are written; paused keys are skipped.')}
      </p>
    </div>
    <button
      type="button"
      onclick={loadKeys}
      disabled={isLoadingKeys}
      class="inline-flex shrink-0 items-center gap-1.5 rounded-lg border border-border px-2.5 py-1 text-[11px] text-text-muted transition hover:border-brand-500/40 hover:text-text-main cursor-pointer disabled:opacity-50"
    >
      {isLoadingKeys ? t('Reloading…') : t('Reload')}
    </button>
  </div>

  {#if loadError}
    <p class="mb-3 rounded-lg border border-danger/30 bg-danger/5 px-3 py-2 text-[11px] text-danger">{loadError}</p>
  {/if}

  <div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
    <label class="block">
      <span class="block text-xs font-medium text-text-muted">{t('Tool')}</span>
      <select bind:value={targetTool} class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-xs text-text-main x9-field">
        {#each TOKEN_SAVER_TOOLS as tool (tool)}
          <option value={tool}>{TOOL_LABELS[tool]}</option>
        {/each}
      </select>
    </label>

    {#if toolHasLevel(targetTool)}
      <label class="block">
        <span class="block text-xs font-medium text-text-muted">{t('Level')}</span>
        <select bind:value={level} class="w-full rounded-lg border border-border bg-surface px-3 py-2 text-xs text-text-main x9-field">
          {#each levelChoices as lvl (lvl)}
            <option value={lvl}>{lvl}</option>
          {/each}
        </select>
      </label>
    {:else}
      <p class="self-end text-[11px] text-text-subtle">
        {ENABLE_ONLY.includes(targetTool)
          ? t('On/off only — capacity and endpoint stay global.')
          : t('This tool has no level.')}
      </p>
    {/if}
  </div>

  <!-- Scope -->
  <div class="mt-3 flex flex-wrap items-center gap-3">
    <div class="inline-flex rounded-lg border border-border bg-surface-2 p-1">
      <button
        type="button"
        onclick={() => (mode = 'all')}
        class="rounded-md px-3 py-1 text-xs font-medium transition cursor-pointer {mode === 'all'
          ? 'bg-primary text-white shadow-sm'
          : 'text-text-muted hover:text-text-main'}"
      >{t('All keys')}</button>
      <button
        type="button"
        onclick={() => (mode = 'selected')}
        class="rounded-md px-3 py-1 text-xs font-medium transition cursor-pointer {mode === 'selected'
          ? 'bg-primary text-white shadow-sm'
          : 'text-text-muted hover:text-text-main'}"
      >{t('Selected keys')}</button>
    </div>
    <span class="text-[11px] text-text-subtle">
      {mode === 'all'
        ? t('Applies ON to every ACTIVE key.')
        : t('Applies ON to the selected keys and explicit OFF to the other ACTIVE keys.')}
    </span>
  </div>

  <!-- Eye: the keys that currently enable this tool -->
  <div class="mt-3 rounded-lg border border-border/60 bg-surface-2/40">
    <div class="flex items-center justify-between gap-3 px-3 py-2">
      <button type="button" onclick={() => (eyeOpen = !eyeOpen)} class="flex min-w-0 items-center gap-2 cursor-pointer">
        {#if eyeOpen}
          <Eye class="h-4 w-4 text-primary" />
        {:else}
          <EyeOff class="h-4 w-4 text-text-muted" />
        {/if}
        <span class="text-xs font-medium text-text-main">
          {t('Keys with this tool enabled')}: {eyeKeys.length}
        </span>
      </button>
      <button
        type="button"
        onclick={loadEyeSetIntoSelection}
        disabled={eyeKeys.length === 0}
        class="shrink-0 rounded-lg border border-border px-2.5 py-1 text-[11px] text-text-muted transition hover:border-brand-500/40 hover:text-text-main cursor-pointer disabled:opacity-50"
      >{t('Load into selection')}</button>
    </div>
    {#if eyeOpen}
      {#if eyeKeys.length === 0}
        <p class="border-t border-border/60 px-3 py-2 text-[11px] text-text-subtle">
          {t('No ACTIVE key currently enables this tool in its saved override.')}
        </p>
      {:else}
        <ul class="space-y-1 border-t border-border/60 px-3 py-2">
          {#each eyeKeys as k (k.id)}
            <li class="flex items-center justify-between gap-2 text-[11px]">
              <span class="truncate text-text-main">{k.name || k.keyDisplay || k.id}</span>
              <span class="font-mono text-text-subtle">{k.id}</span>
            </li>
          {/each}
        </ul>
      {/if}
    {/if}
  </div>

  <!-- Selection (selected mode) -->
  {#if mode === 'selected'}
    <div class="mt-3">
      <div class="mb-2 flex items-center justify-between">
        <span class="text-xs font-medium text-text-muted">{t('Selected keys')} ({selectedIds.length})</span>
        <button
          type="button"
          onclick={toggleAll}
          class="rounded-md border border-border px-2.5 py-1 text-[11px] text-text-muted transition hover:border-brand-500/40 hover:text-text-main cursor-pointer"
        >
          {selectedIds.length === eligibleIds.length ? t('Clear all') : t('Select all eligible')}
        </button>
      </div>
      <div class="max-h-48 space-y-1 overflow-y-auto rounded-lg border border-border bg-surface p-2">
        {#each eligible as k (k.id)}
          <label class="flex items-center gap-2 text-[11px]">
            <input
              type="checkbox"
              checked={selectedIds.includes(k.id)}
              onchange={() => toggleOne(k.id)}
              class="accent-primary"
            />
            <span class="truncate text-text-main">{k.name || k.keyDisplay || k.id}</span>
          </label>
        {:else}
          <p class="text-[11px] text-text-subtle">{t('No ACTIVE keys to target.')}</p>
        {/each}
      </div>
    </div>
  {/if}

  <div class="mt-3 flex items-center justify-between gap-3">
    <span class="text-[11px] text-text-subtle">{applyLabel}</span>
    <Button onclick={applyToKeys} disabled={!canApply} loading={applying}>
      {t('Apply')}
    </Button>
  </div>

  <!-- Outcome stays visible until the next apply; a failed key is never folded
       into a success message. -->
  {#if outcome}
    <div class="mt-3 space-y-1">
      {#if outcome.failed.length === 0}
        <p class="rounded-lg border border-success/30 bg-success/5 px-3 py-2 text-[11px] text-success">
          {t('Applied to')} {outcome.ok} {outcome.ok === 1 ? t('key') : t('keys')}.
        </p>
      {:else}
        <p class="rounded-lg border border-warning/30 bg-warning/5 px-3 py-2 text-[11px] text-warning">
          {outcome.ok} {outcome.ok === 1 ? t('key applied') : t('keys applied')}; {outcome.failed.length} {outcome.failed.length === 1 ? t('failed') : t('failed keys')}:
        </p>
        <ul class="space-y-0.5">
          {#each outcome.failed as f (f.id)}
            <li class="text-[11px] text-danger">
              <span class="font-mono">{f.id}</span>: {f.message}
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  {/if}
</section>
