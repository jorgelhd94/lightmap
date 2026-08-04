import type { ChangeKind, PlanChange } from '@/api/types'
import { BLOCK_META } from '@/lib/blockMeta'

const KIND_LABEL: Record<ChangeKind, string> = {
  plan_edited: 'Plan',
  step_added: 'Step added',
  step_edited: 'Step',
  step_removed: 'Step removed',
  block_added: 'Added',
  block_edited: 'Rewritten',
  block_removed: 'Removed',
  block_moved: 'Moved',
  block_reordered: 'Reordered',
  block_retyped: 'Now a',
  step_reordered: 'Step moved',
}

export function changeTone(kind: ChangeKind): 'added' | 'removed' | 'edited' | 'moved' {
  if (kind === 'step_added' || kind === 'block_added') return 'added'
  if (kind === 'step_removed' || kind === 'block_removed') return 'removed'
  if (kind === 'block_moved' || kind === 'block_reordered' || kind === 'step_reordered') return 'moved'
  return 'edited'
}

export function changeLabel(change: PlanChange): string {
  if (change.blockType) return `${KIND_LABEL[change.kind]} ${BLOCK_META[change.blockType].label}`
  if (change.field) return `${KIND_LABEL[change.kind]} ${change.field}`
  return KIND_LABEL[change.kind]
}

export function changeTarget(change: PlanChange): string {
  return change.stepTitle || 'Overview'
}

/** Steps the reviewer has not seen in this shape, so the UI can mark them without re-reading. */
export function changedStepIds(changes: PlanChange[]): Set<string> {
  return new Set(changes.map((change) => change.stepId).filter((id): id is string => Boolean(id)))
}

export function changedBlockIds(changes: PlanChange[]): Set<string> {
  return new Set(
    changes
      .filter(
        (change) =>
          change.kind === 'block_added' ||
          change.kind === 'block_edited' ||
          change.kind === 'block_retyped',
      )
      .map((change) => change.blockId)
      .filter((id): id is string => Boolean(id)),
  )
}
