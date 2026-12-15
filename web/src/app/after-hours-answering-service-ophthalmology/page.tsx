import { BarChart3, CalendarCheck, Inbox, MoonStar, ShieldAlert, Sunrise } from "lucide-react"

import { iconProps } from "@/components/marketing/platform-pages"
import { SolutionPageContent, type SolutionPageSpec } from "@/components/marketing/solution-pages"
import { createPublicPageMetadata } from "@/lib/site"

const description =
  "Capture after-hours ophthalmology calls, route urgent issues by your rules, and cut voicemail backlog with AI receptionist coverage from Acuity Health."

export const metadata = createPublicPageMetadata({
  path: "/after-hours-answering-service-ophthalmology",
  title: "Ophthalmology After-Hours Answering Service",
  description,
})

const spec: SolutionPageSpec = {
  route: "/after-hours-answering-service-ophthalmology",
  plate: "/marketing/plates/systems-hero.jpg",
  eyebrow: "After-hours answering for ophthalmology",
  title: "After-hours answering for ophthalmology calls.",
  lead: "Patients call after work, on weekends, and when the front desk is offline. Acuity helps your practice respond without turning every call into tomorrow’s voicemail.",
  serviceName: "After-hours answering service for ophthalmology",
  serviceDescription: description,
  highlights: {
    title: "When the office closes, the phone still works",
    items: [
      "Captures demand outside office hours.",
      "Routes urgent calls by rule.",
      "Shows overnight outcomes.",
    ],
  },
  features: {
    title: "After-hours coverage that reduces morning work",
    items: [
      {
        icon: <MoonStar {...iconProps} />,
        title: "Capture demand when patients are ready",
        body: "Let patients schedule, ask approved questions, or get routed while they are still on the line.",
      },
      {
        icon: <ShieldAlert {...iconProps} />,
        title: "Escalate the right calls",
        body: "Urgent symptoms and exception-heavy requests can be routed to staff based on your rules.",
      },
      {
        icon: <Sunrise {...iconProps} />,
        title: "Avoid morning voicemail cleanup",
        body: "After-hours coverage should reduce follow-up work, not create a longer callback queue.",
      },
      {
        icon: <BarChart3 {...iconProps} />,
        title: "Measure after-hours performance",
        body: "Track volume, booked visits, transfers, unresolved calls, and patterns by day and hour.",
      },
      {
        icon: <CalendarCheck {...iconProps} />,
        title: "Book overnight in AdvancedMD",
        body: "At Abita Eye Group, 73 appointments were booked outside weekday business hours in 80 days.",
      },
      {
        icon: <Inbox {...iconProps} />,
        title: "Follow-up as tasks",
        body: "Calls that still need staff arrive as tasks with the call and what the patient needs.",
      },
    ],
  },
  steps: {
    title: "How after-hours calls are handled",
    items: [
      {
        title: "Answer after hours",
        body: "Patients reach a live conversational receptionist when staff is offline.",
      },
      {
        title: "Apply rules",
        body: "Acuity follows your scheduling, routing, urgent escalation, and transfer policy.",
      },
      {
        title: "Surface follow-up",
        body: "The portal shows what happened overnight and which calls still need staff attention.",
      },
    ],
  },
  comparison: {
    title: "Voicemail and message slips vs. Acuity",
    rows: [
      {
        traditional: "After-hours calls become voicemail or message slips.",
        acuity: "Acuity can resolve or route many calls immediately.",
      },
      {
        traditional: "Urgent and routine requests are mixed together.",
        acuity: "Acuity can separate urgent routing from routine requests.",
      },
      {
        traditional: "The morning team starts with an unclear queue.",
        acuity: "Staff sees outcomes and follow-up needs.",
      },
    ],
  },
  faqs: {
    title: "After-hours answering FAQ",
    items: [
      {
        question: "Can Acuity answer calls when the office is closed?",
        answer:
          "Yes. Acuity can be configured for after-hours, weekend, overflow, or full-time call coverage.",
      },
      {
        question: "Can it route urgent symptoms to staff?",
        answer:
          "Yes, based on your escalation policy. Acuity does not replace clinical judgment, but it can route urgent calls instead of burying them in voicemail.",
      },
      {
        question: "Can patients book appointments after hours?",
        answer: "Yes, when scheduling workflows and appointment rules are configured for booking.",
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
      href: "/ophthalmology-answering-service",
      label: "Ophthalmology answering service alternative",
      body: "Compare message-taking coverage with an AI receptionist.",
    },
    {
      href: "/blog/after-hours-call-capture-ophthalmology",
      label: "After-hours call capture",
      body: "Where ophthalmology practices are quietly losing patients.",
    },
  ],
}

export default function AfterHoursAnsweringServicePage() {
  return <SolutionPageContent spec={spec} />
}
