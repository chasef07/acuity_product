import { AdvancedMDPageContent } from "@/components/marketing/enterprise-site"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/integrations/advancedmd",
  title: "AdvancedMD AI Receptionist & Scheduling",
  description:
    "AI receptionist from an AdvancedMD marketplace partner: answer patient calls 24/7, book directly in AdvancedMD by your rules, and hand off to staff.",
})

export default function AdvancedMDPage() {
  return <AdvancedMDPageContent />
}
