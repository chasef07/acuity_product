import { BarChart3, CalendarCheck, Eye, Inbox, MoonStar, PhoneCall } from "lucide-react"

import { iconProps } from "@/components/marketing/platform-pages"
import { SolutionPageContent, type SolutionPageSpec } from "@/components/marketing/solution-pages"
import { createPublicPageMetadata } from "@/lib/site"

const description =
  "Compare ophthalmology answering services with Acuity, an AI receptionist that answers calls, routes patients, and completes scheduling workflows."

export const metadata = createPublicPageMetadata({
  path: "/ophthalmology-answering-service",
  title: "Ophthalmology Answering Service Alternative",
  description,
})

const spec: SolutionPageSpec = {
  route: "/ophthalmology-answering-service",
  plate: "/marketing/plates/deployment-hero.jpg",
  eyebrow: "Ophthalmology answering service",
  title: "More than an ophthalmology answering service.",
  lead: "A traditional answering service can take a message. Acuity is built to move the patient forward while the intent is still live.",
  serviceName: "Ophthalmology answering service",
  serviceDescription: description,
  highlights: {
    title: "Coverage that finishes the work",
    items: [
      "Answers overflow and after-hours calls.",
      "Routes requests by practice rules.",
      "Reduces callback backlog.",
    ],
  },
  features: {
    title: "What changes when calls are completed, not relayed",
    items: [
      {
        icon: <PhoneCall {...iconProps} />,
        title: "Replace message-taking with action",
        body: "Acuity can answer, identify the request, schedule when configured, answer approved FAQs, or transfer to staff.",
      },
      {
        icon: <MoonStar {...iconProps} />,
        title: "Reduce next-day callback backlog",
        body: "After-hours and overflow calls do not have to become voicemail piles for the morning team.",
      },
      {
        icon: <Eye {...iconProps} />,
        title: "Handle eye care complexity",
        body: "Ophthalmology calls are not generic. Acuity supports appointment rules, insurance nuance, language needs, and escalation logic.",
      },
      {
        icon: <BarChart3 {...iconProps} />,
        title: "Know what happened on every call",
        body: "Review outcomes, transfers, booked visits, and calls that need follow-up.",
      },
      {
        icon: <CalendarCheck {...iconProps} />,
        title: "Book in AdvancedMD",
        body: "Appointments booked directly in AdvancedMD with your providers, locations, appointment types, and rules.",
      },
      {
        icon: <Inbox {...iconProps} />,
        title: "Hand off with context",
        body: "Anything the agent can’t finish becomes a staff task with the call and what the patient needs.",
      },
    ],
  },
  steps: {
    title: "Capture, act, summarize",
    items: [
      {
        title: "Capture",
        body: "Answer the call and understand the request without sending the patient to voicemail.",
      },
      { title: "Act", body: "Schedule, answer approved questions, transfer, or create a follow-up path." },
      { title: "Summarize", body: "Give the practice visibility into the call outcome and next step." },
    ],
  },
  comparison: {
    title: "Answering service vs. Acuity",
    rows: [
      {
        traditional: "Messages wait for staff to return them later.",
        acuity: "Routine calls can be resolved while the patient is engaged.",
      },
      {
        traditional: "Coverage is separated from scheduling rules.",
        acuity: "Call handling can use practice-specific rules and workflows.",
      },
      {
        traditional: "Operators get limited performance visibility.",
        acuity: "Acuity reports call outcomes, transfers, bookings, and follow-up needs.",
      },
    ],
  },
  showStories: true,
  faqs: {
    title: "Ophthalmology answering service FAQ",
    items: [
      {
        question: "How is Acuity different from a traditional answering service?",
        answer:
          "Acuity is software that can answer, understand intent, follow configured workflows, and report outcomes instead of only taking messages.",
      },
      {
        question: "Can Acuity handle after-hours calls?",
        answer:
          "Yes. Acuity is designed for after-hours and overflow coverage so patient demand does not automatically become voicemail.",
      },
      {
        question: "Does Acuity take messages or book appointments?",
        answer:
          "Both can be configured. The goal is to complete the highest-value action safely: booking, answering, routing, transferring, or capturing a useful follow-up.",
      },
    ],
  },
  related: [
    {
      href: "/ai-receptionist-for-ophthalmology",
      label: "AI receptionist for ophthalmology",
      body: "How Acuity fits eye care scheduling, routing, and handoffs.",
    },
    {
      href: "/after-hours-answering-service-ophthalmology",
      label: "After-hours answering for ophthalmology",
      body: "Capture evening and weekend demand without a voicemail backlog.",
    },
    {
      href: "/blog/ai-receptionist-vs-traditional-answering-service",
      label: "AI receptionist vs. answering service",
      body: "What eye care practices should actually compare.",
    },
  ],
}

export default function OphthalmologyAnsweringServicePage() {
  return <SolutionPageContent spec={spec} />
}
