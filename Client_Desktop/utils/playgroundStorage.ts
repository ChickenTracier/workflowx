import type { PlaygroundDraft } from '../types/playground'

export function draftStorageKey(identity: string) {
  return `WorkflowX.Playground.v1:${identity}`
}

export function readDrafts(storage: Pick<Storage, 'getItem'>, identity: string): PlaygroundDraft[] {
  const raw = storage.getItem(draftStorageKey(identity))
  if (!raw) return []
  const drafts: unknown = JSON.parse(raw)
  if (!Array.isArray(drafts)) throw new Error('Invalid playground drafts')
  return drafts.map((value) => {
    if (!value || typeof value !== 'object' || typeof value.id !== 'string' || typeof value.title !== 'string'
      || typeof value.conversation_id !== 'string' || !Array.isArray(value.messages)
      || (value.workflow !== null && (typeof value.workflow !== 'object' || Array.isArray(value.workflow)))
      || !value.messages.every((turn: unknown) => turn && typeof turn === 'object' && 'role' in turn && 'content' in turn
        && (turn.role === 'user' || turn.role === 'assistant') && typeof turn.content === 'string')) {
      throw new Error('Invalid playground draft; original storage is retained')
    }
    return value as PlaygroundDraft
  })
}

export function writeDrafts(storage: Pick<Storage, 'setItem'>, identity: string, drafts: PlaygroundDraft[]) {
  storage.setItem(draftStorageKey(identity), JSON.stringify(drafts))
}
