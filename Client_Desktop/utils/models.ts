import type { MissingModel } from '../types/playground'

export interface ModelBinding {
  nodeId: string | number
  widgetName: string
  name: string
  directory?: string
}

export interface ModelFileCandidate {
  id?: number
  name?: string
  primary?: boolean
}

export function modelBaseName(value?: string) {
  return (value || '').replace(/\\/g, '/').split('/').pop()?.toLowerCase() || ''
}

export function civitaiVersionId(url?: string) {
  const match = (url || '').match(/\/api\/download\/models\/(\d+)/)
  return match ? Number(match[1]) : 0
}

export function matchingBindings(bindings: ModelBinding[], missing: Pick<MissingModel, 'name' | 'file_name'>) {
  const names = new Set([modelBaseName(missing.name), modelBaseName(missing.file_name)].filter(Boolean))
  return bindings.filter(binding => names.has(modelBaseName(binding.name)))
}

export function pickModelFile<T extends ModelFileCandidate>(files: T[], names: string[]): T | undefined {
  const wanted = new Set(names.map(modelBaseName).filter(Boolean))
  return files.find(file => Boolean(file.name) && wanted.has(modelBaseName(file.name)))
    || files.find(file => file.primary)
    || files[0]
}
