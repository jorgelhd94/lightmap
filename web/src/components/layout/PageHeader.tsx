import { Fragment, type ReactNode } from 'react'
import { Link } from 'react-router-dom'

import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'
import { Separator } from '@/components/ui/separator'
import { SidebarTrigger } from '@/components/ui/sidebar'

export interface Crumb {
  label: string
  to?: string
}

interface PageHeaderProps {
  crumbs: Crumb[]
  /** Whatever the page can act on from here — decisions, a New project button. */
  actions?: ReactNode
}

/**
 * One row across the top of every page: the sidebar toggle, then where you are, then what you can
 * do here. Sticky and blurred rather than filled, so it belongs to the page rather than sitting on
 * top of it as chrome.
 */
export function PageHeader({ crumbs, actions }: PageHeaderProps) {
  return (
    <header className="sticky top-0 z-30 flex h-14 shrink-0 items-center gap-2 border-b border-line bg-canvas/80 px-4 backdrop-blur">
      <SidebarTrigger className="-ml-1 text-ink-3 hover:text-ink" />
      <Separator orientation="vertical" className="mr-1 h-4 bg-line" />

      <Breadcrumb className="min-w-0 flex-1">
        <BreadcrumbList>
          {crumbs.map((crumb, i) => (
            <Fragment key={`${crumb.label}-${i}`}>
              {i > 0 && <BreadcrumbSeparator />}
              <BreadcrumbItem className="min-w-0">
                {crumb.to ? (
                  <BreadcrumbLink asChild className="text-ink-3 hover:text-ink">
                    <Link to={crumb.to}>{crumb.label}</Link>
                  </BreadcrumbLink>
                ) : (
                  <BreadcrumbPage className="truncate text-ink">{crumb.label}</BreadcrumbPage>
                )}
              </BreadcrumbItem>
            </Fragment>
          ))}
        </BreadcrumbList>
      </Breadcrumb>

      {actions}
    </header>
  )
}
