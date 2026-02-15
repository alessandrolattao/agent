<script setup>
import { onMounted, onUnmounted } from 'vue'
import ChatWindow from './components/ChatWindow.vue'
import ChatInput from './components/ChatInput.vue'
import { useChat } from './composables/useChat.js'

const { messages, isLoading, isConnected, connect, send, disconnect } = useChat()

onMounted(connect)
onUnmounted(disconnect)
</script>

<template>
  <div
    class="flex flex-col h-dvh bg-base-200"
    data-theme="dark"
  >
    <!-- Navbar -->
    <header class="flex items-center justify-between bg-base-300/80 backdrop-blur-lg border-b border-base-content/5 px-4 h-12 shrink-0">
      <div class="flex items-center gap-2">
        <div class="w-6 h-6 rounded-md bg-gradient-to-br from-primary to-secondary flex items-center justify-center">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5 text-white" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M9.813 15.904 9 18.75l-.813-2.846a4.5 4.5 0 0 0-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 0 0 3.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 0 0 3.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 0 0-3.09 3.09Z" />
          </svg>
        </div>
        <span class="text-sm font-semibold">Agent Assistant</span>
      </div>
      <div
        class="badge badge-sm gap-1.5"
        :class="isConnected ? 'badge-success' : 'badge-error'"
      >
        <span class="w-1.5 h-1.5 rounded-full animate-pulse" :class="isConnected ? 'bg-success-content' : 'bg-error-content'" />
        {{ isConnected ? 'Online' : 'Offline' }}
      </div>
    </header>

    <!-- Chat area -->
    <ChatWindow
      :messages="messages"
      :is-loading="isLoading"
    />

    <!-- Input -->
    <ChatInput
      :disabled="isLoading || !isConnected"
      @send="send"
    />
  </div>
</template>
