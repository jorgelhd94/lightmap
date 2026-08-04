import type { BlockType } from '@/api/types'

/**
 * Every seed is valid by construction, so inserting from the slash menu can never produce a
 * document the server rejects. The domain revalidates the whole plan on every write.
 */
export function seedPayload(type: BlockType): unknown {
  switch (type) {
    case 'note':
      return { text: 'New note' }
    case 'heading':
      return { level: 2, text: 'New section' }
    case 'callout':
      return { tone: 'info', text: 'Something that must not be missed' }
    case 'risk':
      return { level: 'med', text: 'What could go wrong' }
    case 'open_question':
      return { q: 'What still needs deciding?' }
    case 'code':
      return { language: 'go', content: '// ...' }
    case 'diff':
      return { filename: 'path/to/file.go', patch: '--- a/path/to/file.go\n+++ b/path/to/file.go' }
    case 'diagram':
      return { kind: 'mermaid', source: 'flowchart TD\n  A["Start"] --> B["End"]' }
    case 'api_contract':
      return { method: 'GET', route: '/api/resource' }
    case 'data_model':
      return { name: 'NewModel', fields: [{ name: 'id', type: 'uuid', pk: true }] }
    case 'file_tree':
      return { entries: [{ path: 'internal/', kind: 'dir' }] }
    case 'file_map':
      return { modify: ['path/to/file.go'] }
    case 'flow_ref':
      return { entry: 'main', depth: 3 }
    default:
      return assertNever(type)
  }
}

function assertNever(type: never): never {
  throw new Error(`no seed payload for block type ${JSON.stringify(type)}`)
}
