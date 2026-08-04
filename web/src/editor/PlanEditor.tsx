import type { JSONContent } from '@tiptap/core'
import { Dropcursor, Gapcursor, UndoRedo } from '@tiptap/extensions'
import { EditorContent, useEditor } from '@tiptap/react'
import { useEffect, useMemo, useRef } from 'react'

import type { Plan } from '@/api/types'
import { documentOf } from '@/editor/fromPlan'
import { PlanKeymap } from '@/editor/keymap'
import { inlineMarks } from '@/editor/markdown'
import { editingNodes, planNodes } from '@/editor/schema'

interface PlanEditorProps {
  plan: Plan
  editable: boolean
  onStructureChange: (doc: JSONContent) => void
}

/**
 * One instance for both modes. Reading mode registers no editing extensions at all, so a plan
 * being read pays for none of them.
 */
export function PlanEditor({ plan, editable, onStructureChange }: PlanEditorProps) {
  const content = useMemo(() => documentOf(plan, editable), [plan, editable])
  const applying = useRef(false)

  const editor = useEditor(
    {
      editable,
      immediatelyRender: true,
      // Reading mode registers none of these: a plan being read cannot be dragged or undone.
      extensions: editable
        ? [
            ...planNodes,
            ...editingNodes,
            ...inlineMarks,
            Dropcursor.configure({ width: 2, class: 'lm-dropcursor' }),
            Gapcursor,
            UndoRedo,
            PlanKeymap,
          ]
        : planNodes,
      content,
      editorProps: { attributes: { class: 'lm-doc' } },
      onUpdate: ({ editor: instance }) => {
        if (applying.current) return
        onStructureChange(instance.getJSON())
      },
    },
    [plan.id],
  )

  // The server is the source of truth for content; only replace when it really differs.
  useEffect(() => {
    if (!editor) return
    if (JSON.stringify(editor.getJSON()) === JSON.stringify(content)) return
    applying.current = true
    editor.commands.setContent(content, { emitUpdate: false })
    applying.current = false
  }, [editor, content])

  return <EditorContent editor={editor} />
}
