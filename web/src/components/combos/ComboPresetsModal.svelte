<!-- 9RouterX — combo preset import dialog (Cursor / Claude presets). -->
<script lang="ts">
  import { t } from '../../lib/i18n.svelte'
  import { api } from '../../api/client'
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'

  interface Props {
    isOpen: boolean
    onClose: () => void
    /** Called after a successful import so the parent can refresh its list. */
    onCreated?: () => void
  }

  let { isOpen, onClose, onCreated }: Props = $props()

  type Source = 'claude' | 'cursor'
  type PresetItem = { name: string; models: string[]; exists: boolean }

  let source = $state<Source>('claude')
  let loading = $state(false)
  let creating = $state(false)
  let error = $state('')
  let items = $state<PresetItem[]>([])
  let toCreate = $state(0)
  let toSkip = $state(0)
  let result = $state('')

  $effect(() => {
    if (!isOpen) return
    void load(source)
  })

  async function load(src: Source) {
    loading = true
    error = ''
    result = ''
    try {
      const res = await api.getComboPresets(src)
      items = res.items ?? []
      toCreate = res.toCreate ?? 0
      toSkip = res.toSkip ?? 0
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
      items = []
      toCreate = 0
      toSkip = 0
    } finally {
      loading = false
    }
  }

  function changeSource(e: Event) {
    source = ((e.currentTarget as HTMLSelectElement).value as Source) || 'claude'
    void load(source)
  }

  async function create() {
    if (creating || toCreate === 0) return
    creating = true
    error = ''
    result = ''
    try {
      const res = await api.createComboPresets(source)
      result = `${res.createdCount} ${t('created')}, ${res.skippedCount} ${t('skipped')}`
      onCreated?.()
      await load(source)
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      creating = false
    }
  }
</script>

<Modal {isOpen} title={t('Import Combo Presets')} onClose={onClose}>
  <div class="space-y-4 text-xs">
    <p class="text-text-muted leading-relaxed">
      {t('Creates the missing combos from the built-in preset set. Presets that already exist (same name) are skipped, so importing twice is a no-op.')}
    </p>

    <div class="flex flex-wrap items-center gap-2">
      <label class="text-[11px] font-medium text-text-muted" for="combo-preset-source">{t('Preset source')}</label>
      <select
        id="combo-preset-source"
        value={source}
        onchange={changeSource}
        class="rounded-lg border border-border bg-surface-2 px-2.5 py-1.5 text-xs text-text-main focus:outline-none focus:border-brand-500"
      >
        <option value="claude">{t('Claude presets')}</option>
        <option value="cursor">{t('Cursor presets')}</option>
      </select>
      {#if !loading}
        <span class="text-[11px] text-text-muted">{toCreate} {t('to create')} · {toSkip} {t('already present')}</span>
      {/if}
    </div>

    {#if loading}
      <p class="text-text-muted">{t('Loading presets…')}</p>
    {:else if items.length === 0}
      <p class="text-text-muted">{t('No presets in this source.')}</p>
    {:else}
      <ul class="max-h-64 space-y-1 overflow-y-auto rounded-lg border border-border p-2">
        {#each items as item (item.name)}
          <li class="flex items-start justify-between gap-2 rounded-md px-2 py-1.5">
            <div class="min-w-0">
              <div class="truncate font-mono text-text-main">{item.name}</div>
              <div class="truncate text-[11px] text-text-muted">{item.models.join(', ')}</div>
            </div>
            {#if item.exists}
              <span class="shrink-0 rounded px-1.5 py-0.5 text-[10px] uppercase tracking-wide bg-surface-3 text-text-muted">{t('exists')}</span>
            {:else}
              <span class="shrink-0 rounded px-1.5 py-0.5 text-[10px] uppercase tracking-wide bg-brand-500/10 text-brand-500">{t('new')}</span>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}

    {#if error}
      <p class="text-[11px] text-red-600 dark:text-red-400" role="alert">{error}</p>
    {/if}
    {#if result}
      <p class="text-[11px] text-emerald-600 dark:text-emerald-400" role="status">{result}</p>
    {/if}

    <div class="flex justify-end gap-2 pt-2">
      <Button variant="ghost" size="sm" onclick={onClose}>{t('Close')}</Button>
      <Button size="sm" onclick={create} loading={creating} disabled={loading || toCreate === 0}>
        {t('Create missing')} ({toCreate})
      </Button>
    </div>
  </div>
</Modal>
