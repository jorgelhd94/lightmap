import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { useParams } from 'react-router-dom'
import { toast } from 'sonner'

import { isNotFound } from '@/api/client'
import { usePlan, useUpdatePlanDetails } from '@/api/queries'
import type { Plan } from '@/api/types'
import { ErrorState, Spinner } from '@/components/common/States'
import { PageHeader } from '@/components/layout/PageHeader'
import { BlockExportDialog } from '@/components/plan/BlockExportDialog'
import { changedBlockIds, WhatChanged } from '@/components/plan/changes/WhatChanged'
import { PlanBrief } from '@/components/plan/PlanBrief'
import { BlockThread } from '@/components/plan/comments/BlockThread'
import { CommentsPanel, openCountsByBlock, outdatedBlocks } from '@/components/plan/comments/CommentsPanel'
import { useCommentActions } from '@/components/plan/comments/useCommentActions'
import { MissingPlan } from '@/components/plan/MissingPlan'
import { PlanOutline } from '@/components/plan/PlanOutline'
import { PlanToolbar } from '@/components/plan/PlanToolbar'
import { ProseField } from '@/components/plan/ProseField'
import { StalePlanBanner } from '@/components/plan/StalePlanBanner'
import { markChanged } from '@/editor/changedBlocks'
import { CommentRail } from '@/editor/CommentRail'
import { PlanEditor, usePlanEditor } from '@/editor/PlanEditor'
import { labelsById } from '@/lib/blockLabel'

interface PlanFrameProps {
  children: ReactNode
  aside?: ReactNode
  toolbar?: ReactNode
  panel?: ReactNode
  title?: string
  lang?: string
}

/**
 * Every state of this page sits in the same reading column, so none of them is full-bleed. The
 * column keeps its measure whatever the viewport does; the aside takes the space beside it and
 * takes none at all when it has nothing to show.
 */
function PlanFrame({ children, aside, toolbar, panel, title, lang }: PlanFrameProps) {
  return (
    // The panel is its own column with its own scroll, so reading the thread never moves the plan.
    <div className="flex h-full bg-canvas">
      <div className="flex min-w-0 flex-1 flex-col">
        {/* Sticky, so a decision is one click away from anywhere in a long plan. */}
        <PageHeader
          crumbs={[{ label: 'Plans', to: '/plans' }, { label: title ?? 'Plan' }]}
          actions={toolbar}
        />

        {/* items-start, or the article is stretched to the viewport and its own bottom padding
            lands inside that box instead of below the content that overflows it. */}
        <div className="flex min-h-0 w-full flex-1 items-start justify-center gap-10 overflow-y-auto px-6">
          <article className="w-full min-w-0 max-w-doc pb-32 pt-4" lang={lang}>
            {children}
          </article>
          {aside}
        </div>
      </div>
      {panel}
    </div>
  )
}

export function PlanDetailPage() {
  const { planId = '' } = useParams()
  const { data: plan, isPending, error, refetch, isRefetching } = usePlan(planId)
  // Bumped to rebuild the document from fresh data; the id alone keeps a stale one mounted.
  const [epoch, setEpoch] = useState(0)

  if (isPending) {
    return (
      <PlanFrame>
        <Spinner label="Loading the plan" />
      </PlanFrame>
    )
  }
  if (error) {
    return <PlanFrame>{isNotFound(error) ? <MissingPlan /> : <ErrorState error={error} />}</PlanFrame>
  }

  // Keyed on the plan so switching plans builds a new editor rather than re-feeding the old one.
  return (
    <PlanView
      key={`${plan.id}:${epoch}`}
      plan={plan}
      reloading={isRefetching}
      // Refetched first: on a 409 the cache itself may still be the older version.
      onReload={() => void refetch().then(() => setEpoch((n) => n + 1))}
    />
  )
}

/** One block's conversation, open ones first — a resolved thread is history, not the ask. */
function threadFor(plan: Plan, blockId: string) {
  return [...plan.comments]
    .filter((comment) => comment.blockId === blockId)
    .sort((a, b) => Number(a.resolved) - Number(b.resolved) || a.createdAt.localeCompare(b.createdAt))
}

interface PlanViewProps {
  plan: Plan
  reloading: boolean
  onReload: () => void
}

function PlanView({ plan, reloading, onReload }: PlanViewProps) {
  const details = useUpdatePlanDetails(plan.id)
  const editable = plan.actions.canEditBlocks
  const { editor, menu, saveState, documentRevision } = usePlanEditor(plan, editable)
  const actions = useCommentActions(plan.id)

  // The refetch on window focus keeps `plan` fresh while the document keeps what it was built
  // from; a 409 says the server is ahead even before any refetch has seen it.
  const documentStale = saveState === 'stale' || plan.revision > documentRevision()

  const [commentsOpen, setCommentsOpen] = useState(false)
  const [target, setTarget] = useState<string | null>(null)
  const [exporting, setExporting] = useState<{ card: HTMLElement; label: string } | null>(null)

  const labels = useMemo(() => labelsById(plan.blocks), [plan.blocks])
  const counts = useMemo(() => openCountsByBlock(plan.comments), [plan.comments])
  const stale = useMemo(() => outdatedBlocks(plan.comments), [plan.comments])
  const touched = useMemo(() => changedBlockIds(plan.changes), [plan.changes])
  // No block is not a missing block: the domain anchors a comment to one or to the plan itself.
  const describe = (blockId: string) =>
    blockId ? (labels[blockId] ?? 'a block that is gone') : 'the plan as a whole'

  // The marks are the API's answer, not the document's, so they are pushed in rather than derived.
  useEffect(() => {
    if (editor) markChanged(editor, touched)
  }, [editor, touched])

  // The thread opens beside the block, not in the panel: a comment is about something, and the
  // something has to stay on screen. An empty id is the popover asking to be dismissed.
  const pick = (blockId: string) => {
    if (!blockId) return setTarget(null)
    // Reaching for the tab is asking to work on this block, so browsing gets out of the way
    // rather than drawing the same thread a second time behind the card.
    setCommentsOpen(false)
    setTarget((current) => (current === blockId ? null : blockId))
  }

  const domOf = (blockId: string): HTMLElement | null => {
    if (!editor) return null
    let found: HTMLElement | null = null
    editor.state.doc.forEach((node, pos) => {
      if (found || String(node.attrs?.blockId ?? '') !== blockId) return
      const dom = editor.view.nodeDOM(pos)
      if (dom instanceof HTMLElement) found = dom
    })
    return found
  }

  const jumpTo = (blockId: string) =>
    domOf(blockId)?.scrollIntoView({ behavior: 'smooth', block: 'center' })

  const exportBlock = (blockId: string) => {
    const dom = domOf(blockId)
    // The card sits inside the node view's wrapper; its margin belongs to the document, not the shot.
    const wrapper = dom?.matches('[data-plan-block]') ? dom : (dom?.querySelector('[data-plan-block]') ?? dom)
    const card = wrapper?.firstElementChild ?? wrapper
    if (card instanceof HTMLElement) setExporting({ card, label: describe(blockId) })
  }

  const save = (patch: { title?: string; summary?: string }) =>
    details.mutate(patch, { onError: (e) => toast.error(e instanceof Error ? e.message : 'Could not save') })

  return (
    <PlanFrame
      lang={plan.language}
      title={plan.title}
      toolbar={
        <PlanToolbar
          plan={plan}
          commentsOpen={commentsOpen}
          onToggleComments={() => setCommentsOpen((open) => !open)}
        />
      }
      // Two panels competing for the right margin is worse than either; the thread wins while open.
      aside={!commentsOpen && editor && <PlanOutline editor={editor} />}
      panel={
        commentsOpen && (
          <CommentsPanel
            plan={plan}
            active={target}
            describe={describe}
            actions={actions}
            onClose={() => setCommentsOpen(false)}
            onFocusBlock={(blockId) => {
              jumpTo(blockId)
              setTarget(blockId)
            }}
          />
        )
      }
    >
      {documentStale && <StalePlanBanner reloading={reloading} onReload={onReload} />}

      <WhatChanged changes={plan.changes} describe={describe} onJump={jumpTo} />

      <ProseField
        value={plan.title}
        editable={editable}
        placeholder="Untitled plan"
        maxLength={200}
        className="text-[1.875rem] font-semibold leading-[1.2] tracking-[-0.021em] text-ink"
        onSave={(title) => title && save({ title })}
      />
      <ProseField
        value={plan.summary}
        editable={editable}
        placeholder="The problem and the outcome, in two or three sentences"
        maxLength={500}
        className="mt-3 text-[1.0625rem] leading-[1.7] text-ink-2"
        onSave={(summary) => save({ summary })}
      />

      <PlanBrief
        blocks={plan.blocks}
        onJumpToQuestions={() => {
          const first = plan.blocks.find((block) => block.type === 'open_question')
          if (first) jumpTo(first.id)
        }}
      />

      <hr className="my-8 border-line" />

      {/* One positioned box for both, so the rail overlays the document without living inside
          the DOM ProseMirror owns. */}
      <div className="relative">
      <PlanEditor editor={editor} menu={menu} editable={editable} />

      {editor && (
        <CommentRail
          editor={editor}
          counts={counts}
          outdated={stale}
          active={target}
          // One surface at a time: with the panel open the same thread would be drawn twice.
          floating={!commentsOpen}
          onPick={pick}
          onExport={exportBlock}
        >
          {target && (
            <BlockThread
              blockId={target}
              comments={threadFor(plan, target)}
              where={describe(target)}
              actions={actions}
              onDone={() => setTarget(null)}
            />
          )}
        </CommentRail>
      )}
      </div>

      <BlockExportDialog
        card={exporting?.card ?? null}
        label={exporting?.label ?? ''}
        onClose={() => setExporting(null)}
      />
    </PlanFrame>
  )
}
