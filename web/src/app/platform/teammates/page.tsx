import { TeammatesPageContent } from "@/components/marketing/platform-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/platform/teammates",
  title: "Acuity Teammates: Personal AI Agents for Practice Staff",
  description:
    "Acuity Teammates give every staff member a personal AI agent that works in your practice systems, takes a brief like a colleague, and acts only within the access its owner sets.",
})

export default function TeammatesPage() {
  return <TeammatesPageContent />
}
