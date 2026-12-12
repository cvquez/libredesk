<template>
  <div
    v-if="state && !(hideClosed && state.level === 'closed')"
    class="flex items-start gap-1.5 px-1 pb-2 text-xs"
    :class="{
      'text-muted-foreground': state.level === 'open',
      'text-warning-600': state.level === 'closing',
      'text-destructive': state.level === 'closed'
    }"
    role="status"
    data-testid="reply-window"
    :data-level="state.level"
  >
    <component
      :is="state.level === 'closed' ? TriangleAlert : Clock"
      class="size-3.5 mt-px shrink-0"
    />
    <p v-if="state.level === 'closed'">{{ $t('conversation.replyWindow.closed') }}</p>
    <p v-else>
      <span class="font-medium">{{
        $t('conversation.replyWindow.remaining', { time: remaining })
      }}</span>
      <span class="text-muted-foreground">
        ·
        {{
          $t(
            conversation?.inbox_channel === 'whatsapp'
              ? 'conversation.replyWindow.closesAt.whatsapp'
              : 'conversation.replyWindow.closesAt',
            { length: windowLength, date: closesAt }
          )
        }}
      </span>
    </p>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Clock, TriangleAlert } from 'lucide-vue-next'
import { replyWindowState, formatDuration, formatWindowLength } from './replyWindow.js'

const props = defineProps({
  conversation: { type: Object, default: null },
  inbox: { type: Object, default: null },
  // WhatsApp shows its own banner, with templates, when the window is closed.
  hideClosed: { type: Boolean, default: false }
})

const { locale } = useI18n()

// The count goes down by the minute; checking twice a minute keeps it from lagging.
const now = ref(Date.now())
const timer = setInterval(() => (now.value = Date.now()), 30_000)
onBeforeUnmount(() => clearInterval(timer))

const state = computed(() => replyWindowState(props.conversation, props.inbox, now.value))
const remaining = computed(() => formatDuration(state.value?.remainingMs || 0))
const windowLength = computed(() => formatWindowLength(state.value?.length || 0))
const closesAt = computed(() =>
  state.value?.closesAt
    ? new Date(state.value.closesAt).toLocaleString(locale.value, {
        day: 'numeric',
        month: 'short',
        hour: '2-digit',
        minute: '2-digit'
      })
    : ''
)
</script>
