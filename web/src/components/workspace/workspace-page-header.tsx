"use client"

import type { ReactNode } from "react"
import { ChevronRightIcon } from "lucide-react"

import { cn } from "@/lib/utils"

export function WorkspaceTopBar({
  section,
  page,
  onSection,
  children,
}: {
  section: string
  page?: ReactNode
  onSection?: () => void
  children?: ReactNode
}) {
  const yieldsToPage = Boolean(page) && typeof page !== "string"
  return (
    <header className="flex min-h-12 shrink-0 items-center justify-between gap-3 border-b px-4 py-1.5">
      <nav aria-label="Current location" className="min-w-0 flex-1 text-xs">
        <ol className="flex min-w-0 items-center gap-2">
          <li className={cn("shrink-0", yieldsToPage && "max-sm:hidden")}>
            {page && onSection ? (
              <button type="button" onClick={onSection} className="rounded-sm text-muted-foreground hover:text-foreground focus-visible:outline-2 focus-visible:outline-ring">{section}</button>
            ) : <span aria-current={page ? undefined : "page"} className={page ? "text-muted-foreground" : "font-medium"}>{section}</span>}
          </li>
          {page && (
            <li className="flex min-w-0 items-center gap-2">
              <ChevronRightIcon aria-hidden="true" className={cn("size-3 shrink-0 text-muted-foreground", yieldsToPage && "max-sm:hidden")} />
              {typeof page === "string" ? (
                <span aria-current="page" className="truncate font-medium">{page}</span>
              ) : (
                <div aria-current="page" className="min-w-0">{page}</div>
              )}
            </li>
          )}
        </ol>
      </nav>
      {children}
    </header>
  )
}

export function WorkspacePageHeader({
  titleID,
  title,
  detail,
  children,
}: {
  titleID?: string
  title: string
  detail?: ReactNode
  children?: ReactNode
}) {
  return (
    <header className="flex h-12 min-w-0 shrink-0 items-center gap-3 px-4 sm:px-6">
      <div className="flex min-w-0 flex-1 items-center gap-2 text-base md:text-sm">
        <h1 id={titleID} className="shrink-0 font-medium tracking-tight">
          {title}
        </h1>
        {detail && <p className="min-w-0 truncate text-muted-foreground">{detail}</p>}
      </div>
      {children}
    </header>
  )
}
