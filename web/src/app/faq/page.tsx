import { MarketingFrame } from "@/components/marketing/enterprise-site"
import { CtaBand, PageHero } from "@/components/marketing/platform-pages"
import { FaqSection, RelatedLinks } from "@/components/marketing/solution-pages"
import { createPublicPageMetadata } from "@/lib/site"

export const metadata = createPublicPageMetadata({
  path: "/faq",
  title: "AI Receptionist FAQ for Medical Practices",
  description:
    "Answers about Acuity Health’s AI receptionist: patient calls, AdvancedMD scheduling, insurance checks, staff handoffs, security, and rollout.",
})

const questions = [
  {
    question: "What does Acuity Health do?",
    answer:
      "Acuity is the infrastructure platform and partner for medical practices to deploy, measure, and continuously improve AI agents they own, starting with the phone. Our agents answer patient calls, book in your practice management system, and hand everything else to your staff with context.",
  },
  {
    question: "Is Acuity only an AI answering service?",
    answer:
      "No. Answering the call is one interaction. Acuity is designed around the result: applying practice rules, completing supported work in your system of record, and turning unresolved patient needs into staff tasks with context.",
  },
  {
    question: "Can Acuity schedule directly in AdvancedMD?",
    answer:
      "Yes. Acuity Health is an AdvancedMD marketplace partner. The agent books in AdvancedMD by provider, location, appointment type, and insurance, following your practice’s scheduling rules.",
  },
  {
    question: "Which other EHR and PM systems do you support?",
    answer:
      "Acuity Health is available on the ModMed SynapSYS Marketplace. We scope new EHR and PM connections with each practice, including Nextech, athenahealth, and Compulink, and can assess a custom connection for other systems.",
  },
  {
    question: "Can Acuity check insurance?",
    answer:
      "Callers hear whether your practice accepts their plan, from the insurance list your staff maintains. Through our partnership with Stedi, we support medical, vision, and Medicare eligibility checks for supported payers.",
  },
  {
    question: "Can Acuity handle ophthalmology and optometry workflows?",
    answer:
      "Yes, when the practice defines the rules. Acuity can map medical vs. vision paths, visit types, providers, locations, pediatric scheduling, and staff handoffs for ophthalmology and optometry.",
  },
  {
    question: "How many calls can it handle at once?",
    answer:
      "Each caller has a separate conversation with the agent. At Abita Eye Group, the agent was on the phone with 11 patients at the same moment, and with three or more at once on 56 of 80 days.",
  },
  {
    question: "Does Acuity replace front-desk staff?",
    answer:
      "No. The goal is to return routine capacity to staff and give them better-supported exceptions. People keep responsibility for judgment, clinical questions, and work the agent can’t finish.",
  },
  {
    question: "What can staff see?",
    answer:
      "Acuity Systems gives staff one workspace for agent handoffs, patient calls and texts, call history with full transcripts, analytics, and the agent’s knowledge base.",
  },
  {
    question: "How should a practice evaluate Acuity’s security and HIPAA posture?",
    answer:
      "Review our Security, Privacy & HIPAA page, then the actual service scope, data flow, access model, and agreements for your deployment. When Acuity Health handles protected health information as a business associate, a Business Associate Agreement governs that relationship.",
  },
  {
    question: "How is Acuity implemented?",
    answer:
      "Acuity starts with one patient-access workflow. Our founders go on-site, baseline the work, redesign the workflow with your team, test it in a bounded pilot, and expand when the results hold against the KPIs you agreed on.",
  },
  {
    question: "How does an evaluation begin?",
    answer:
      "Request a working session and bring one patient-access workflow and the problem it creates. We will agree on volumes, failure modes, handoffs, and the KPIs that matter before anything is built.",
  },
]

export default function FAQPage() {
  return (
    <MarketingFrame current="/faq">
      <PageHero
        plate="/marketing/plates/teammates-hero.jpg"
        eyebrow="FAQ"
        title="Frequently asked questions."
        lead="What Acuity Health’s AI agents do on the patient phone line, how they connect to your systems, and how we deploy them with your team."
      />
      <FaqSection title="Questions practices ask us" items={questions} />
      <RelatedLinks
        links={[
          {
            href: "/ai-receptionist",
            label: "AI receptionist for medical practices",
            body: "Answer patient calls, book in your system, and hand off with context.",
          },
          {
            href: "/security",
            label: "Security, Privacy & HIPAA",
            body: "Safeguards, service boundaries, BAAs, and shared responsibilities.",
          },
          {
            href: "/platform/deployment",
            label: "Deployment",
            body: "On-site with your team until you own it.",
          },
        ]}
      />
      <CtaBand />
    </MarketingFrame>
  )
}
