<script setup>
import { onMounted, onUnmounted } from 'vue'
import ChatWindow from './components/ChatWindow.vue'
import ChatInput from './components/ChatInput.vue'
import { useChat } from './composables/useChat.js'

const { messages, isLoading, isConnected, connect, send, disconnect, reset } = useChat()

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
      <div class="flex items-center gap-2">
        <button
          class="btn btn-outline btn-sm gap-1.5"
          :disabled="!isConnected || messages.length === 0"
          @click="reset"
        >
          <svg xmlns="http://www.w3.org/2000/svg" class="w-4 h-4" viewBox="0 0 20 20" fill="currentColor">
            <path fill-rule="evenodd" d="M15.312 11.424a5.5 5.5 0 0 1-9.201 2.466l-.312-.311h2.433a.75.75 0 0 0 0-1.5H4.598a.75.75 0 0 0-.75.75v3.634a.75.75 0 0 0 1.5 0v-2.033l.312.311a7 7 0 0 0 11.712-3.138.75.75 0 0 0-1.449-.39Zm-10.624-2.85a5.5 5.5 0 0 1 9.201-2.465l.312.31H11.77a.75.75 0 0 0 0 1.5h3.634a.75.75 0 0 0 .75-.75V3.535a.75.75 0 0 0-1.5 0v2.033l-.312-.311A7 7 0 0 0 2.628 8.395a.75.75 0 0 0 1.449.39l.611.789Z" clip-rule="evenodd" />
          </svg>
          Nuova chat
        </button>
      <div
        class="badge badge-sm gap-1.5"
        :class="isConnected ? 'badge-success' : 'badge-error'"
      >
        <span class="w-1.5 h-1.5 rounded-full animate-pulse" :class="isConnected ? 'bg-success-content' : 'bg-error-content'" />
        {{ isConnected ? 'Online' : 'Offline' }}
      </div>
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
