import { FileQuestion } from 'lucide-react'
import { Link } from 'react-router-dom'

import { EmptyState } from '@/components/common/States'
import { Button } from '@/components/ui/button'

/** The plan id never reaches the reviewer: it means nothing to them and the way out does. */
export function MissingPlan() {
  return (
    <EmptyState
      icon={FileQuestion}
      title="This plan no longer exists"
      hint="It was deleted, or the link points at one that never did. Nothing was lost by opening it."
      action={
        <Button asChild variant="secondary" size="sm">
          <Link to="/plans">Back to all plans</Link>
        </Button>
      }
    />
  )
}
