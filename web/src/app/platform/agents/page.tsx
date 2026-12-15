import { AgentsPageContent } from "@/components/marketing/platform-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/platform/agents",
  title: "AI Voice Agents for Medical Practices",
  description:
    "AI voice agents that answer patient calls 24/7, book appointments in AdvancedMD, confirm accepted insurance, and hand off to staff with context.",
})

export default function AgentsPage() {
  return <AgentsPageContent />
}
