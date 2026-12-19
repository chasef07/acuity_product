import { AdvancedMDPageContent } from "@/components/marketing/integration-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/integrations/advancedmd",
  title: "AI Agents for AdvancedMD",
  description:
    "Acuity Health is an AdvancedMD marketplace partner. AI agents read your scheduler setup, appointment types, and live schedule, then book directly in AdvancedMD.",
})

export default function AdvancedMDPage() {
  return <AdvancedMDPageContent />
}
