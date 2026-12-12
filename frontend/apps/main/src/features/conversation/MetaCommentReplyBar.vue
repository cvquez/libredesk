<template>
  <div class="flex flex-wrap items-center gap-2 px-1 pb-2 text-xs" data-testid="meta-comment-bar">
    <MessageSquareText class="size-3.5 shrink-0 text-muted-foreground" />
    <span class="text-muted-foreground">{{ $t('conversation.metaComment.onPost') }}</span>
    <a
      v-if="post.url"
      :href="post.url"
      target="_blank"
      rel="noopener noreferrer"
      class="inline-flex items-center gap-1 underline underline-offset-2"
    >
      {{ $t('conversation.metaComment.viewPost') }}
      <ExternalLink class="size-3" />
    </a>
    <Tabs v-model="mode" class="ml-auto">
      <TabsList class="h-7 p-0.5">
        <TabsTrigger value="public" class="px-2 text-xs" data-testid="meta-comment-public">
          {{ $t('conversation.metaComment.public') }}
        </TabsTrigger>
        <TabsTrigger value="private" class="px-2 text-xs" data-testid="meta-comment-private">
          {{ $t('conversation.metaComment.private') }}
        </TabsTrigger>
      </TabsList>
    </Tabs>
    <p class="basis-full text-muted-foreground">
      {{
        privately
          ? $t('conversation.metaComment.private.description')
          : $t('conversation.metaComment.public.description')
      }}
    </p>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { Tabs, TabsList, TabsTrigger } from '@shared-ui/components/ui/tabs'
import { ExternalLink, MessageSquareText } from 'lucide-vue-next'

defineProps({
  post: { type: Object, required: true }
})

const privately = defineModel('privately', { type: Boolean, default: false })
const mode = computed({
  get: () => (privately.value ? 'private' : 'public'),
  set: (v) => (privately.value = v === 'private')
})
</script>
