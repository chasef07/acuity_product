import { AiReceptionistPageContent } from "@/components/marketing/platform-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/ai-receptionist",
  title: "AI Receptionist for Medical Practices and Groups",
  description:
    "An AI receptionist built around your practice's rules. It answers patient calls, books in AdvancedMD, and hands everything else to staff with context.",
})

export default function AiReceptionistPage() {
  return <AiReceptionistPageContent />
}
