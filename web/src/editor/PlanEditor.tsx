import { Placeholder } from '@tiptap/extensions'
import { EditorContent, useEditor, type Editor } from '@tiptap/react'
import type { ReactNode } from 'react'
import { useCallback, useEffect, useMemo, useRef } from 'react'

import type { Plan } from '@/api/types'
import { BlockGutter } from '@/editor/BlockGutter'
import { toProseMirror } from '@/editor/document'
import { planSchema } from '@/editor/schema'
import { SelectionToolbar } from '@/editor/SelectionToolbar'
import { SlashCommand } from '@/editor/slashCommand'
import { useSlashMenu } from '@/editor/SlashMenu'
import { useDocumentSave, type SaveState } from '@/editor/useDocumentSave'

interface PlanEditorHandle {
  editor: Editor | null
  menu: ReactNode
  saveState: SaveState
  /** The revision the document on screen was built from, for the page to hold against refetches. */
  documentRevision: () => number
}

/**
 * The editor lives here but is owned by the page, because the outline beside the document reads
 * the same instance: it lists the headings the document has right now, not the ones it was saved
 * with.
 */
export function usePlanEditor(plan: Plan, editable: boolean): PlanEditorHandle {
  // The save needs the editor to write minted ids back, and the editor needs the save on update.
  const instance = useRef<Editor | null>(null)
  const getEditor = useCallback(() => instance.current, [])
  const { state, onChange, documentRevision } = useDocumentSave(plan, getEditor)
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

  // Approving freezes the plan under an open document; useEditor does not re-read this option.
  useEffect(() => {
    editor?.setEditable(editable)
  }, [editor, editable])

  return { editor, menu: editable ? menu : null, saveState: state, documentRevision }
}

interface PlanEditorProps {
  editor: Editor | null
  menu: ReactNode
  editable: boolean
}

export function PlanEditor({ editor, menu, editable }: PlanEditorProps) {
  return (
    <>
      <EditorContent editor={editor} />
      {editor && editable && <SelectionToolbar editor={editor} />}
      {editor && editable && <BlockGutter editor={editor} />}
      {menu}
    </>
  )
}
