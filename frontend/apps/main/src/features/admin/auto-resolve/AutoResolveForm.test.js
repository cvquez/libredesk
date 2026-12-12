// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest'
import { createApp, defineComponent, h, nextTick } from 'vue'

const { getConfig, saveConfig, emit } = vi.hoisted(() => ({
  getConfig: vi.fn(),
  saveConfig: vi.fn(),
  emit: vi.fn()
}))
vi.mock('@/api', () => ({
  default: { getAutoResolve: getConfig, updateAutoResolve: saveConfig }
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key, args) => (args ? `${key}:${JSON.stringify(args)}` : key) }) }))
vi.mock('@/composables/useEmitter', () => ({ useEmitter: () => ({ emit }) }))
vi.mock('@shared-ui/utils/http.js', () => ({ handleHTTPError: (error) => error }))
// The real picker loads tags from the store; this one shows and edits the ids it gets.
vi.mock('@main/components/combobox/SelectTagCombobox.vue', () => ({
  default: defineComponent({
    props: { modelValue: { type: Array, default: () => [] } },
    emits: ['update:modelValue'],
    setup: (props, { emit: emitValue, attrs }) => () =>
      h('input', {
        'data-testid': attrs['data-testid'],
        value: props.modelValue.join(','),
        onInput: (event) => emitValue('update:modelValue', event.target.value.split(',').filter(Boolean))
      })
  })
}))
import AutoResolveForm from './AutoResolveForm.vue'

let app
let root
const settle = async () => {
  for (let i = 0; i < 10; i++) await nextTick()
}
afterEach(() => {
  app?.unmount()
  root?.remove()
  vi.clearAllMocks()
})

const stored = {
  enabled: true,
  after_minutes: 2880,
  mode: 'waiting_customer',
  only_unassigned: false,
  exclude_tag_ids: [4],
  unassign: true,
  add_tags: false,
  add_tag_ids: [],
  remove_tags: false,
  remove_tag_ids: [],
  add_note: false,
  note: '',
  send_csat: false
}

const mount = async (config = stored) => {
  getConfig.mockResolvedValue({ data: { data: { ...config } } })
  root = document.createElement('div')
  document.body.append(root)
  app = createApp(AutoResolveForm)
  app.config.globalProperties.$t = (key) => key
  app.mount(root)
  await settle()
}

const submit = async () => {
  root.querySelector('form').dispatchEvent(new Event('submit'))
  await settle()
}

const click = async (testid) => {
  root.querySelector(`[data-testid=${testid}]`).click()
  await settle()
}

describe('AutoResolveForm', () => {
  it('loads the setting', async () => {
    await mount()
    expect(getConfig).toHaveBeenCalled()
    expect(root.querySelector('[data-testid=auto-resolve-after]').textContent).toContain('admin.autoResolve.days:{"n":2}')
    expect(root.querySelector('[data-testid=auto-resolve-exclude-tags]').value).toBe('4')
    expect(root.textContent).toContain('admin.autoResolve.mode.waitingCustomerHelp')
    expect(root.textContent).toContain('admin.autoResolve.backlogNote')
  })

  it('saves tag ids as numbers', async () => {
    await mount()
    saveConfig.mockResolvedValue({ data: { data: { ...stored, exclude_tag_ids: [4, 9] } } })
    const picker = root.querySelector('[data-testid=auto-resolve-exclude-tags]')
    picker.value = '4,9'
    picker.dispatchEvent(new Event('input'))
    await settle()
    await submit()
    expect(saveConfig).toHaveBeenCalledWith(expect.objectContaining({ exclude_tag_ids: [4, 9], after_minutes: 2880, enabled: true }))
    expect(emit).toHaveBeenCalledWith(expect.anything(), { description: 'globals.messages.savedSuccessfully' })
  })

  it('suggests a note text when the note is turned on', async () => {
    await mount()
    expect(root.querySelector('[data-testid=auto-resolve-note]')).toBeNull()
    await click('auto-resolve-add-note')
    expect(root.querySelector('[data-testid=auto-resolve-note]').value).toBe('admin.autoResolve.defaultNote')
  })

  it('shows the tag pickers only for the changes that are on', async () => {
    await mount()
    const pickers = () => root.querySelectorAll('[data-testid=auto-resolve-add-tag-ids], [data-testid=auto-resolve-remove-tag-ids]')
    expect(pickers().length).toBe(0)
    await click('auto-resolve-add-tags')
    await click('auto-resolve-remove-tags')
    expect(pickers().length).toBe(2)
  })

  it('keeps a duration saved through the API among the options', async () => {
    await mount({ ...stored, after_minutes: 90 })
    expect(root.querySelector('[data-testid=auto-resolve-after]').textContent).toContain('admin.autoResolve.minutes:{"n":90}')
  })

  it('shows the server error', async () => {
    await mount()
    saveConfig.mockRejectedValue({ message: 'Elige un tiempo entre 1 hora y 30 días.' })
    await submit()
    expect(emit).toHaveBeenCalledWith(expect.anything(), expect.objectContaining({ variant: 'destructive', description: 'Elige un tiempo entre 1 hora y 30 días.' }))
  })
})
