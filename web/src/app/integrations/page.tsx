import { IntegrationsPageContent } from "@/components/marketing/integration-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/integrations",
  title: "Partnerships & EHR Integrations",
  description:
    "Acuity Health is an AdvancedMD marketplace partner, is listed on the ModMed SynapSYS Marketplace, and builds its voice AI agents on LiveKit.",
})

export default function IntegrationsPage() {
  return <IntegrationsPageContent />
}
