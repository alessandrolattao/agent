<script setup>
import { onMounted, onUnmounted } from 'vue'
import ChatWindow from './components/ChatWindow.vue'
import ChatInput from './components/ChatInput.vue'
import { useChat } from './composables/useChat.js'

const { messages, isLoading, connect, send, disconnect } = useChat()

onMounted(connect)
onUnmounted(disconnect)
</script>

<template>
  <div
    class="flex flex-col h-screen bg-base-100"
    data-theme="dark"
  >
    <div class="navbar bg-base-300 shadow-lg">
      <div class="flex-1">
        <span class="text-xl font-bold px-4">Agent Assistant</span>
      </div>
    </div>

    <ChatWindow :messages="messages" />
    <ChatInput
      :disabled="isLoading"
      @send="send"
    />
  </div>
</template>
