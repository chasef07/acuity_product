export type MediaReportReason =
  | "no_inbound_audio"
  | "no_outbound_audio"
  | "ice_connectivity_lost"
  | "peer_connection_failed"
  | "microphone"
  | "session_description"
  | "network"
  | "authentication"
  | "provider"
  | "attach_failed"
  | "reconnect_failed"

const pendingReportLimit = 8

export function createMediaReports() {
  const pending: string[] = []
  return {
    add(reason: MediaReportReason) {
      if (pending.length < pendingReportLimit) pending.push(`reason=${reason}`)
    },
    take() {
      return pending.shift()
    },
    restore(report: string | undefined) {
      if (report && pending.length < pendingReportLimit) pending.unshift(report)
    },
    reset() {
      pending.length = 0
    },
  }
}
