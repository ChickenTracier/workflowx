import type { GPTProposal } from '~/types/playground'

export interface ToolEntry {
  name: string
  arguments: string
  result?: unknown
}

function parseValue(value: string): unknown {
  try {
    return JSON.parse(value)
  } catch {
    return undefined
  }
}

export function parseProposal(value?: string): GPTProposal | null {
  if (!value) return null
  const parsed = parseValue(value)
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) return null
  const proposal = parsed as GPTProposal
  return typeof proposal.message === 'string' ? proposal : null
}

export function messageText(message: { content: string; proposal?: string }): string {
  const proposal = parseProposal(message.proposal)
  if (proposal?.message) return proposal.message
  const embedded = parseProposal(message.content)
  return embedded?.message || message.content
}

export function parseTools(toolCalls?: string, toolResults?: string): ToolEntry[] {
  const calls = parseList(toolCalls)
  const results = parseList(toolResults)
  return calls.map((raw, index) => {
    const call = typeof raw === 'string' ? parseValue(raw) : raw
    const value = call as { function?: { name?: string; arguments?: string } }
    let parsedArguments = value?.function?.arguments || ''
    const argsValue = parseValue(parsedArguments)
    if (argsValue && typeof argsValue === 'object') parsedArguments = JSON.stringify(argsValue, null, 2)
    let result = results[index]
    if (typeof result === 'string') {
      const parsed = parseValue(result)
      if (parsed !== undefined) result = parsed
    }
    return { name: value?.function?.name || 'tool', arguments: parsedArguments, result }
  })
}

function parseList(value?: string): unknown[] {
  if (!value) return []
  const parsed = parseValue(value)
  return Array.isArray(parsed) ? parsed : []
}
