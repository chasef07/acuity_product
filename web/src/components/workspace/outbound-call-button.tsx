"use client"

import { useId } from "react"
import { PhoneCallIcon } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Spinner } from "@/components/ui/spinner"

export function OutboundCallButton({
  title,
  blockedReason,
  pendingLabel,
  onClick,
}: {
  title: string
  blockedReason?: string
  pendingLabel?: string
  onClick: () => void
}) {
  const reasonID = useId()
  const reason = pendingLabel ? undefined : blockedReason
  return (
    <div className="contents sm:flex sm:items-center sm:gap-2">
      {reason && (
        <span id={reasonID} role="status" className="text-right text-xs text-muted-foreground wrap-anywhere max-sm:col-span-full max-sm:row-start-2 max-sm:w-0 max-sm:min-w-full sm:max-w-48">
          {reason}
        </span>
      )}
      <Button
        type="button"
        variant="outline"
        size="sm"
        title={title}
        disabled={Boolean(blockedReason || pendingLabel)}
        aria-describedby={reason ? reasonID : undefined}
        onClick={onClick}
      >
        {pendingLabel ? <Spinner data-icon="inline-start" /> : <PhoneCallIcon data-icon="inline-start" />}
        {pendingLabel ?? "Call"}
      </Button>
    </div>
  )
}
