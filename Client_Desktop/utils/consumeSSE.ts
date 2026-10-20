export async function consumeSSE(response: Response, receive: (event: string, data: Record<string, unknown>) => void) {
  if (!response.ok) {
    const problem = await response.json().catch(() => null)
    throw new Error(problem?.message || `HTTP ${response.status}`)
  }
  if (!response.body || !response.headers.get('content-type')?.includes('text/event-stream')) throw new Error('Expected a streaming response')
  const reader = response.body.getReader()
  const decoder = new TextDecoder()
  let buffer = ''
  let ended = false
  try {
    while (true) {
      const result = await reader.read()
      buffer = (buffer + decoder.decode(result.value, { stream: !result.done })).replace(/\r\n/g, '\n')
      let boundary: number
      while ((boundary = buffer.indexOf('\n\n')) >= 0) {
        const frame = buffer.slice(0, boundary)
        buffer = buffer.slice(boundary + 2)
        let event = 'message'
        const payload: string[] = []
        for (const line of frame.split('\n')) {
          if (line.startsWith('event:')) event = line.slice(6).trim()
          if (line.startsWith('data:')) payload.push(line.slice(5).trimStart())
        }
        if (payload.length) {
          const data: unknown = JSON.parse(payload.join('\n'))
          if (!data || typeof data !== 'object' || Array.isArray(data)) throw new Error('Invalid stream event')
          receive(event, data as Record<string, unknown>)
          if (event === 'done') ended = true
        }
      }
      if (result.done) break
      if (buffer.length > 4 * 1024 * 1024) throw new Error('Stream event is too large')
    }
    if (!ended) throw new Error('Streaming response ended unexpectedly')
  } finally { await reader.cancel().catch(() => {}); reader.releaseLock() }
}
