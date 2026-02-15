<script setup>
import { ref, watch, onMounted, onUnmounted, nextTick } from 'vue'

const props = defineProps({
  disabled: { type: Boolean, default: false },
})
const emit = defineEmits(['send'])
const message = ref('')
const textarea = ref(null)

function send() {
  const text = message.value.trim()
  if (!text || props.disabled) return
  emit('send', text)
  message.value = ''
  if (textarea.value) {
    textarea.value.style.height = 'auto'
  }
  nextTick(() => {
    if (textarea.value) textarea.value.focus()
  })
}

function onKeydown(e) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    send()
  }
}

function onWindowFocus() {
  if (!props.disabled && textarea.value) textarea.value.focus()
}

onMounted(() => {
  if (textarea.value) textarea.value.focus()
  window.addEventListener('focus', onWindowFocus)
})

onUnmounted(() => {
  window.removeEventListener('focus', onWindowFocus)
})

watch(() => props.disabled, (disabled) => {
  if (!disabled) {
    nextTick(() => {
      if (textarea.value) textarea.value.focus()
    })
  }
})

function autoResize(e) {
  const el = e.target
  el.style.height = 'auto'
  el.style.height = Math.min(el.scrollHeight, 160) + 'px'
}
</script>

<template>
  <div class="border-t border-base-content/5 bg-base-300/60 backdrop-blur-lg p-3 sm:p-4 shrink-0">
    <form
      class="max-w-3xl mx-auto flex items-end gap-2 sm:gap-3"
      @submit.prevent="send"
    >
      <textarea
        ref="textarea"
        v-model="message"
        rows="1"
        placeholder="Scrivi un messaggio..."
        class="textarea textarea-bordered flex-1 min-h-[44px] max-h-[160px] resize-none text-sm leading-relaxed bg-base-200/50 focus:bg-base-200 transition-colors"
        :disabled="disabled"
        @keydown="onKeydown"
        @input="autoResize"
      />
      <button
        type="submit"
        class="btn btn-primary btn-square h-[44px] w-[44px] min-h-[44px] shrink-0"
        :disabled="disabled || !message.trim()"
      >
        <svg
          xmlns="http://www.w3.org/2000/svg"
          class="w-5 h-5"
          viewBox="0 0 20 20"
          fill="currentColor"
        >
          <path d="M3.105 2.288a.75.75 0 0 0-.826.95l1.414 4.926A1.5 1.5 0 0 0 5.135 9.25h6.115a.75.75 0 0 1 0 1.5H5.135a1.5 1.5 0 0 0-1.442 1.086l-1.414 4.926a.75.75 0 0 0 .826.95 28.897 28.897 0 0 0 15.293-7.155.75.75 0 0 0 0-1.114A28.897 28.897 0 0 0 3.105 2.288Z" />
        </svg>
      </button>
    </form>
    <p class="text-center text-[11px] text-base-content/25 mt-2 select-none">
      Shift+Enter per andare a capo
    </p>
  </div>
</template>
