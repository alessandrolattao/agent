<script setup>
import { ref } from 'vue'

const props = defineProps({
  disabled: { type: Boolean, default: false },
})
const emit = defineEmits(['send'])
const message = ref('')

function send() {
  const text = message.value.trim()
  if (!text || props.disabled) return
  emit('send', text)
  message.value = ''
}
</script>

<template>
  <form
    class="flex gap-2 p-4 bg-base-200"
    @submit.prevent="send"
  >
    <input
      v-model="message"
      type="text"
      placeholder="Scrivi un messaggio..."
      class="input input-bordered flex-1"
      :disabled="disabled"
    >
    <button
      type="submit"
      class="btn btn-primary"
      :disabled="disabled || !message.trim()"
    >
      Invia
    </button>
  </form>
</template>
