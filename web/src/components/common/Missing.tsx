import { Waypoints } from 'lucide-react'
import { Link } from 'react-router-dom'

import { isNotFound } from '@/api/client'
import { EmptyState, ErrorState } from '@/components/common/States'
import { PageHeader } from '@/components/layout/PageHeader'
import { Button } from '@/components/ui/button'

/**
 * A trace is re-recorded rather than edited, so the old one is deleted and a link to it stops
 * working. That is an expected answer and has to read like one — before this it reached the
 * reader as an internal error, which says the product is broken rather than the link.
 */
export function Missing({ kind, error }: { kind: 'flow' | 'lifecycle'; error: unknown }) {
  return (
    <div className="flex h-full flex-col">
      <PageHeader crumbs={[{ label: 'Flows', to: '/flows' }, { label: 'Not found' }]} />
      <div className="mx-auto w-full max-w-3xl px-6 pt-16">
        {isNotFound(error) ? (
          <EmptyState
            icon={Waypoints}
            title={`This ${kind} is gone`}
            hint="A trace is re-recorded rather than edited, so an older one is deleted when it is replaced. Its replacement is in the list."
            action={
              <Button asChild variant="outline">
                <Link to="/flows">See what is traced</Link>
              </Button>
            }
          />
        ) : (
          <ErrorState error={error} />
        )}
      </div>
    </div>
  )
}
