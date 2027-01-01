<!-- 9RouterX — apply one plan to many API keys (bulk plan assignment). -->
<script lang="ts">
  import { t } from '../../lib/i18n.svelte'
  import { api, type APIKey, type Plan } from '../../api/client'
  import Modal from '../../lib/ui/Modal.svelte'
  import Button from '../../lib/ui/Button.svelte'

  interface Props {
    /** The plan to apply; null keeps the dialog closed. */
    plan: Plan | null
    onClose: () => void
    /** Called after an apply so the parent can refresh its key counts. */
    onApplied?: () => void
  }

  let { plan, onClose, onApplied }: Props = $props()

  let keys = $state<APIKey[]>([])
  let selected = $state<string[]>([])
  let loading = $state(false)
  let applying = $state(false)
  let error = $state('')
  let result = $state('')

  $effect(() => {
    if (!plan) return
    selected = []
    result = ''
    error = ''
    void loadKeys()
  })

  async function loadKeys() {
    loading = true
    try {
      keys = await api.getApiKeys()
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
      keys = []
    } finally {
      loading = false
    }
  }

  function toggle(id: string) {
    result = ''
    selected = selected.includes(id) ? selected.filter((k) => k !== id) : [...selected, id]
  }

  function selectAll() {
    selected = selected.length === keys.length ? [] : keys.map((k) => k.id)
  }

  function keyLabel(k: APIKey): string {
    return k.name || k.keyDisplay || k.id
  }

  async function apply() {
    if (!plan || applying || selected.length === 0) return
    applying = true
    error = ''
    result = ''
    try {
      const res = await api.applyPlanToKeys(plan.id, selected)
      result = `${res.applied} ${t('key(s) moved to this plan')}`
      onApplied?.()
      await loadKeys()
    } catch (err) {
      error = err instanceof Error ? err.message : String(err)
    } finally {
      applying = false
    }
  }
</script>

<Modal isOpen={plan !== null} title={t('Apply Plan to Keys')} onClose={onClose} size="lg">
  <div class="space-y-4 text-xs">
    {#if plan}
      <p class="text-text-muted leading-relaxed">
        {t('Assigns this plan to every selected API key in one transaction: every key changes or none does.')}
        <span class="font-semibold text-text-main"> {plan.name}</span>
      </p>
    {/if}

    {#if loading}
      <p class="text-text-muted">{t('Loading keys…')}</p>
    {:else if keys.length === 0}
      <p class="text-text-muted">{t('No API keys yet. Create one first.')}</p>
    {:else}
      <div class="flex items-center justify-between">
        <label class="flex cursor-pointer items-center gap-2 text-text-muted select-none">
          <input type="checkbox" checked={selected.length === keys.length && keys.length > 0} onchange={selectAll} />
          <span>{t('Select all')} ({keys.length})</span>
        </label>
        <span class="text-[11px] text-text-muted">{selected.length} {t('selected')}</span>
      </div>
      <ul class="max-h-64 space-y-1 overflow-y-auto rounded-lg border border-border p-2">
        {#each keys as key (key.id)}
          <li>
            <label class="flex cursor-pointer items-center gap-2 rounded-md px-2 py-1.5 hover:bg-surface-2">
              <input type="checkbox" checked={selected.includes(key.id)} onchange={() => toggle(key.id)} />
              <span class="min-w-0 flex-1 truncate font-mono text-text-main">{keyLabel(key)}</span>
              {#if key.planId}
                <span class="shrink-0 rounded px-1.5 py-0.5 text-[10px] uppercase tracking-wide bg-surface-3 text-text-muted">{t('has a plan')}</span>
              {/if}
            </label>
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
      <Button size="sm" onclick={apply} loading={applying} disabled={loading || selected.length === 0}>
        {t('Apply to')} {selected.length} {t('key(s)')}
      </Button>
    </div>
  </div>
</Modal>
