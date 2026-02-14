<script setup>
import { computed } from 'vue'
import MarkdownIt from 'markdown-it'

const props = defineProps({
  role: { type: String, required: true },
  content: { type: String, required: true },
})

const md = new MarkdownIt()

const rendered = computed(() => md.render(props.content))
const isUser = computed(() => props.role === 'user')
</script>

<template>
  <div
    class="chat"
    :class="isUser ? 'chat-end' : 'chat-start'"
  >
    <div class="chat-image avatar placeholder">
      <div class="bg-neutral text-neutral-content w-10 rounded-full">
        <span>{{ isUser ? 'U' : 'AI' }}</span>
      </div>
    </div>
    <div
      class="chat-bubble"
      :class="isUser ? 'chat-bubble-primary' : 'chat-bubble-secondary'"
      v-html="isUser ? content : rendered"
    />
  </div>
</template>
