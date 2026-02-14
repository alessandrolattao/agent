<script setup>
import { ref, nextTick, watch } from 'vue'
import ChatMessage from './ChatMessage.vue'

const props = defineProps({
  messages: { type: Array, required: true },
})

const container = ref(null)

watch(
  () => props.messages.length,
  async () => {
    await nextTick()
    if (container.value) {
      container.value.scrollTop = container.value.scrollHeight
    }
  },
)
</script>

<template>
  <div
    ref="container"
    class="flex-1 overflow-y-auto p-4 space-y-2"
  >
    <ChatMessage
      v-for="(msg, i) in messages"
      :key="i"
      :role="msg.role"
      :content="msg.content"
    />
    <div
      v-if="messages.length === 0"
      class="flex items-center justify-center h-full text-base-content/50"
    >
      <p>Inizia una conversazione!</p>
    </div>
  </div>
</template>
