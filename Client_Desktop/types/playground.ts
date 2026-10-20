export interface PromptNode {
  class_type: string
  inputs: Record<string, unknown>
}

export interface NodeDefinition {
  display_name?: string
  description?: string
  input: Record<string, Record<string, unknown[]>>
  output: string[]
  output_name?: string[]
}

export interface GraphSnapshot {
  workflow: Record<string, unknown>
  prompt: Record<string, PromptNode>
  selected: string[]
  revision: string
  execution_error?: unknown
  draft_id?: string
  export_workflow?: Record<string, unknown>
  frontend_version?: string
}

export interface GraphOperation {
  op: 'add_node' | 'remove_node' | 'set_widget' | 'connect' | 'disconnect'
  node_id: string
  class_type?: string
  widget_name?: string
  value?: unknown
  from_id?: string
  output?: number
  input?: string
}

export interface GPTProposal {
  action: string
  base_revision: string
  message: string
  workflow?: Record<string, PromptNode>
  operations?: GraphOperation[]
  diagnostics?: { severity: string; node_id?: string; widget_name?: string; message: string }[]
}

export interface ChatMessage {
  role: 'user' | 'assistant'
  content: string
}

export interface PlaygroundDraft {
  id: string
  title: string
  workflow: Record<string, unknown> | null
  updated_at: string
  messages: ChatMessage[]
  conversation_id: string
  backend_url?: string
  connection_mode?: 'direct' | 'proxy'
}
