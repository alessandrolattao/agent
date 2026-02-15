import { ref } from 'vue'

export function useChat() {
  const messages = ref([])
  const isLoading = ref(false)
  const isConnected = ref(false)
  let ws = null
  let reconnectTimer = null

  function connect() {
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/api/chat/ws`

    ws = new WebSocket(wsUrl)

    ws.onopen = () => {
      isConnected.value = true
    }

    ws.onmessage = (event) => {
      const data = JSON.parse(event.data)

      if (data.type === 'message' || data.type === 'stream') {
        const lastMsg = messages.value[messages.value.length - 1]
        if (lastMsg && lastMsg.role === 'assistant' && lastMsg.loading) {
          lastMsg.content = data.content
          lastMsg.products = data.products || null
          lastMsg.loading = false
        } else {
          messages.value.push({ role: 'assistant', content: data.content, products: data.products || null })
        }
        isLoading.value = false
      }

      if (data.type === 'error') {
        const lastMsg = messages.value[messages.value.length - 1]
        if (lastMsg && lastMsg.role === 'assistant' && lastMsg.loading) {
          lastMsg.content = `Errore: ${data.content}`
          lastMsg.loading = false
        } else {
          messages.value.push({ role: 'assistant', content: `Errore: ${data.content}` })
        }
        isLoading.value = false
      }
    }

    ws.onclose = () => {
      isConnected.value = false
      reconnectTimer = setTimeout(connect, 3000)
    }

    ws.onerror = () => {
      isConnected.value = false
    }
  }

  function send(text) {
    if (!ws || ws.readyState !== WebSocket.OPEN) return

    messages.value.push({ role: 'user', content: text })
    messages.value.push({ role: 'assistant', content: '', loading: true })
    isLoading.value = true

    ws.send(JSON.stringify({ type: 'message', content: text }))
  }

  function reset() {
    if (reconnectTimer) clearTimeout(reconnectTimer)
    if (ws) ws.close()
    messages.value = []
    isLoading.value = false
    connect()
  }

  function disconnect() {
    if (reconnectTimer) clearTimeout(reconnectTimer)
    if (ws) ws.close()
  }

  return { messages, isLoading, isConnected, connect, send, disconnect, reset }
}
