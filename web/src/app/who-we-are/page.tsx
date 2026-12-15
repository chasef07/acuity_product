import { WhoWeArePageContent } from "@/components/marketing/enterprise-site"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/who-we-are",
  title: "About Us: Founders & Clinical Leadership",
  description:
    "Meet Acuity Health co-founders Kyle Shechtman and Chase Fagen and CMO Michael Venincasa, MD, building AI agents for medical practices.",
})

export default function WhoWeArePage() {
  return <WhoWeArePageContent />
}
