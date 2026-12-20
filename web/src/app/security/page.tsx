import { SecurityPageContent } from "@/components/marketing/security-page"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/security",
  title: "Security, Privacy & HIPAA",
  description:
    "How Acuity Health protects patient information: HIPAA safeguards, encryption in transit and at rest, scoped access, and a signed Business Associate Agreement for every deployment.",
})

export default function SecurityPage() {
  return <SecurityPageContent />
}
