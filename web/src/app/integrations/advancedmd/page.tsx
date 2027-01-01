import { AdvancedMDPageContent } from "@/components/marketing/integration-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/integrations/advancedmd",
  title: "AdvancedMD AI Receptionist & Scheduling",
  description:
    "AdvancedMD AI agents that answer patient calls, read your live schedule, and book directly in AdvancedMD. Acuity Health is an AdvancedMD Marketplace partner.",
})

export default function AdvancedMDPage() {
  return <AdvancedMDPageContent />
}
