<!-- 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id -->
<!--
  TokenSaverEditor — the per-key token saver section inside ApiKeyPolicyModal.
  The document it edits is a COMPLETE override: every tool the operator leaves
  untouched is off for this key, so the section shows the full ten-tool set with
  sensible values seeded from the operator's global settings rather than a blank
  form that would read as "nothing configured" while meaning "everything off".
  The pure parse / serialize / validate logic lives in tokenSaverConfig.ts so it
  is testable with bun test and this component stays a thin view over it.
-->
<script lang="ts">
  import { t } from '../../lib/i18n.svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import { Wand2 } from 'lucide-svelte'
  import {
    type AdhdLevel,
    type AntislopLevel,
    type CavemanLevel,
    type PonytailLevel,
    type RtkIntensity,
    type RtkMode,
    type TokenSaverConfig,
    type TokenSaverTool,
    configFromGlobals,
    parseTokenSaver,
    serializeTokenSaver,
    validateTokenSaverConfig,
  } from './tokenSaverConfig'

  interface Props {
    /** The key's stored override JSON. Empty / malformed seeds from globals. */
    stored?: string
    /** The operator's global token saver settings, used to seed defaults. */
    globals: Record<string, unknown>
  }

  const { stored = '', globals }: Props = $props()

  let config = $state<TokenSaverConfig>(seed(stored, globals))
  let inheritGlobal = $state(!(stored ?? '').trim())

  function seed(raw: string, g: Record<string, unknown>): TokenSaverConfig {
    const parsed = parseTokenSaver(raw)
    if (Object.keys(parsed).length > 0) return parsed
    return configFromGlobals(g as never)
  }

  const CAVEMAN_LEVELS: ReadonlyArray<{ id: CavemanLevel; label: string }> = [
    { id: 'lite', label: 'Lite' },
    { id: 'full', label: 'Full' },
    { id: 'ultra', label: 'Ultra' },
  ]
  const PONYTAIL_LEVELS: ReadonlyArray<{ id: PonytailLevel; label: string }> = [
    { id: 'lite', label: 'Lite' },
    { id: 'full', label: 'Full' },
    { id: 'ultra', label: 'Ultra' },
  ]
  const ADHD_LEVELS: ReadonlyArray<{ id: AdhdLevel; label: string }> = [
    { id: 'full', label: 'Full' },
    { id: 'lite', label: 'Lite' },
  ]
  const ANTISLOP_LEVELS: ReadonlyArray<{ id: AntislopLevel; label: string }> = [
    { id: 'off', label: 'Off' },
    { id: 'lite', label: 'Lite' },
    { id: 'full', label: 'Full' },
    { id: 'ultra', label: 'Ultra' },
  ]
  const RTK_MODES: ReadonlyArray<{ id: RtkMode; label: string }> = [
    { id: 'simple', label: 'Simple' },
    { id: 'smart', label: 'Smart' },
  ]
  const RTK_INTENSITIES: ReadonlyArray<{ id: RtkIntensity; label: string }> = [
    { id: 'light', label: 'Light' },
    { id: 'standard', label: 'Standard' },
    { id: 'aggressive', label: 'Aggressive' },
  ]

  /** Serialized document the parent sends as `tokenSaver`, or "" to clear. */
  export function getValue(): string {
    return inheritGlobal ? '' : serializeTokenSaver(config)
  }

  /** The reason the current edit cannot be saved, or null when it can. */
  export function getValidationError(): string | null {
    if (inheritGlobal) return null
    return validateTokenSaverConfig(config)
  }

  function resetToGlobalDefaults() {
    config = configFromGlobals(globals as never)
    inheritGlobal = false
  }

  // A section is collapsed until the operator opens it, so ten tools do not
  // present as one overwhelming wall. The tool list itself is always visible.
  let openTool = $state<TokenSaverTool | null>(null)
  function toggleOpen(tool: TokenSaverTool) {
    openTool = openTool === tool ? null : tool
  }

  function isOn(tool: TokenSaverTool): boolean {
    const entry = config[tool] as { enabled?: boolean; level?: string } | undefined
    if (!entry) return false
    if (tool === 'antislop') return entry.level !== 'off'
    return entry.enabled === true
  }

  // reaAllow's textarea edits a newline-joined view of the string array. A
  // bound textarea would strip a trailing newline mid-edit (the join normalizes
  // on every keystroke), so the draft is local component state and only synced
  // into `config` on blur — the same pattern the modal's whitelist chips use.
  let reaAllowDraft = $state(getReaAllowText())
  $effect(() => {
    if (openTool === 'reaAllow') reaAllowDraft = getReaAllowText()
  })
  function getReaAllowText(): string {
    return (config.reaAllow?.allow ?? []).join('\n')
  }
  function commitReaAllow() {
    const allow = reaAllowDraft.split('\n').map((l) => l.trim()).filter(Boolean)
    config = { ...config, reaAllow: { allow } }
  }
</script>

<div class="space-y-3">
  <div>
    <h3 class="font-headline text-xs font-bold text-text-main">{t('Token saver override')}</h3>
    <p class="text-text-subtle mt-0.5">
      {t('Which compressors run for this key and at what level. A complete override — a tool left off below is off for this key even when the global Token Saver page enables it.')}
    </p>
  </div>

  {#if inheritGlobal}
    <div class="flex items-start justify-between gap-3 rounded-lg border border-border/60 bg-surface/40 px-3 py-2">
      <p class="text-text-subtle text-[11px]">
        {t('This key inherits the global Token Saver settings.')}
      </p>
      <button
        type="button"
        onclick={resetToGlobalDefaults}
        class="inline-flex shrink-0 items-center gap-1.5 rounded-lg border border-border px-2.5 py-1 text-[11px] text-text-muted transition hover:border-brand-500/40 hover:text-text-main cursor-pointer"
      >
        <Wand2 class="h-3 w-3" />
        {t('Customize')}
      </button>
    </div>
  {:else}
    <div class="flex items-center justify-between gap-3 rounded-lg border border-brand-500/25 bg-brand-500/5 px-3 py-2">
      <p class="text-[11px] text-text-main">{t('This key has its own override.')}</p>
      <button
        type="button"
        onclick={() => (inheritGlobal = true)}
        class="shrink-0 rounded-lg border border-border px-2.5 py-1 text-[11px] text-text-muted transition hover:border-brand-500/40 hover:text-text-main cursor-pointer"
      >
        {t('Inherit global')}
      </button>
    </div>
  {/if}

  {#if !inheritGlobal}
    <div class="space-y-1.5">
      <!-- rtk -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <button type="button" onclick={() => toggleOpen('rtk')} class="min-w-0 flex-1 text-left cursor-pointer">
            <span class="text-xs font-semibold text-text-main">{t('RTK (terminal output)')}</span>
            <span class="ml-2 text-[10px] font-mono text-text-subtle">rtk</span>
          </button>
          <Toggle
            size="sm"
            checked={isOn('rtk')}
            label={t('Enable RTK for this key')}
            onchange={(v) => (config = { ...config, rtk: { ...config.rtk!, enabled: v } })}
          />
        </div>
        {#if openTool === 'rtk' && config.rtk}
          <div class="space-y-3 border-t border-border/60 px-3 py-3">
            <div class="flex flex-wrap gap-1.5">
              {#each RTK_MODES as m (m.id)}
                <button
                  type="button"
                  onclick={() => (config = { ...config, rtk: { ...config.rtk!, mode: m.id } })}
                  class="rounded-md border px-2.5 py-1 text-[11px] transition cursor-pointer {config.rtk.mode === m.id
                    ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                    : 'border-border text-text-muted hover:text-text-main'}"
                >{m.label}</button>
              {/each}
            </div>
            <div class="flex flex-wrap gap-1.5">
              {#each RTK_INTENSITIES as it (it.id)}
                <button
                  type="button"
                  onclick={() => (config = { ...config, rtk: { ...config.rtk!, intensity: it.id } })}
                  class="rounded-md border px-2.5 py-1 text-[11px] transition cursor-pointer {config.rtk.intensity === it.id
                    ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                    : 'border-border text-text-muted hover:text-text-main'}"
                >{it.label}</button>
              {/each}
            </div>
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <label class="block">
                <span class="block text-[11px] text-text-muted">{t('Max lines')}</span>
                <input
                  type="number"
                  min="0"
                  step="1"
                  bind:value={config.rtk.maxLines}
                  class="w-full rounded-lg border border-border bg-surface px-2.5 py-1.5 font-code text-[11px] text-text-main x9-field"
                />
              </label>
              <label class="block">
                <span class="block text-[11px] text-text-muted">{t('Max chars')}</span>
                <input
                  type="number"
                  min="0"
                  step="1"
                  bind:value={config.rtk.maxChars}
                  class="w-full rounded-lg border border-border bg-surface px-2.5 py-1.5 font-code text-[11px] text-text-main x9-field"
                />
              </label>
            </div>
            <div class="flex items-center justify-between">
              <span class="text-[11px] text-text-muted">{t('Deduplicate consecutive lines')}</span>
              <Toggle
                size="sm"
                checked={config.rtk.deduplicate ?? true}
                label={t('Deduplicate lines')}
                onchange={(v) => (config = { ...config, rtk: { ...config.rtk!, deduplicate: v } })}
              />
            </div>
          </div>
        {/if}
      </section>

      <!-- caveman -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <button type="button" onclick={() => toggleOpen('caveman')} class="min-w-0 flex-1 text-left cursor-pointer">
            <span class="text-xs font-semibold text-text-main">{t('Caveman')}</span>
            <span class="ml-2 text-[10px] font-mono text-text-subtle">caveman</span>
          </button>
          <Toggle
            size="sm"
            checked={isOn('caveman')}
            label={t('Enable Caveman for this key')}
            onchange={(v) => (config = { ...config, caveman: { ...config.caveman!, enabled: v } })}
          />
        </div>
        {#if openTool === 'caveman' && config.caveman}
          <div class="space-y-3 border-t border-border/60 px-3 py-3">
            <div class="flex flex-wrap gap-1.5">
              {#each CAVEMAN_LEVELS as lvl (lvl.id)}
                <button
                  type="button"
                  onclick={() => (config = { ...config, caveman: { ...config.caveman!, level: lvl.id } })}
                  class="rounded-md border px-2.5 py-1 text-[11px] transition cursor-pointer {config.caveman.level === lvl.id
                    ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                    : 'border-border text-text-muted hover:text-text-main'}"
                >{lvl.label}</button>
              {/each}
            </div>
            <label class="block">
              <span class="block text-[11px] text-text-muted">{t('Preserve keywords (comma-separated)')}</span>
              <input
                type="text"
                bind:value={config.caveman.preserveKeywords}
                placeholder="TODO, FIXME, exact-id"
                class="w-full rounded-lg border border-border bg-surface px-2.5 py-1.5 font-code text-[11px] text-text-main x9-field"
              />
            </label>
          </div>
        {/if}
      </section>

      <!-- ponytail -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <button type="button" onclick={() => toggleOpen('ponytail')} class="min-w-0 flex-1 text-left cursor-pointer">
            <span class="text-xs font-semibold text-text-main">{t('Ponytail')}</span>
            <span class="ml-2 text-[10px] font-mono text-text-subtle">ponytail</span>
          </button>
          <Toggle
            size="sm"
            checked={isOn('ponytail')}
            label={t('Enable Ponytail for this key')}
            onchange={(v) => (config = { ...config, ponytail: { ...config.ponytail!, enabled: v } })}
          />
        </div>
        {#if openTool === 'ponytail' && config.ponytail}
          <div class="flex flex-wrap gap-1.5 border-t border-border/60 px-3 py-3">
            {#each PONYTAIL_LEVELS as lvl (lvl.id)}
              <button
                type="button"
                onclick={() => (config = { ...config, ponytail: { ...config.ponytail!, level: lvl.id } })}
                class="rounded-md border px-2.5 py-1 text-[11px] transition cursor-pointer {config.ponytail.level === lvl.id
                  ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                  : 'border-border text-text-muted hover:text-text-main'}"
              >{lvl.label}</button>
            {/each}
          </div>
        {/if}
      </section>

      <!-- adhd -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <button type="button" onclick={() => toggleOpen('adhd')} class="min-w-0 flex-1 text-left cursor-pointer">
            <span class="text-xs font-semibold text-text-main">{t('ADHD')}</span>
            <span class="ml-2 text-[10px] font-mono text-text-subtle">adhd</span>
          </button>
          <Toggle
            size="sm"
            checked={isOn('adhd')}
            label={t('Enable ADHD for this key')}
            onchange={(v) => (config = { ...config, adhd: { ...config.adhd!, enabled: v } })}
          />
        </div>
        {#if openTool === 'adhd' && config.adhd}
          <div class="flex flex-wrap gap-1.5 border-t border-border/60 px-3 py-3">
            {#each ADHD_LEVELS as lvl (lvl.id)}
              <button
                type="button"
                onclick={() => (config = { ...config, adhd: { ...config.adhd!, level: lvl.id } })}
                class="rounded-md border px-2.5 py-1 text-[11px] transition cursor-pointer {config.adhd.level === lvl.id
                  ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                  : 'border-border text-text-muted hover:text-text-main'}"
              >{lvl.label}</button>
            {/each}
          </div>
        {/if}
      </section>

      <!-- antislop -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <button type="button" onclick={() => toggleOpen('antislop')} class="min-w-0 flex-1 text-left cursor-pointer">
            <span class="text-xs font-semibold text-text-main">{t('Antislop')}</span>
            <span class="ml-2 text-[10px] font-mono text-text-subtle">antislop</span>
          </button>
        </div>
        {#if openTool === 'antislop' && config.antislop}
          <div class="flex flex-wrap gap-1.5 border-t border-border/60 px-3 py-3">
            {#each ANTISLOP_LEVELS as lvl (lvl.id)}
              <button
                type="button"
                onclick={() => (config = { ...config, antislop: { level: lvl.id } })}
                class="rounded-md border px-2.5 py-1 text-[11px] transition cursor-pointer {config.antislop.level === lvl.id
                  ? 'border-brand-500 bg-brand-500/10 text-brand-500'
                  : 'border-border text-text-muted hover:text-text-main'}"
              >{lvl.label}</button>
            {/each}
          </div>
        {/if}
      </section>

      <!-- systemPrompt -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <button type="button" onclick={() => toggleOpen('systemPrompt')} class="min-w-0 flex-1 text-left cursor-pointer">
            <span class="text-xs font-semibold text-text-main">{t('System prompt')}</span>
            <span class="ml-2 text-[10px] font-mono text-text-subtle">systemPrompt</span>
          </button>
          <Toggle
            size="sm"
            checked={isOn('systemPrompt')}
            label={t('Enable token saver system prompt for this key')}
            onchange={(v) => (config = { ...config, systemPrompt: { ...config.systemPrompt!, enabled: v } })}
          />
        </div>
        {#if openTool === 'systemPrompt' && config.systemPrompt}
          <div class="space-y-2 border-t border-border/60 px-3 py-3">
            <label class="block">
              <span class="block text-[11px] text-text-muted">{t('Prefix')}</span>
              <textarea
                rows="2"
                spellcheck="false"
                bind:value={config.systemPrompt.prefix}
                class="w-full rounded-lg border border-border bg-surface px-2.5 py-1.5 font-code text-[11px] text-text-main x9-field resize-y"
              ></textarea>
            </label>
            <label class="block">
              <span class="block text-[11px] text-text-muted">{t('Suffix')}</span>
              <textarea
                rows="2"
                spellcheck="false"
                bind:value={config.systemPrompt.suffix}
                class="w-full rounded-lg border border-border bg-surface px-2.5 py-1.5 font-code text-[11px] text-text-main x9-field resize-y"
              ></textarea>
            </label>
          </div>
        {/if}
      </section>

      <!-- reaAllow -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <button type="button" onclick={() => toggleOpen('reaAllow')} class="min-w-0 flex-1 text-left cursor-pointer">
            <span class="text-xs font-semibold text-text-main">{t('REA allow-list')}</span>
            <span class="ml-2 text-[10px] font-mono text-text-subtle">reaAllow</span>
          </button>
        </div>
        {#if openTool === 'reaAllow' && config.reaAllow}
          <div class="border-t border-border/60 px-3 py-3">
            <label class="block">
              <span class="block text-[11px] text-text-muted">{t('Allowed engineering scopes, one per line')}</span>
              <textarea
                rows="3"
                spellcheck="false"
                bind:value={reaAllowDraft}
                onblur={commitReaAllow}
                class="w-full rounded-lg border border-border bg-surface px-2.5 py-1.5 font-code text-[11px] text-text-main x9-field resize-y"
              ></textarea>
            </label>
          </div>
        {/if}
      </section>

      <!-- injectionGuard -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <span class="text-xs font-semibold text-text-main">{t('Injection guard')}</span>
          <Toggle
            size="sm"
            checked={isOn('injectionGuard')}
            label={t('Enable injection guard for this key')}
            onchange={(v) => (config = { ...config, injectionGuard: { enabled: v } })}
          />
        </div>
      </section>

      <!-- semanticCache -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <span class="min-w-0">
            <span class="text-xs font-semibold text-text-main">{t('Semantic cache')}</span>
            <p class="text-[10px] text-text-subtle">{t('On/off only — capacity is global.')}</p>
          </span>
          <Toggle
            size="sm"
            checked={isOn('semanticCache')}
            label={t('Enable semantic cache for this key')}
            onchange={(v) => (config = { ...config, semanticCache: { enabled: v } })}
          />
        </div>
      </section>

      <!-- headroom -->
      <section class="rounded-lg border border-border bg-surface">
        <div class="flex items-center justify-between gap-3 px-3 py-2">
          <span class="min-w-0">
            <span class="text-xs font-semibold text-text-main">{t('Headroom')}</span>
            <p class="text-[10px] text-text-subtle">{t('On/off only — endpoint is global.')}</p>
          </span>
          <Toggle
            size="sm"
            checked={isOn('headroom')}
            label={t('Enable headroom for this key')}
            onchange={(v) => (config = { ...config, headroom: { enabled: v } })}
          />
        </div>
      </section>
    </div>
  {/if}
</div>
