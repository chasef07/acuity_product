import { BarChart3, CalendarCheck, Inbox, MoonStar, ShieldCheck, Users } from "lucide-react"

import { iconProps } from "@/components/marketing/platform-pages"
import { SolutionPageContent, type SolutionPageSpec } from "@/components/marketing/solution-pages"
import { createPublicPageMetadata } from "@/lib/site"

const description =
  "An AI receptionist for medical practices: answers patient calls 24/7, books directly in AdvancedMD by your rules, and hands off to staff with context."

export const metadata = createPublicPageMetadata({
  path: "/ai-receptionist",
  title: "AI Receptionist for Medical Practices",
  description,
})

const spec: SolutionPageSpec = {
  route: "/ai-receptionist",
  plate: "/marketing/plates/agents-hero.jpg",
  eyebrow: "AI receptionist",
  title: "The AI receptionist for medical practices.",
  lead: "Acuity answers patient calls, books appointments directly in your practice management system, and hands everything else to your staff with context.",
  serviceName: "AI receptionist for medical practices",
  serviceDescription: description,
  highlights: {
    title: "More than a voice that answers the phone",
    items: [
      "Answers common questions, scheduling requests, and after-hours calls from your practice’s own knowledge base.",
      "Books appointments in AdvancedMD with your providers, locations, appointment types, and rules.",
      "Turns anything it can’t finish into a staff task with the call and what the patient needs.",
      "Built as code for one practice and tested with LiveKit Simulations before it reaches patients.",
    ],
  },
  features: {
    title: "Built to run inside a medical practice",
    items: [
      {
        icon: <MoonStar {...iconProps} />,
        title: "Calls answered, 24/7",
        body: "Calls that arrive after the office closes still get answered, including scheduling requests.",
      },
      {
        icon: <CalendarCheck {...iconProps} />,
        title: "Direct booking",
        body: "Appointments land in AdvancedMD, not in a message queue, following the rules that decide who sees whom.",
      },
      {
        icon: <ShieldCheck {...iconProps} />,
        title: "Your insurance list",
        body: "Callers hear whether your practice accepts their plan, from the insurance list your staff maintains.",
      },
      {
        icon: <Users {...iconProps} />,
        title: "Many callers at once",
        body: "Each caller has a separate conversation. At Abita Eye Group, the agent was on the phone with 11 patients at once.",
      },
      {
        icon: <Inbox {...iconProps} />,
        title: "Clear staff handoffs",
        body: "When a call needs a person, the agent transfers it or creates a follow-up task with context.",
      },
      {
        icon: <BarChart3 {...iconProps} />,
        title: "Measured",
        body: "Every call transcribed, with bookings, call volume, and call duration tracked day by day.",
      },
    ],
  },
  steps: {
    title: "What happens on every call",
    items: [
      { title: "Answer", body: "The agent picks up and works out what the patient needs." },
      {
        title: "Resolve",
        body: "It books in your practice management system or answers from your knowledge base, following your rules.",
      },
      {
        title: "Hand off",
        body: "If the call needs your team, it transfers the call or creates a follow-up task with context.",
      },
      {
        title: "Review",
        body: "Managers see transfers, tasks, and call volume, and can update office information the same day.",
      },
    ],
  },
  comparison: {
    title: "AI receptionist vs. answering service",
    rows: [
      {
        traditional: "Takes a message for your staff to return later.",
        acuity: "Books the appointment while the patient is still on the phone.",
      },
      {
        traditional: "Each operator answers one call at a time.",
        acuity: "Each caller has a separate conversation with the agent, at the same time.",
      },
      {
        traditional: "Coverage is separate from your scheduling rules.",
        acuity: "Follows your providers, locations, appointment types, and insurance rules.",
      },
      {
        traditional: "Staff reconstruct what happened from voicemail.",
        acuity: "Every call is transcribed, and handoffs arrive as tasks with context.",
      },
    ],
  },
  showStories: true,
  faqs: {
    title: "AI receptionist questions, answered",
    items: [
      {
        question: "What is an AI receptionist for a medical practice?",
        answer:
          "An AI receptionist is a voice AI agent that answers a practice’s patient phone line. Acuity’s agents answer common questions, book appointments directly in your practice management system, and hand anything they can’t finish to your staff with context.",
      },
      {
        question: "How is an AI receptionist different from an answering service?",
        answer:
          "A traditional answering service takes a message and passes the work back to your front desk. Acuity completes routine requests while the patient is on the phone, such as booking an appointment in AdvancedMD, and turns everything else into a staff task with the call and what the patient needs.",
      },
      {
        question: "Which practice management systems does it work with?",
        answer:
          "Acuity Health is an AdvancedMD marketplace partner and books directly in AdvancedMD. We are also available on the ModMed SynapSYS Marketplace. We scope other EHR and PM connections, including Nextech, athenahealth, and Compulink, with each practice.",
      },
      {
        question: "Does it answer calls after hours?",
        answer:
          "Yes. Calls that arrive after the office closes still get answered. At Abita Eye Group, more than 1,000 calls and 73 booked appointments came in outside 8 a.m. to 5 p.m. Eastern, Monday through Friday, over 80 days.",
      },
      {
        question: "Can it handle more than one call at a time?",
        answer:
          "Yes. Each caller has a separate conversation with the agent. On September 29, 2026, Acuity’s agent was on the phone with 11 Abita Eye Group patients at the same moment.",
      },
      {
        question: "What happens when a caller needs a person?",
        answer:
          "The agent transfers the call or creates a follow-up task with the call and what the patient needs. Managers see transfers and follow-up tasks in the Acuity Health portal.",
      },
      {
        question: "Can it check insurance?",
        answer:
          "Callers hear whether your practice accepts their plan, from the insurance list your staff maintains. Through our partnership with Stedi, we also support medical, vision, and Medicare eligibility checks for supported payers.",
      },
      {
        question: "Does it replace front-desk staff?",
        answer:
          "No. The agent takes routine calls off the front desk so your team can focus on the patients and requests that need a person. Every handoff arrives with context.",
      },
      {
        question: "How is patient data protected?",
        answer:
          "Acuity is built with the privacy and security controls described on our Security, Privacy & HIPAA page. When Acuity Health handles protected health information as a business associate, a Business Associate Agreement governs that relationship.",
      },
      {
        question: "How does rollout work?",
        answer:
          "Our founders go on-site, baseline the work with your team, redesign the workflow, test it in a bounded pilot, and expand when the results hold against the KPIs you agreed on.",
      },
    ],
  },
  related: [
    {
      href: "/ai-receptionist-for-ophthalmology",
      label: "AI receptionist for ophthalmology",
      body: "Medical vs. vision routing, provider rules, and pediatric scheduling for eye care.",
    },
    {
      href: "/integrations/advancedmd",
      label: "AdvancedMD AI receptionist",
      body: "Answer patient calls and schedule directly in AdvancedMD.",
    },
    {
      href: "/blog/abita-eye-group",
      label: "Abita Eye Group case study",
      body: "16,328 patient calls answered and 1,472 appointments booked in AdvancedMD.",
    },
    {
      href: "/blog/ai-receptionist-vs-traditional-answering-service",
      label: "AI receptionist vs. answering service",
      body: "What practices should actually compare before choosing.",
    },
  ],
}

export default function AIReceptionistPage() {
  return <SolutionPageContent spec={spec} />
}
