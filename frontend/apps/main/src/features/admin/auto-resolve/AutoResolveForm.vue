<template>
  <div v-if="loading" class="text-sm text-muted-foreground">{{ $t('globals.terms.loading') }}</div>
  <form v-else class="space-y-6" data-testid="auto-resolve-form" @submit.prevent="save">
    <section class="box p-4 flex flex-col gap-4 sm:flex-row sm:items-start sm:justify-between">
      <div class="space-y-1">
        <h3 class="font-medium">{{ $t('admin.autoResolve.title') }}</h3>
        <p class="text-sm text-muted-foreground max-w-prose">{{ $t('admin.autoResolve.description') }}</p>
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <Label :for="ids.enabled">{{ $t(config.enabled ? 'admin.autoResolve.on' : 'admin.autoResolve.off') }}</Label>
        <Switch :id="ids.enabled" v-model:checked="config.enabled" data-testid="auto-resolve-enabled" />
      </div>
    </section>

    <section class="box p-4 space-y-4">
      <h4 class="font-medium">{{ $t('admin.autoResolve.when') }}</h4>
      <div class="flex flex-wrap items-center gap-2 text-sm">
        <Label :for="ids.after">{{ $t('admin.autoResolve.after') }}</Label>
        <Select v-model="afterMinutes">
          <SelectTrigger :id="ids.after" class="w-40" data-testid="auto-resolve-after">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="option in durationOptions" :key="option.value" :value="String(option.value)">
              {{ option.label }}
            </SelectItem>
          </SelectContent>
        </Select>
        <span>{{ $t('admin.autoResolve.withoutActivity') }}</span>
      </div>

      <RadioGroup v-model="config.mode" class="grid gap-2 sm:grid-cols-2" data-testid="auto-resolve-mode">
        <label
          v-for="option in modeOptions"
          :key="option.value"
          :for="`${uid}-${option.value}`"
          class="flex cursor-pointer items-start gap-2 rounded-md border p-3 text-sm has-[:checked]:border-primary"
        >
          <RadioGroupItem :id="`${uid}-${option.value}`" :value="option.value" class="mt-0.5" />
          <span class="space-y-1">
            <span class="block font-medium">{{ $t(option.label) }}</span>
            <span class="block text-xs text-muted-foreground">{{ $t(option.help) }}</span>
          </span>
        </label>
      </RadioGroup>
      <p class="text-xs text-muted-foreground">{{ $t('admin.autoResolve.activityHelp') }}</p>
    </section>

    <section class="box p-4 space-y-4">
      <h4 class="font-medium">{{ $t('admin.autoResolve.exceptions') }}</h4>
      <div class="flex items-start justify-between gap-4">
        <div>
          <Label :for="ids.onlyUnassigned">{{ $t('admin.autoResolve.onlyUnassigned') }}</Label>
          <p class="text-xs text-muted-foreground">{{ $t('admin.autoResolve.onlyUnassignedHelp') }}</p>
        </div>
        <Switch :id="ids.onlyUnassigned" v-model:checked="config.only_unassigned" data-testid="auto-resolve-only-unassigned" />
      </div>
      <div class="space-y-1.5">
        <Label>{{ $t('admin.autoResolve.excludeTags') }}</Label>
        <SelectTagCombobox v-model="excludeTags" multiple value-field="id" data-testid="auto-resolve-exclude-tags" />
      </div>
      <p class="text-xs text-muted-foreground">{{ $t('admin.autoResolve.alwaysSkipped') }}</p>
    </section>

    <section class="box p-4 space-y-4">
      <h4 class="font-medium">{{ $t('admin.autoResolve.alsoOnResolve') }}</h4>
      <div class="flex items-start justify-between gap-4">
        <div>
          <Label :for="ids.unassign">{{ $t('admin.autoResolve.unassign') }}</Label>
          <p class="text-xs text-muted-foreground">{{ $t('admin.autoResolve.unassignHelp') }}</p>
        </div>
        <Switch :id="ids.unassign" v-model:checked="config.unassign" data-testid="auto-resolve-unassign" />
      </div>

      <div class="space-y-2">
        <div class="flex items-center justify-between gap-4">
          <Label :for="ids.addTags">{{ $t('admin.autoResolve.addTags') }}</Label>
          <Switch :id="ids.addTags" v-model:checked="config.add_tags" data-testid="auto-resolve-add-tags" />
        </div>
        <SelectTagCombobox v-if="config.add_tags" v-model="addTags" multiple value-field="id" data-testid="auto-resolve-add-tag-ids" />
      </div>

      <div class="space-y-2">
        <div class="flex items-center justify-between gap-4">
          <Label :for="ids.removeTags">{{ $t('admin.autoResolve.removeTags') }}</Label>
          <Switch :id="ids.removeTags" v-model:checked="config.remove_tags" data-testid="auto-resolve-remove-tags" />
        </div>
        <SelectTagCombobox v-if="config.remove_tags" v-model="removeTags" multiple value-field="id" data-testid="auto-resolve-remove-tag-ids" />
      </div>

      <div class="space-y-2">
        <div class="flex items-start justify-between gap-4">
          <div>
            <Label :for="ids.addNote">{{ $t('admin.autoResolve.addNote') }}</Label>
            <p class="text-xs text-muted-foreground">{{ $t('admin.autoResolve.addNoteHelp') }}</p>
          </div>
          <Switch :id="ids.addNote" v-model:checked="addNote" data-testid="auto-resolve-add-note" />
        </div>
        <Textarea
          v-if="config.add_note"
          v-model="config.note"
          :maxlength="2000"
          rows="3"
          :aria-label="$t('admin.autoResolve.addNote')"
          data-testid="auto-resolve-note"
        />
      </div>

      <div class="flex items-start justify-between gap-4">
        <div>
          <Label :for="ids.csat">{{ $t('admin.autoResolve.sendCsat') }}</Label>
          <p class="text-xs text-muted-foreground">{{ $t('admin.autoResolve.sendCsatHelp') }}</p>
        </div>
        <Switch :id="ids.csat" v-model:checked="config.send_csat" data-testid="auto-resolve-csat" />
      </div>
    </section>

    <p v-if="config.enabled" class="text-sm text-muted-foreground" role="note">
      {{ $t('admin.autoResolve.backlogNote') }}
    </p>
    <Button type="submit" :disabled="saving" data-testid="auto-resolve-save">
      {{ $t('globals.messages.save') }}
    </Button>
  </form>
</template>

<script setup>
import { computed, onMounted, ref, useId } from 'vue'
import { useI18n } from 'vue-i18n'
import { Button } from '@shared-ui/components/ui/button'
import { Label } from '@shared-ui/components/ui/label'
import { Switch } from '@shared-ui/components/ui/switch'
import { Textarea } from '@shared-ui/components/ui/textarea'
import { RadioGroup, RadioGroupItem } from '@shared-ui/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue
} from '@shared-ui/components/ui/select'
import { handleHTTPError } from '@shared-ui/utils/http.js'
import SelectTagCombobox from '@main/components/combobox/SelectTagCombobox.vue'
import { useEmitter } from '@/composables/useEmitter'
import { EMITTER_EVENTS } from '@/constants/emitterEvents.js'
import api from '@/api'

const { t } = useI18n()
const emitter = useEmitter()
const uid = useId()
const ids = {
  enabled: `${uid}-enabled`,
  after: `${uid}-after`,
  onlyUnassigned: `${uid}-only-unassigned`,
  unassign: `${uid}-unassign`,
  addTags: `${uid}-add-tags`,
  removeTags: `${uid}-remove-tags`,
  addNote: `${uid}-add-note`,
  csat: `${uid}-csat`
}

const HOUR = 60
const DAY = 24 * HOUR
const PRESETS = [HOUR, 4 * HOUR, 12 * HOUR, DAY, 2 * DAY, 3 * DAY, 7 * DAY, 14 * DAY, 30 * DAY]

const modeOptions = [
  { value: 'waiting_customer', label: 'admin.autoResolve.mode.waitingCustomer', help: 'admin.autoResolve.mode.waitingCustomerHelp' },
  { value: 'any_inactive', label: 'admin.autoResolve.mode.anyInactive', help: 'admin.autoResolve.mode.anyInactiveHelp' }
]

const loading = ref(true)
const saving = ref(false)
const config = ref({
  enabled: false,
  after_minutes: DAY,
  mode: 'waiting_customer',
  only_unassigned: false,
  exclude_tag_ids: [],
  unassign: true,
  add_tags: false,
  add_tag_ids: [],
  remove_tags: false,
  remove_tag_ids: [],
  add_note: false,
  note: '',
  send_csat: false
})

const durationLabel = (minutes) => {
  if (minutes % DAY === 0 && minutes >= 2 * DAY) return t('admin.autoResolve.days', { n: minutes / DAY })
  if (minutes === HOUR) return t('admin.autoResolve.oneHour')
  if (minutes % HOUR === 0) return t('admin.autoResolve.hours', { n: minutes / HOUR })
  return t('admin.autoResolve.minutes', { n: minutes })
}

// A value saved through the API that is not a preset still shows up.
const durationOptions = computed(() =>
  [...new Set([...PRESETS, config.value.after_minutes])]
    .sort((a, b) => a - b)
    .map((value) => ({ value, label: durationLabel(value) }))
)

const afterMinutes = computed({
  get: () => String(config.value.after_minutes),
  set: (value) => {
    config.value.after_minutes = Number(value)
  }
})

// The tag picker works with string ids; the API with numbers.
const tagIDs = (field) =>
  computed({
    get: () => (config.value[field] || []).map(String),
    set: (value) => {
      config.value[field] = (value || []).map(Number).filter(Boolean)
    }
  })
const excludeTags = tagIDs('exclude_tag_ids')
const addTags = tagIDs('add_tag_ids')
const removeTags = tagIDs('remove_tag_ids')

// Turning the note on starts from a suggested text.
const addNote = computed({
  get: () => config.value.add_note,
  set: (value) => {
    config.value.add_note = value
    if (value && !config.value.note.trim()) config.value.note = t('admin.autoResolve.defaultNote')
  }
})

const toastError = (error) =>
  emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
    variant: 'destructive',
    description: handleHTTPError(error).message
  })

const load = async () => {
  loading.value = true
  try {
    const { data } = await api.getAutoResolve()
    config.value = data.data
  } catch (error) {
    toastError(error)
  } finally {
    loading.value = false
  }
}

const save = async () => {
  if (saving.value) return
  saving.value = true
  try {
    const { data } = await api.updateAutoResolve({ ...config.value })
    config.value = data.data
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, { description: t('globals.messages.savedSuccessfully') })
  } catch (error) {
    toastError(error)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
