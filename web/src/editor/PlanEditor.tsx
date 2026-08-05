import { Placeholder } from '@tiptap/extensions'
import { EditorContent, useEditor, type Editor } from '@tiptap/react'
import { useCallback, useMemo, useRef } from 'react'

import type { Plan } from '@/api/types'
import { BlockGutter } from '@/editor/BlockGutter'
import { toProseMirror } from '@/editor/document'
import { planSchema } from '@/editor/schema'
import { SelectionToolbar } from '@/editor/SelectionToolbar'
import { SlashCommand } from '@/editor/slashCommand'
import { useSlashMenu } from '@/editor/SlashMenu'
import { useDocumentSave } from '@/editor/useDocumentSave'

export function PlanEditor({ plan, editable }: { plan: Plan; editable: boolean }) {
  // The save needs the editor to write minted ids back, and the editor needs the save on update.
  const instance = useRef<Editor | null>(null)
  const getEditor = useCallback(() => instance.current, [])
  const { onChange } = useDocumentSave(plan, getEditor)
  const { handlers, menu } = useSlashMenu()

  // Keyed on plan.id by the caller, so the content is built once and the cursor is never reset.
  const content = useMemo(() => toProseMirror(plan), [plan.id])

  const editor = useEditor({
    editable,
    immediatelyRender: true,
    extensions: [
      ...planSchema,
      SlashCommand.configure({ handlers }),
      Placeholder.configure({
        placeholder: ({ node, editor: current }) => {
          if (node.type.name === 'heading') return 'Heading'
          const around = current.state.selection.$from.node(-1)?.type.name
          if (around === 'callout') return 'The one thing they must not miss'
          if (around === 'risk') return 'A specific way this goes wrong'
          // Inside a list or a quote the hint is noise: the block is already the one you chose.
          return current.state.selection.$from.depth > 1 ? '' : "Type '/' for commands…"
        },
      }),
    ],
    content,
    editorProps: { attributes: { class: 'lm-doc' } },
    onCreate: ({ editor: created }) => {
      instance.current = created
    },
    onUpdate: ({ editor: updated }) => onChange(updated.getJSON()),
  })

  return (
    <>
      <EditorContent editor={editor} />
      {editor && editable && <SelectionToolbar editor={editor} />}
      {editor && editable && <BlockGutter editor={editor} />}
      {editable && menu}
    </>
  )
}
