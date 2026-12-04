// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
import assert from 'node:assert'
import { describe, it } from 'node:test'
import { autoGroupByCapability, type PickerGroup } from './pickerData'

const base: PickerGroup = {
  id: 'prov',
  name: 'Provider',
  models: [
    { id: 'm-vision', name: 'Vision', value: 'prov/m-vision', caps: { vision: true, audioInput: false, reasoning: false } },
    { id: 'm-reason', name: 'Reason', value: 'prov/m-reason', caps: { vision: false, audioInput: false, reasoning: true } },
    { id: 'm-plain', name: 'Plain', value: 'prov/m-plain', caps: { vision: false, audioInput: false, reasoning: false } },
  ],
}

describe('autoGroupByCapability', () => {
  it('off: returns the original provider groups unchanged', () => {
    const out = autoGroupByCapability([base], false)
    assert.strictEqual(out.length, 1)
    assert.strictEqual(out[0].id, 'prov')
    assert.strictEqual(out[0].models.length, 3)
  })

  it('on: partitions models into vision / reasoning / tools / general groups', () => {
    const out = autoGroupByCapability([base], true)
    const ids = out.map((g) => g.id)
    assert.ok(ids.includes('__cap__vision'), 'missing vision group')
    assert.ok(ids.includes('__cap__reasoning'), 'missing reasoning group')
    // A model with no notable capability still appears in a general group.
    const general = out.find((g) => g.id === '__cap__general')
    assert.ok(general, 'missing general group')
    assert.ok(general.models.some((m) => m.id === 'm-plain'))
  })

  it('on: a vision model lands in the vision group and not general', () => {
    const out = autoGroupByCapability([base], true)
    const vision = out.find((g) => g.id === '__cap__vision')
    assert.ok(vision)
    assert.ok(vision.models.some((m) => m.id === 'm-vision'))
    const general = out.find((g) => g.id === '__cap__general')!
    assert.ok(!general.models.some((m) => m.id === 'm-vision'))
  })

  it('on: an empty provider list yields no capability groups', () => {
    const out = autoGroupByCapability([], true)
    assert.strictEqual(out.length, 0)
  })
})
