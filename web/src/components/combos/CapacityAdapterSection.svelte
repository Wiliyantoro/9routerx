<!-- 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id -->
<script lang="ts">
  import { t } from '../../lib/i18n.svelte'
  import { ArrowDown, ArrowUp, Brain, Eye, X } from 'lucide-svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Card from '../../lib/ui/Card.svelte'
  import Toggle from '../../lib/ui/Toggle.svelte'
  import type { CapacityAdapterState, AdapterPool } from './types'
  import { getModelCaps } from '../../lib/models'

  type PoolKey = 'vision' | 'audioInput' | 'pdf' | 'videoInput'

  interface Props {
    capacityAdapter: CapacityAdapterState
    onSaveAdapter: (next: CapacityAdapterState) => void
    onOpenModelPicker: (target: PoolKey) => void
  }

  let {
    capacityAdapter,
    onSaveAdapter,
    onOpenModelPicker,
  }: Props = $props()

  // One descriptor per pool, so the four cards render from one block instead
  // of four hand-copied ones that drift apart.
  const pools: { key: PoolKey; label: string; hint: string; icon: string; showCaps: boolean }[] = [
    { key: 'vision', label: 'Vision', hint: '— images (png, jpg, webp, …)', icon: 'visibility', showCaps: true },
    { key: 'audioInput', label: 'Audio', hint: '— audio input', icon: 'graphic_eq', showCaps: false },
    { key: 'pdf', label: 'PDF', hint: '— document input', icon: 'description', showCaps: false },
    { key: 'videoInput', label: 'Video', hint: '— video input', icon: 'videocam', showCaps: false },
  ]

  function toggleAdapter(type: PoolKey, enabled: boolean) {
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], enabled },
    })
  }

  function toggleAdapterRoundRobin(type: PoolKey, roundRobin: boolean) {
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], roundRobin },
    })
  }

  function moveAdapterModel(type: PoolKey, index: number, delta: number) {
    const arr = [...capacityAdapter[type].models]
    const target = index + delta
    if (target < 0 || target >= arr.length) return
    const temp = arr[index]
    arr[index] = arr[target]
    arr[target] = temp
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], models: arr },
    })
  }

  function removeAdapterModel(type: PoolKey, index: number) {
    const arr = capacityAdapter[type].models.filter((_, i) => i !== index)
    onSaveAdapter({
      ...capacityAdapter,
      [type]: { ...capacityAdapter[type], models: arr },
    })
  }

  const poolOf = (k: PoolKey): AdapterPool => capacityAdapter[k]
</script>

<div class="flex flex-col gap-3">
  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div class="min-w-0">
      <p class="text-sm font-medium text-text-main">{t('Vision Adapter')}</p>
      <p class="text-xs text-text-muted mt-0.5">{t('Your model can\'t read image/audio? Auto-switches to a model in the pool below.')}</p>
    </div>
  </div>
  <div class="flex flex-col gap-4">
    {#each pools as pool (pool.key)}
      <Card padding="sm" class={`group ${!poolOf(pool.key).enabled ? 'opacity-50' : ''}`}>
        <div class="flex min-w-0 flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex min-w-0 flex-1 items-start gap-3 sm:items-center">
            <Toggle
              checked={poolOf(pool.key).enabled}
              onChange={(v) => toggleAdapter(pool.key, v)}
            />

            <div class="size-8 rounded-lg bg-brand-500/10 flex items-center justify-center shrink-0">
              <span class="material-symbols-outlined text-brand-500 text-[18px]">{pool.icon}</span>
            </div>

            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-1.5">
                <code class="font-mono text-sm font-medium text-text-main">{t(pool.label)}</code>
                <span class="text-[10px] text-text-muted">{t(pool.hint)}</span>
              </div>
              <div class="mt-1 flex min-w-0 flex-wrap items-center gap-1">
                {#if poolOf(pool.key).models.length === 0}
                  <span class="text-xs text-text-muted italic">{t('No models')}</span>
                {:else}
                  {#each poolOf(pool.key).models.slice(0, 3) as model, idx}
                    {@const mcap = getModelCaps(model)}
                    <code
                      class="group/chip inline-flex min-w-0 max-w-full items-center gap-1 rounded bg-black/5 dark:bg-white/5 px-1.5 py-0.5 font-mono text-xs text-text-muted"
                    >
                      <span class="min-w-0 max-w-[28rem] truncate" title={model}>{model}</span>
                      {#if pool.showCaps && mcap.vision}
                        <span class="shrink-0" title={t('Vision — Supports image input')}><Eye class="w-3 h-3 text-blue-500" /></span>
                      {/if}
                      {#if pool.showCaps && mcap.reasoning}
                        <span class="shrink-0" title={t('Reasoning — Supports reasoning / thinking')}><Brain class="w-3 h-3 text-amber-500" /></span>
                      {/if}
                      <button
                        type="button"
                        onclick={() => moveAdapterModel(pool.key, idx, -1)}
                        disabled={idx === 0}
                        class="leading-none opacity-0 group-hover/chip:opacity-100 {idx === 0
                          ? 'text-text-muted/20 cursor-not-allowed'
                          : 'text-text-muted hover:text-brand-500'} cursor-pointer"
                        title={t('Move up')}
                      >
                        <ArrowUp class="w-3 h-3" />
                      </button>
                      <button
                        type="button"
                        onclick={() => moveAdapterModel(pool.key, idx, 1)}
                        disabled={idx === poolOf(pool.key).models.length - 1}
                        class="leading-none opacity-0 group-hover/chip:opacity-100 {idx ===
                        poolOf(pool.key).models.length - 1
                          ? 'text-text-muted/20 cursor-not-allowed'
                          : 'text-text-muted hover:text-brand-500'} cursor-pointer"
                        title={t('Move down')}
                      >
                        <ArrowDown class="w-3 h-3" />
                      </button>
                      <button
                        type="button"
                        onclick={() => removeAdapterModel(pool.key, idx)}
                        class="leading-none opacity-0 group-hover/chip:opacity-100 text-text-muted hover:text-red-500 cursor-pointer"
                        title={t('Remove model')}
                      >
                        <X class="w-3 h-3" />
                      </button>
                    </code>
                  {/each}
                  {#if poolOf(pool.key).models.length > 3}
                    <span class="text-[10px] text-text-muted">+{poolOf(pool.key).models.length - 3} more</span>
                  {/if}
                {/if}
              </div>
            </div>
          </div>

          <div class="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center sm:gap-3 sm:shrink-0">
            <label class="flex items-center gap-1.5 text-xs text-text-muted cursor-pointer select-none">
              <Toggle
                checked={poolOf(pool.key).roundRobin}
                disabled={!poolOf(pool.key).enabled}
                onChange={(v) => toggleAdapterRoundRobin(pool.key, v)}
              />
              <span>{t('Round')}</span>
            </label>
            <Button
              icon="add"
              variant="ghost"
              size="sm"
              onclick={() => onOpenModelPicker(pool.key)}
              disabled={!poolOf(pool.key).enabled}
              title={t('Add ' + pool.label + ' model')}
            >{t('Add Model')}</Button>
          </div>
        </div>
      </Card>
    {/each}
  </div>
</div>
