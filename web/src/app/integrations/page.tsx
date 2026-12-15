import { IntegrationsPageContent } from "@/components/marketing/enterprise-site"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/integrations",
  title: "AI Receptionist EHR Integrations & Partners",
  description:
    "Connect an AI receptionist to AdvancedMD, find us on the ModMed SynapSYS Marketplace, and check eligibility through Stedi. Built on LiveKit voice AI.",
})

export default function IntegrationsPage() {
  return <IntegrationsPageContent />
}
