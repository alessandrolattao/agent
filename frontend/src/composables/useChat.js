import { ref } from 'vue'

export function useChat() {
  const messages = ref([])
  const isLoading = ref(false)
  let ws = null

  function connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/api/chat/ws`

    ws = new WebSocket(wsUrl)

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data)

      if (data.type === 'message' || data.type === 'stream') {
        // Replace loading message with response
        const lastMsg = messages.value[messages.value.length - 1]
        if (lastMsg && lastMsg.role === 'assistant' && lastMsg.loading) {
          lastMsg.content = data.content
          lastMsg.loading = false
        } else {
          messages.value.push({ role: 'assistant', content: data.content })
        }
        isLoading.value = false
      }

      if (data.type === 'error') {
        messages.value.push({ role: 'assistant', content: `Errore: ${data.content}` })
        isLoading.value = false
      }
    }

    ws.onclose = () => {
      setTimeout(connect, 3000) // Reconnect after 3s
    }
  }

  function send(text) {
    if (!ws || ws.readyState !== WebSocket.OPEN) return

    messages.value.push({ role: 'user', content: text })
    messages.value.push({ role: 'assistant', content: '...', loading: true })
    isLoading.value = true

    ws.send(JSON.stringify({ type: 'message', content: text }))
  }

  function disconnect() {
    if (ws) ws.close()
  }

  return { messages, isLoading, connect, send, disconnect }
}
