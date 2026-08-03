import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { toast } from 'sonner'

import {
  useAddComment,
  useAnswerQuestion,
  useArchivePlan,
  useDecidePlan,
  useDeleteComment,
  useDeletePlan,
  useEditComment,
  usePlan,
  usePublishPlan,
  useResolveComment,
  useUnarchivePlan,
  useUpdateBlock,
} from '@/api/queries'
import type { Decision, PlanBlock } from '@/api/types'
import { BlockEditorDialog } from '@/components/blocks/editor/BlockEditorDialog'
import { anchorToComment, type CommentAnchor } from '@/components/comments/anchor'
import { CommentActionsProvider } from '@/components/comments/CommentActionsProvider'
import { CommentDialog } from '@/components/comments/CommentDialog'
import { ErrorState, Spinner } from '@/components/common/States'
import { DeletePlanDialog } from '@/components/plan/DeletePlanDialog'
import { PlanDocument } from '@/components/plan/PlanDocument'
import { PlanHeader } from '@/components/plan/PlanHeader'
import { PlanMarkdownEditor } from '@/components/plan/PlanMarkdownEditor'
import { ARCHIVED_HREF } from '@/hooks/usePlanFilters'

export function PlanDetailPage() {
  const { planId = '' } = useParams()
  const navigate = useNavigate()
  const { data: plan, isPending, error } = usePlan(planId)

  const [commenting, setCommenting] = useState<CommentAnchor | null>(null)
  const [editing, setEditing] = useState<PlanBlock | null>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const [editingMarkdown, setEditingMarkdown] = useState(false)

  const decide = useDecidePlan(planId)
  const publish = usePublishPlan(planId)
  const addComment = useAddComment(planId)
  const resolveComment = useResolveComment(planId)
  const editComment = useEditComment(planId)
  const deleteComment = useDeleteComment(planId)
  const answerQuestion = useAnswerQuestion(planId)
  const updateBlock = useUpdateBlock(planId)
  const archive = useArchivePlan(planId)
  const unarchive = useUnarchivePlan(planId)
  const remove = useDeletePlan(planId)

  if (isPending) return <Spinner label="Loading plan…" />
  if (error) return <ErrorState error={error} />
  if (!plan) return <ErrorState error={new Error('Plan not found')} />

  const mutating =
    decide.isPending ||
    publish.isPending ||
    addComment.isPending ||
    resolveComment.isPending ||
    editComment.isPending ||
    deleteComment.isPending ||
    answerQuestion.isPending ||
    updateBlock.isPending ||
    archive.isPending ||
    unarchive.isPending

  const mutationError =
    decide.error ??
    publish.error ??
    resolveComment.error ??
    editComment.error ??
    deleteComment.error ??
    answerQuestion.error ??
    archive.error ??
    unarchive.error

  const submitComment = (body: string) => {
    if (!commenting) return

    addComment.mutate(anchorToComment(plan, commenting, body), {
      onSuccess: () => {
        setCommenting(null)
        toast.success('Comment added')
      },
    })
  }

  const saveBlock = (blockId: string, payload: unknown) => {
    updateBlock.mutate(
      { blockId, payload },
      {
        onSuccess: () => {
          setEditing(null)
          toast.success('Block updated')
        },
      },
    )
  }

  const confirmDelete = () => {
    remove.mutate(undefined, {
      onSuccess: () => {
        setConfirmingDelete(false)
        navigate(ARCHIVED_HREF, { replace: true })
        toast.success('Plan deleted')
      },
    })
  }

  return (
    <div className="flex h-full flex-col">
      <PlanHeader
        plan={plan}
        pending={mutating}
        onPublish={() => publish.mutate()}
        onDecide={(decision: Decision) => decide.mutate(decision)}
        onComment={() => setCommenting({ kind: 'plan' })}
        unresolved={plan.comments.filter((comment) => !comment.resolved).length}
        onArchive={() =>
          archive.mutate(undefined, { onSuccess: () => toast.success('Plan archived') })
        }
        onUnarchive={() =>
          unarchive.mutate(undefined, { onSuccess: () => toast.success('Plan restored') })
        }
        onDelete={() => setConfirmingDelete(true)}
        onEditMarkdown={() => setEditingMarkdown(true)}
      />

      {mutationError && (
        <div className="shrink-0 px-6 py-2">
          <ErrorState error={mutationError} />
        </div>
      )}

      <div className="min-h-0 flex-1">
        <CommentActionsProvider
          actions={{
            pending: mutating,
            resolve: (commentId, reply) => resolveComment.mutate({ commentId, reply }),
            edit: (commentId, body) =>
              editComment.mutate(
                { commentId, body },
                { onSuccess: () => toast.success('Comment updated') },
              ),
            remove: (commentId) =>
              deleteComment.mutate(commentId, {
                onSuccess: () => toast.success('Comment deleted'),
              }),
          }}
        >
          <PlanDocument
            plan={plan}
            pending={mutating}
            onComment={setCommenting}
            onAnswer={(blockId, answer) => answerQuestion.mutate({ blockId, answer })}
            onEditBlock={setEditing}
          />
        </CommentActionsProvider>
      </div>

      <CommentDialog
        plan={plan}
        anchor={commenting}
        pending={addComment.isPending}
        error={addComment.error}
        onSubmit={submitComment}
        onClose={() => {
          addComment.reset()
          setCommenting(null)
        }}
      />

      <BlockEditorDialog
        block={editing}
        pending={updateBlock.isPending}
        error={updateBlock.error}
        onSave={saveBlock}
        onClose={() => {
          updateBlock.reset()
          setEditing(null)
        }}
      />

      <PlanMarkdownEditor
        planId={plan.id}
        open={editingMarkdown}
        onOpenChange={setEditingMarkdown}
      />

      <DeletePlanDialog
        title={plan.title}
        parts={[
          `${plan.steps.length} step${plan.steps.length === 1 ? '' : 's'}`,
          `${plan.blocks.length} block${plan.blocks.length === 1 ? '' : 's'}`,
          ...(plan.comments.length > 0
            ? [`${plan.comments.length} comment${plan.comments.length === 1 ? '' : 's'}`]
            : []),
        ]}
        open={confirmingDelete}
        pending={remove.isPending}
        error={remove.error}
        onConfirm={confirmDelete}
        onOpenChange={(open) => {
          if (!open) remove.reset()
          setConfirmingDelete(open)
        }}
      />
    </div>
  )
}
