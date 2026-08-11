import type { Editor } from '@tiptap/react'
import { useEditorState } from '@tiptap/react'
import { TextSelection } from '@tiptap/pm/state'
import { BubbleMenu } from '@tiptap/react/menus'
import { Bold, Code, Italic, Link as LinkIcon, Strikethrough } from 'lucide-react'
import { useEffect, useState } from 'react'

import { HEADING_LEVELS } from '@/editor/schema'
import { LinkInput } from '@/editor/LinkInput'
import { ToolbarButton } from '@/editor/ToolbarButton'

const MARKS = [
  { name: 'bold', label: 'Bold', icon: Bold },
  { name: 'italic', label: 'Italic', icon: Italic },
  { name: 'strike', label: 'Strikethrough', icon: Strikethrough },
  { name: 'code', label: 'Inline code', icon: Code },
] as const

/**
 * What a reviewer reaches for with text already selected: the five inline marks and the three
 * heading levels. Marks are markdown on the wire, which is why there are exactly these five.
 */
export function SelectionToolbar({ editor }: { editor: Editor }) {
  const [linking, setLinking] = useState(false)

  // Subscribed, not read at render: nothing re-renders this component when the selection moves,
  // so asking the editor directly would leave every button showing the last selection's marks.
  const active = useEditorState({
    editor,
    selector: ({ editor: current }) => ({
      marks: MARKS.map((mark) => current.isActive(mark.name)),
      levels: HEADING_LEVELS.map((level) => current.isActive('heading', { level })),
      link: current.isActive('link'),
      href: String(current.getAttributes('link').href ?? ''),
    }),
  })

  // Moving the selection is leaving the link behind, so the input never outlives what it was for.
  useEffect(() => {
    const forget = () => setLinking(false)
    editor.on('selectionUpdate', forget)
    return () => {
      editor.off('selectionUpdate', forget)
    }
  }, [editor])

  const close = () => {
    setLinking(false)
    editor.chain().focus().run()
  }

  return (
    <BubbleMenu
      editor={editor}
      options={{ placement: 'top', offset: 8 }}
      // Only over selected text. A selected file map or divider spans a range too, and marks are
      // nothing it can wear — the toolbar would just sit on top of the block it cannot format.
      // A code block is text the reviewer wants left alone: a marked-up one would not round-trip.
      shouldShow={({ state, from, to }) =>
        from !== to &&
        state.selection instanceof TextSelection &&
        !state.selection.$from.parent.type.spec.code
      }
      className="flex items-center gap-0.5 rounded-lg border border-line bg-overlay p-1 shadow-lg"
    >
      {linking ? (
        <LinkInput
          href={active.href}
          onSubmit={(href) => {
            editor.chain().focus().extendMarkRange('link').setLink({ href }).run()
            setLinking(false)
          }}
          onRemove={() => {
            editor.chain().focus().extendMarkRange('link').unsetLink().run()
            setLinking(false)
          }}
          onCancel={close}
        />
      ) : (
        <>
          {MARKS.map((mark, index) => (
            <ToolbarButton
              key={mark.name}
              label={mark.label}
              icon={mark.icon}
              active={active.marks[index]}
              onClick={() => editor.chain().focus().toggleMark(mark.name).run()}
            />
          ))}

          <span aria-hidden className="mx-1 h-5 w-px bg-line" />

          {HEADING_LEVELS.map((level, index) => (
            <ToolbarButton
              key={level}
              label={`Heading ${index + 1}`}
              text={`H${index + 1}`}
              active={active.levels[index]}
              onClick={() => editor.chain().focus().toggleHeading({ level }).run()}
            />
          ))}

          <span aria-hidden className="mx-1 h-5 w-px bg-line" />

          <ToolbarButton
            label="Link"
            icon={LinkIcon}
            active={active.link}
            onClick={() => setLinking(true)}
          />
        </>
      )}
    </BubbleMenu>
  )
}
