<script setup>
import { ref, nextTick, watch } from 'vue'
import ChatMessage from './ChatMessage.vue'

const props = defineProps({
  messages: { type: Array, required: true },
  isLoading: { type: Boolean, default: false },
})

const container = ref(null)

function scrollToBottom() {
  if (container.value) {
    container.value.scrollTo({
      top: container.value.scrollHeight,
      behavior: 'smooth',
    })
  }
}

watch(
  () => props.messages,
  async () => {
    await nextTick()
    scrollToBottom()
  },
  { deep: true },
)
</script>

<template>
  <div
    ref="container"
    class="flex-1 overflow-y-auto scroll-smooth"
  >
    <div class="max-w-3xl mx-auto py-6 px-4 sm:px-6">
      <!-- Empty state -->
      <template v-if="messages.length === 0">
        <div class="flex flex-col items-center justify-center min-h-[65vh] select-none">
          <!-- Phone icon -->
          <div class="w-20 h-20 rounded-2xl bg-gradient-to-br from-primary/20 to-secondary/20 flex items-center justify-center mb-6 ring-1 ring-base-content/5">
            <svg
              xmlns="http://www.w3.org/2000/svg"
              class="w-10 h-10 text-primary"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.5"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M10.5 1.5H8.25A2.25 2.25 0 0 0 6 3.75v16.5a2.25 2.25 0 0 0 2.25 2.25h7.5A2.25 2.25 0 0 0 18 20.25V3.75a2.25 2.25 0 0 0-2.25-2.25H13.5m-3 0V3h3V1.5m-3 0h3m-3 18.75h3" />
            </svg>
          </div>

          <h2 class="text-xl font-semibold text-base-content mb-2">
            Il tuo negozio di smartphone
          </h2>
          <p class="text-sm text-base-content/50 text-center max-w-sm mb-8">
            Cerca tra centinaia di smartphone, confronta specifiche tecniche e prenota i modelli che ti interessano. Fai il login per iniziare!
          </p>

          <!-- Suggestion chips -->
          <div class="flex flex-wrap justify-center gap-2">
            <div class="badge badge-lg badge-ghost gap-1.5 cursor-default">
              <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M9 3.5a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11ZM2 9a7 7 0 1 1 12.452 4.391l3.328 3.329a.75.75 0 1 1-1.06 1.06l-3.329-3.328A7 7 0 0 1 2 9Z" clip-rule="evenodd" />
              </svg>
              Cerca smartphone
            </div>
            <div class="badge badge-lg badge-ghost gap-1.5 cursor-default">
              <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5" viewBox="0 0 20 20" fill="currentColor">
                <path d="M10.75 16.82A7.462 7.462 0 0 1 15 15.5c.71 0 1.396.098 2.046.282A.75.75 0 0 0 18 15.06V3.94a.75.75 0 0 0-.546-.721A9.006 9.006 0 0 0 15 2.88a9.006 9.006 0 0 0-4.25 1.065v12.876ZM9.25 4.945A9.006 9.006 0 0 0 5 2.88a9.006 9.006 0 0 0-2.454.339A.75.75 0 0 0 2 3.94v11.12a.75.75 0 0 0 .954.721A7.462 7.462 0 0 1 5 15.5a7.462 7.462 0 0 1 4.25 1.32V4.945Z" />
              </svg>
              Confronta specifiche
            </div>
            <div class="badge badge-lg badge-ghost gap-1.5 cursor-default">
              <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5" viewBox="0 0 20 20" fill="currentColor">
                <path d="M1 4.25a3.733 3.733 0 0 1 2.25-.75h13.5c.844 0 1.623.279 2.25.75A2.25 2.25 0 0 0 16.75 2H3.25A2.25 2.25 0 0 0 1 4.25ZM2 7.5l-.06-.197A2.25 2.25 0 0 1 3.25 4.5h13.5A2.25 2.25 0 0 1 18.06 7.303L18 7.5h.75A.75.75 0 0 1 18 9H2a.75.75 0 0 1 0-1.5h.75-.75ZM2.25 10.5a.75.75 0 0 0-.75.75v5.5c0 1.24 1.01 2.25 2.25 2.25h12.5A2.25 2.25 0 0 0 18.5 16.75v-5.5a.75.75 0 0 0-.75-.75H2.25Z" />
              </svg>
              Prenota modelli
            </div>
          </div>
        </div>
      </template>

      <!-- Messages -->
      <template v-else>
        <ChatMessage
          v-for="(msg, i) in messages"
          :key="i"
          :role="msg.role"
          :content="msg.content"
          :loading="msg.loading"
          :products="msg.products"
        />
      </template>
    </div>
  </div>
</template>
