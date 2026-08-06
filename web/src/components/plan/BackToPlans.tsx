import { ArrowLeft } from 'lucide-react'
import { Link } from 'react-router-dom'

/** Named, not just an arrow: it says where it goes before you commit to finding out. */
export function BackToPlans() {
  return (
    <Link
      to="/plans"
      className="group -ml-2 inline-flex w-fit items-center gap-1.5 rounded-md px-2 py-1 text-2xs text-ink-3 transition-colors hover:bg-raised hover:text-ink-2"
    >
      <ArrowLeft className="size-3.5 transition-transform group-hover:-translate-x-0.5" aria-hidden />
      All plans
    </Link>
  )
}
