import { Placeholder } from '@tiptap/extensions'
import { EditorContent, useEditor, type Editor } from '@tiptap/react'
import { useCallback, useMemo, useRef } from 'react'

import type { Plan } from '@/api/types'
import { BlockGutter } from '@/editor/BlockGutter'
import { toProseMirror } from '@/editor/document'
import { planSchema } from '@/editor/schema'
import { useDocumentSave } from '@/editor/useDocumentSave'

export function PlanEditor({ plan, editable }: { plan: Plan; editable: boolean }) {
  // The save needs the editor to write minted ids back, and the editor needs the save on update.
  const instance = useRef<Editor | null>(null)
  const getEditor = useCallback(() => instance.current, [])
  const { onChange } = useDocumentSave(plan, getEditor)

  // Keyed on plan.id by the caller, so the content is built once and the cursor is never reset.
  const content = useMemo(() => toProseMirror(plan), [plan.id])

  const editor = useEditor({
    editable,
    immediatelyRender: true,
    extensions: [
      ...planSchema,
      Placeholder.configure({
        placeholder: ({ node }) =>
          node.type.name === 'heading' ? 'Heading' : 'Write something, or press Enter',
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
      {editor && editable && <BlockGutter editor={editor} />}
    </>
  )
}
