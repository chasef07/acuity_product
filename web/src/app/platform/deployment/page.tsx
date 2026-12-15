import { DeploymentPageContent } from "@/components/marketing/platform-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/platform/deployment",
  title: "AI Agent Deployment for Medical Practices",
  description:
    "Our founders go on-site, build your AI agent around real front-desk workflows, pilot it against agreed KPIs, and stay until your team owns it.",
})

export default function DeploymentPage() {
  return <DeploymentPageContent />
}
