"use client"

import type { Task } from "@/lib/api/generated/types.gen"
import { useTaskCallEligibility } from "@/lib/clients/calls"
import { OutboundCallButton } from "./outbound-call-button"

export function TaskCallAction({ task, blockedReason, pending, onCall }: {
  task: Task
  blockedReason: string | undefined
  pending: boolean
  onCall: (task: Task) => void
}) {
  const eligibility = useTaskCallEligibility({ task, enabled: !blockedReason })
  const current = eligibility.status === "ready" && !eligibility.refreshFailure ? eligibility.data : undefined
  const routeReason = eligibility.status === "loading"
    ? "Checking Call route…"
    : current?.eligible
      ? undefined
      : current?.reason || "Call eligibility is temporarily unavailable."

  return (
    <OutboundCallButton
      title="Call this Task"
      blockedReason={blockedReason ?? routeReason}
      pendingLabel={pending ? "Preparing…" : undefined}
      onClick={() => onCall(task)}
    />
  )
}
