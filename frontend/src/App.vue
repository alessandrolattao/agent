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
    class="flex flex-col h-dvh bg-base-200 relative"
    data-theme="dark"
  >
    <!-- Navbar -->
    <header class="flex items-center justify-between bg-base-300/80 backdrop-blur-lg border-b border-base-content/5 px-4 h-12 shrink-0 z-20">
      <div class="flex items-center gap-2">
        <div class="w-6 h-6 rounded-md bg-gradient-to-br from-primary to-secondary flex items-center justify-center">
          <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5 text-white" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M9.813 15.904 9 18.75l-.813-2.846a4.5 4.5 0 0 0-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 0 0 3.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 0 0 3.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 0 0-3.09 3.09Z" />
          </svg>
        </div>
        <span class="text-sm font-semibold">Agent Assistant</span>
        <span v-if="isConnected" class="w-2 h-2 rounded-full bg-success animate-pulse" />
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

    <!-- Offline overlay -->
    <Transition name="fade">
      <div
        v-if="!isConnected"
        class="absolute inset-0 z-10 flex items-center justify-center bg-base-300/80 backdrop-blur-sm"
      >
        <div class="flex flex-col items-center gap-4 text-center px-6">
          <div class="w-16 h-16 rounded-full bg-error/10 flex items-center justify-center">
            <svg xmlns="http://www.w3.org/2000/svg" class="w-8 h-8 text-error" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">
              <path d="M8.288 15.038a5.25 5.25 0 0 1 7.424 0M5.106 11.856c3.807-3.808 9.98-3.808 13.788 0M1.924 8.674c5.565-5.565 14.587-5.565 20.152 0" />
              <path d="M12.53 18.22l-.53.53-.53-.53a.75.75 0 0 1 1.06 0Z" />
            </svg>
          </div>
          <div>
            <h3 class="text-lg font-semibold text-base-content mb-1">Connessione persa</h3>
            <p class="text-sm text-base-content/50">Riconnessione in corso...</p>
          </div>
          <span class="loading loading-ring loading-md text-primary" />
        </div>
      </div>
    </Transition>
  </div>
</template>

<style scoped>
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}
.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
