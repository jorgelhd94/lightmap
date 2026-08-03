import { useCallback, useState } from 'react'
import { toast } from 'sonner'

import { fetchPlanMarkdown } from '@/api/client'

function slugify(title: string): string {
  const slug = title
    .toLowerCase()
    .normalize('NFD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '')
    .slice(0, 60)
  return `${slug.replace(/-$/, '') || 'plan'}.md`
}

/** Exports the plan as the markdown document the server renders, to copy or to keep. */
export function usePlanExport(planId: string, title: string) {
  const [pending, setPending] = useState(false)

  const run = useCallback(
    async (action: (markdown: string) => Promise<void> | void, done: string) => {
      setPending(true)
      try {
        await action(await fetchPlanMarkdown(planId))
        toast.success(done)
      } catch (error) {
        toast.error(error instanceof Error ? error.message : 'Export failed')
      } finally {
        setPending(false)
      }
    },
    [planId],
  )

  const copy = useCallback(
    () => run((markdown) => navigator.clipboard.writeText(markdown), 'Plan copied as markdown'),
    [run],
  )

  const download = useCallback(
    () =>
      run((markdown) => {
        const url = URL.createObjectURL(new Blob([markdown], { type: 'text/markdown' }))
        const link = document.createElement('a')
        link.href = url
        link.download = slugify(title)
        link.click()
        URL.revokeObjectURL(url)
      }, 'Plan downloaded'),
    [run, title],
  )

  return { copy, download, pending }
}
