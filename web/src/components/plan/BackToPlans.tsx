import { ArrowLeft } from 'lucide-react'
import { Link } from 'react-router-dom'

/** Named, not just an arrow: it says where it goes before you commit to finding out. */
export function BackToPlans() {
  return (
    <Link
      to="/plans"
      className="group inline-flex w-fit items-center gap-1.5 rounded-md border border-line bg-surface px-2.5 py-1.5 text-2xs text-ink-2 shadow-e1 transition-colors hover:border-line-strong hover:bg-raised hover:text-ink"
    >
      <ArrowLeft className="size-3.5 transition-transform group-hover:-translate-x-0.5" aria-hidden />
      All plans
    </Link>
  )
}
