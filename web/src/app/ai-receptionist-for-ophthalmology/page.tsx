import { BarChart3, CalendarCheck, Eye, Inbox, PhoneCall, Users } from "lucide-react"

import { iconProps } from "@/components/marketing/platform-pages"
import { SolutionPageContent, type SolutionPageSpec } from "@/components/marketing/solution-pages"
import { createPublicPageMetadata } from "@/lib/site"

const description =
  "AI receptionist for eye care: answer patient calls, book in AdvancedMD by your rules, route medical vs. vision requests, and hand off with context."

export const metadata = createPublicPageMetadata({
  path: "/ai-receptionist-for-ophthalmology",
  title: "AI Receptionist for Ophthalmology Practices",
  description,
})

const spec: SolutionPageSpec = {
  route: "/ai-receptionist-for-ophthalmology",
  plate: "/marketing/plates/strategy-hero.jpg",
  eyebrow: "AI receptionist for ophthalmology",
  title: "AI receptionist for ophthalmology practices.",
  lead: "Acuity helps your practice pick up, understand what the patient needs, and move the call toward the right outcome: booked visit, clear answer, staff transfer, or escalation.",
  serviceName: "AI receptionist for ophthalmology",
  serviceDescription: description,
  highlights: {
    title: "Built around eye care workflows",
    items: [
      "Books, routes, or transfers with context.",
      "Follows medical vs. vision routing, provider rules, and appointment types.",
      "Tracks outcomes across locations.",
    ],
  },
  features: {
    title: "What Acuity takes off an eye care front desk",
    items: [
      {
        icon: <PhoneCall {...iconProps} />,
        title: "Answer calls without adding front-desk load",
        body: "Handle routine scheduling, location questions, insurance questions, and common requests before they become staff interruptions.",
      },
      {
        icon: <Eye {...iconProps} />,
        title: "Built for eye care workflows",
        body: "Support medical vs. vision routing, provider rules, appointment types, pediatric flows, location logic, and urgent escalation paths.",
      },
      {
        icon: <Inbox {...iconProps} />,
        title: "Book, route, or transfer with context",
        body: "When the call can be completed, Acuity completes it. When staff needs to step in, they receive the context.",
      },
      {
        icon: <BarChart3 {...iconProps} />,
        title: "Make patient access measurable",
        body: "Track call volume, booking outcomes, after-hours activity, transfers, and unresolved cases across the practice.",
      },
      {
        icon: <CalendarCheck {...iconProps} />,
        title: "Your scheduling rules",
        body: "Which doctors take which insurance plans, which see pediatric patients, and when a provider can be double-booked.",
      },
      {
        icon: <Users {...iconProps} />,
        title: "Proven in a six-location practice",
        body: "At Abita Eye Group, the agent answered 16,328 patient calls and booked 1,472 appointments in AdvancedMD.",
      },
    ],
  },
  steps: {
    title: "How a call moves",
    items: [
      { title: "Answer", body: "Acuity picks up immediately and identifies the patient request." },
      {
        title: "Resolve",
        body: "The call moves through approved scheduling, routing, FAQ, or handoff logic.",
      },
      {
        title: "Report",
        body: "Operators can review outcomes, transfers, and follow-up needs in the portal.",
      },
    ],
  },
  comparison: {
    title: "Generic phone coverage vs. Acuity",
    rows: [
      {
        traditional: "Generic phone coverage takes a message.",
        acuity: "Acuity tries to complete the workflow while the patient is still on the line.",
      },
      {
        traditional: "Staff reconstructs what happened from voicemail.",
        acuity: "Staff sees the call outcome and handoff context.",
      },
      {
        traditional: "Scheduling nuance is handled manually.",
        acuity: "Practice rules drive scheduling, routing, and escalation.",
      },
    ],
  },
  showStories: true,
  faqs: {
    title: "Ophthalmology AI receptionist FAQ",
    items: [
      {
        question: "Can Acuity book directly into our scheduling system?",
        answer:
          "Yes, where integration and scheduling rules are configured. Acuity is an AdvancedMD marketplace partner and books directly in AdvancedMD, scoped to your locations, providers, visit types, and rules.",
      },
      {
        question: "How does Acuity know when to transfer a call?",
        answer:
          "Transfer logic is configured around your practice rules, urgent symptoms, staff-only requests, and patient preference. When a call transfers, the goal is to pass useful context with it.",
      },
      {
        question: "Can it handle medical and vision insurance questions?",
        answer:
          "Acuity can support approved insurance workflows and routing logic, including medical vs. vision distinctions that matter in eye care. Through Stedi, we also support medical, vision, and Medicare eligibility checks for supported payers.",
      },
      {
        question: "Can it schedule pediatric patients?",
        answer:
          "Yes, when your rules define it. At Abita Eye Group, the agent offers a doctor who sees children and takes the family’s plan, in an opening AdvancedMD shows as available.",
      },
      {
        question: "Does it answer calls after hours?",
        answer:
          "Yes. Calls that arrive after the office closes still get answered, and approved scheduling workflows can continue outside office hours.",
      },
    ],
  },
  related: [
    {
      href: "/ophthalmology-answering-service",
      label: "Ophthalmology answering service alternative",
      body: "Compare message-taking coverage with an AI receptionist.",
    },
    {
      href: "/after-hours-answering-service-ophthalmology",
      label: "After-hours answering for ophthalmology",
      body: "Capture evening and weekend demand without a voicemail backlog.",
    },
    {
      href: "/blog/abita-eye-group",
      label: "Abita Eye Group case study",
      body: "11 patients on the phone at once with one AI agent.",
    },
    {
      href: "/blog/best-ai-answering-service-ophthalmology",
      label: "Choosing an AI answering service",
      body: "What an ophthalmology practice should look for.",
    },
  ],
}

export default function OphthalmologyAIReceptionistPage() {
  return <SolutionPageContent spec={spec} />
}
