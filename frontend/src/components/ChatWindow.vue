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
          <!-- Sparkle icon -->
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
              <path d="M9.813 15.904 9 18.75l-.813-2.846a4.5 4.5 0 0 0-3.09-3.09L2.25 12l2.846-.813a4.5 4.5 0 0 0 3.09-3.09L9 5.25l.813 2.846a4.5 4.5 0 0 0 3.09 3.09L15.75 12l-2.846.813a4.5 4.5 0 0 0-3.09 3.09ZM18.259 8.715 18 9.75l-.259-1.035a3.375 3.375 0 0 0-2.455-2.456L14.25 6l1.036-.259a3.375 3.375 0 0 0 2.455-2.456L18 2.25l.259 1.035a3.375 3.375 0 0 0 2.455 2.456L21.75 6l-1.036.259a3.375 3.375 0 0 0-2.455 2.456ZM16.894 20.567 16.5 21.75l-.394-1.183a2.25 2.25 0 0 0-1.423-1.423L13.5 18.75l1.183-.394a2.25 2.25 0 0 0 1.423-1.423l.394-1.183.394 1.183a2.25 2.25 0 0 0 1.423 1.423l1.183.394-1.183.394a2.25 2.25 0 0 0-1.423 1.423Z" />
            </svg>
          </div>

          <h2 class="text-xl font-semibold text-base-content mb-2">
            Ciao! Come posso aiutarti?
          </h2>
          <p class="text-sm text-base-content/50 text-center max-w-sm mb-8">
            Sono il tuo assistente shopping AI. Posso cercare prodotti, confrontare prezzi e gestire le tue prenotazioni.
          </p>

          <!-- Suggestion chips -->
          <div class="flex flex-wrap justify-center gap-2">
            <div class="badge badge-lg badge-ghost gap-1.5 cursor-default">
              <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M9 3.5a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11ZM2 9a7 7 0 1 1 12.452 4.391l3.328 3.329a.75.75 0 1 1-1.06 1.06l-3.329-3.328A7 7 0 0 1 2 9Z" clip-rule="evenodd" />
              </svg>
              Cerca prodotti
            </div>
            <div class="badge badge-lg badge-ghost gap-1.5 cursor-default">
              <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5" viewBox="0 0 20 20" fill="currentColor">
                <path d="M10.75 10.818v2.614A3.13 3.13 0 0 0 11.888 13a3.13 3.13 0 0 0 2.362-.955l2.382-2.382a3.13 3.13 0 0 0 0-4.424 3.13 3.13 0 0 0-4.424 0l-.328.328a.75.75 0 0 0 1.06 1.06l.328-.328a1.625 1.625 0 0 1 2.304 0 1.625 1.625 0 0 1 0 2.303l-2.382 2.382a1.625 1.625 0 0 1-2.303 0 .75.75 0 0 0-1.06 1.06 3.13 3.13 0 0 0 .687.464ZM9.25 9.182V6.568A3.13 3.13 0 0 0 8.112 7a3.13 3.13 0 0 0-2.362.955L3.368 10.337a3.13 3.13 0 0 0 0 4.424 3.13 3.13 0 0 0 4.424 0l.328-.328a.75.75 0 0 0-1.06-1.06l-.328.328a1.625 1.625 0 0 1-2.304 0 1.625 1.625 0 0 1 0-2.303l2.382-2.382a1.625 1.625 0 0 1 2.303 0 .75.75 0 0 0 1.06-1.06 3.13 3.13 0 0 0-.687-.464Z" />
              </svg>
              Confronta prezzi
            </div>
            <div class="badge badge-lg badge-ghost gap-1.5 cursor-default">
              <svg xmlns="http://www.w3.org/2000/svg" class="w-3.5 h-3.5" viewBox="0 0 20 20" fill="currentColor">
                <path fill-rule="evenodd" d="M6 3.75A2.75 2.75 0 0 1 8.75 1h2.5A2.75 2.75 0 0 1 14 3.75v.443c.572.055 1.14.122 1.706.2C17.053 4.582 18 5.75 18 7.07v3.469c0 1.126-.694 2.191-1.83 2.54-1.952.599-4.024.921-6.17.921s-4.219-.322-6.17-.921C2.694 12.73 2 11.665 2 10.539V7.07c0-1.321.947-2.489 2.294-2.676A41.047 41.047 0 0 1 6 4.193V3.75Zm6.5 0v.325a41.622 41.622 0 0 0-5 0V3.75c0-.69.56-1.25 1.25-1.25h2.5c.69 0 1.25.56 1.25 1.25ZM10 10a1 1 0 0 0-1 1v.01a1 1 0 0 0 1 1h.01a1 1 0 0 0 1-1V11a1 1 0 0 0-1-1H10Z" clip-rule="evenodd" />
                <path d="M3 15.055v-.684c.126.053.255.1.39.142 2.092.642 4.313.987 6.61.987 2.297 0 4.518-.345 6.61-.987.135-.041.264-.089.39-.142v.684c0 1.347-.985 2.53-2.363 2.686a41.454 41.454 0 0 1-9.274 0C3.985 17.585 3 16.402 3 15.055Z" />
              </svg>
              Gestisci ordini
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
