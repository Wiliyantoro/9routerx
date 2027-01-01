<!-- 9RouterX — Pi CLI settings card (writes the 9router provider block into
     Pi's models.json through /api/cli-tools/pi-settings). -->
<script lang="ts">
  import { t } from '../../lib/i18n.svelte'
  import { untrack } from 'svelte'
  import { Check, Loader2, RotateCcw, Save, Terminal } from 'lucide-svelte'
  import Card from '../../lib/ui/Card.svelte'
  import { api, type APIKey } from '../../api/client'

  interface Props {
    /** Whether the status scan found a local Pi install. */
    installed?: boolean
    apiKeys?: APIKey[]
  }

  let { installed = false, apiKeys = [] }: Props = $props()

  let loading = $state(true)
  let saving = $state(false)
  let resetting = $state(false)
  let error = $state('')
  let message = $state('')
  let has9Router = $state(false)
  let configPath = $state('')
  let baseUrl = $state(typeof window !== 'undefined' ? window.location.origin : 'http://127.0.0.1:20128')
  let apiKey = $state('')
  let model = $state('')

  $effect(() => {
    untrack(() => {
      void load()
    })
  })

  async function load() {
    loading = true
    error = ''
    try {
      const res = await api.getPiSettings()
      has9Router = !!res.has9Router
      configPath = res.configPath || ''
      // Seed the base URL from the saved provider block when there is one.
      const cfg = (res.config ?? {}) as { providers?: Record<string, { baseUrl?: string; apiKey?: string }> }
      const block = cfg.providers?.['9router'] ?? Object.values(cfg.providers ?? {})[0]
      if (block?.baseUrl) baseUrl = block.baseUrl
      if (!model && typeof block?.apiKey === 'string' && block.apiKey && block.apiKey !== '<redacted>') {
        apiKey = block.apiKey
      }
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      loading = false
    }
  }

  async function save() {
    if (saving) return
    saving = true
    error = ''
    message = ''
    try {
      const payload: { baseUrl: string; apiKey?: string; model?: string } = { baseUrl: baseUrl.trim() }
      if (apiKey.trim()) payload.apiKey = apiKey.trim()
      if (model.trim()) payload.model = model.trim()
      const res = await api.savePiSettings(payload)
      message = res.message || t('Pi settings applied.')
      has9Router = true
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      saving = false
    }
  }

  async function reset() {
    if (resetting) return
    resetting = true
    error = ''
    message = ''
    try {
      const res = await api.resetPiSettings()
      message = res.message || t('9Router removed from Pi.')
      has9Router = false
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      resetting = false
    }
  }

  const inputClass =
    'w-full px-3 py-2 rounded-[10px] text-xs text-text-main bg-surface-2 border border-border-subtle focus:outline-none focus:border-primary'
</script>

<Card padding="md" class="space-y-3">
  <div class="flex items-center justify-between gap-2">
    <div class="flex items-center gap-2">
      <Terminal class="w-4 h-4 text-brand-500" />
      <h3 class="text-sm font-semibold text-text-main">{t('Pi CLI settings')}</h3>
    </div>
    <span
      class="rounded px-1.5 py-0.5 text-[10px] uppercase tracking-wide {installed
        ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400'
        : 'bg-surface-3 text-text-muted'}"
    >{installed ? t('installed') : t('not detected')}</span>
  </div>

  {#if loading}
    <div class="flex items-center gap-2 text-xs text-text-muted">
      <Loader2 class="w-3.5 h-3.5 animate-spin" />
      <span>{t('Reading Pi settings…')}</span>
    </div>
  {:else}
    <p class="text-[11px] text-text-muted leading-relaxed">
      {t('Writes the 9Router provider block into Pi\'s models.json (base URL + API key + optional model), leaving every other provider untouched.')}
      {#if configPath}<span class="font-mono"> {configPath}</span>{/if}
    </p>

    <div class="space-y-2">
      <label class="flex flex-col gap-1 text-[11px] font-medium text-text-muted" for="pi-base-url">
        {t('Base URL')}
        <input id="pi-base-url" type="text" spellcheck="false" bind:value={baseUrl} class={inputClass} />
      </label>
      <label class="flex flex-col gap-1 text-[11px] font-medium text-text-muted" for="pi-api-key">
        {t('API key')}
        <input
          id="pi-api-key"
          type="text"
          spellcheck="false"
          placeholder={apiKeys[0]?.keyDisplay || apiKeys[0]?.name || '<your-9routerx-api-key>'}
          bind:value={apiKey}
          class={inputClass}
        />
      </label>
      <label class="flex flex-col gap-1 text-[11px] font-medium text-text-muted" for="pi-model">
        {t('Default model (optional)')}
        <input id="pi-model" type="text" spellcheck="false" placeholder="oc/big-pickle" bind:value={model} class={inputClass} />
      </label>
    </div>

    {#if error}
      <p class="text-[11px] text-red-600 dark:text-red-400" role="alert">{error}</p>
    {/if}
    {#if message}
      <p class="flex items-center gap-1 text-[11px] text-emerald-600 dark:text-emerald-400" role="status">
        <Check class="w-3.5 h-3.5" /> {message}
      </p>
    {/if}

    <div class="flex flex-wrap items-center gap-2 pt-1">
      <button
        type="button"
        onclick={save}
        disabled={saving || !baseUrl.trim()}
        class="inline-flex items-center gap-1.5 rounded-[10px] bg-brand-500 px-3 py-1.5 text-xs font-semibold text-white hover:bg-primary-hover disabled:opacity-50 cursor-pointer"
      >
        {#if saving}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<Save class="w-3.5 h-3.5" />{/if}
        {t('Save to Pi')}
      </button>
      {#if has9Router}
        <button
          type="button"
          onclick={reset}
          disabled={resetting}
          class="inline-flex items-center gap-1.5 rounded-[10px] border border-border px-3 py-1.5 text-xs font-semibold text-text-muted hover:text-text-main hover:bg-surface-2 disabled:opacity-50 cursor-pointer"
        >
          {#if resetting}<Loader2 class="w-3.5 h-3.5 animate-spin" />{:else}<RotateCcw class="w-3.5 h-3.5" />{/if}
          {t('Remove 9Router from Pi')}
        </button>
      {/if}
    </div>
  {/if}
</Card>
