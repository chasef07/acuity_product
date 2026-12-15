import type { ComponentType } from "react"

type BlogAuthor = {
  name: string
  role?: string
  x?: string
  organization?: boolean
}

export const blogCategories = ["Product", "Perspectives", "Customer stories"] as const

export type BlogCategory = (typeof blogCategories)[number]

export type BlogCoverStyle = {
  label: string
  tone: "mist" | "sand" | "stone" | "dusk" | "ember"
  shape: "a" | "b" | "c"
  art: "wave" | "calendar" | "network" | "rings" | "bars" | "slots"
}

export type BlogPost = {
  slug: string
  title: string
  metaTitle?: string
  dek: string
  description: string
  date: string
  readingTime: string
  category: BlogCategory
  cover: BlogCoverStyle
  author: BlogAuthor
  hero?: "dead-air"
  load: () => Promise<{ default: ComponentType }>
}

const chase: BlogAuthor = {
  name: "Chase Fagen",
  role: "Co-Founder and Head of AI Engineering",
  x: "chasef07",
}

const acuityTeam: BlogAuthor = {
  name: "Acuity Health",
  organization: true,
}

export const blogPosts: BlogPost[] = [
  {
    slug: "abita-eye-group",
    title: "How Abita Eye Group went from a two-person call center to 11 patients on the phone at once",
    metaTitle: "AI Receptionist Case Study: Abita Eye Group",
    dek: "Acuity Health built an AI agent with Abita Eye Group that answered 16,328 patient calls and booked 1,472 appointments in AdvancedMD in under three months for a six-location Florida eye practice.",
    description:
      "How an AI voice agent answered 16,328 patient calls, booked 1,472 AdvancedMD appointments, and took 11 calls at once for a six-location eye practice.",
    date: "2026-10-29",
    readingTime: "5 min read",
    category: "Customer stories",
    author: chase,
    cover: { label: "Abita Eye Group", tone: "ember", shape: "a", art: "bars" },
    load: () => import("@/content/blog/abita-eye-group.mdx"),
  },
  {
    slug: "name-the-slot",
    title: "Only Let the Model Handle What a Person Can Check",
    dek: "Our booking tool used to ask the model for six values. Today the slot is one argument: SEP15-0900-REYES. What that taught us about reliable tool calls.",
    description:
      "How a medical voice agent turns what a caller says into a correct booking: a 15-field signed slot token, five generations of slot references, a loaded calendar instead of a date parser, and compare-and-swap booking instead of holds.",
    date: "2026-10-14",
    readingTime: "10 min read",
    category: "Product",
    author: chase,
    cover: { label: "SEP15-0900", tone: "sand", shape: "b", art: "slots" },
    load: () => import("@/content/blog/name-the-slot.mdx"),
  },
  {
    slug: "the-dead-air-problem",
    title: "The Dead Air Problem",
    metaTitle: "Dead Air in AI Voice Agents: How We Fix It",
    dek: "Our speech-to-speech voice agent said “let me check” and then never checked. Here’s how we catch that and how we fix it.",
    description:
      "Why a speech-to-speech voice agent said “let me check” and went silent, how a judge scorecard caught it, and the shorter prompt that fixed it.",
    date: "2026-10-06",
    readingTime: "8 min read",
    category: "Perspectives",
    author: chase,
    hero: "dead-air",
    cover: { label: "Dead air", tone: "dusk", shape: "c", art: "bars" },
    load: () => import("@/content/blog/the-dead-air-problem.mdx"),
  },
  {
    slug: "best-ai-answering-service-dermatology",
    title: "The #1 AI Answering Service for Dermatology Practices",
    metaTitle: "#1 AI Answering Service for Dermatology",
    dek: "Looking for an AI answering service for dermatology? Acuity answers patient calls, separates medical from cosmetic requests, books appointments into the EMR, and fills cancellations from the waitlist.",
    description:
      "AI answering service for dermatology: Acuity answers patient calls, separates medical from cosmetic requests, books into the EMR, and fills cancellations.",
    date: "2026-07-06",
    readingTime: "6 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Dermatology", tone: "sand", shape: "a", art: "calendar" },
    load: () => import("@/content/blog/best-ai-answering-service-dermatology.mdx"),
  },
  {
    slug: "medical-vs-cosmetic-dermatology-call-triage",
    title: "Medical vs. Cosmetic: Why Dermatology Phone Lines Need Triage",
    metaTitle: "Medical vs. Cosmetic Derm Call Triage",
    dek: "Dermatology front desks answer two businesses on one phone line. Sorting medical urgency from cosmetic demand is the highest-leverage fix for a derm practice’s phones.",
    description:
      "Dermatology front desks run two businesses on one phone line. Sorting medical urgency from cosmetic demand is the highest-leverage fix for derm phones.",
    date: "2026-06-28",
    readingTime: "4 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Triage", tone: "mist", shape: "b", art: "network" },
    load: () => import("@/content/blog/medical-vs-cosmetic-dermatology-call-triage.mdx"),
  },
  {
    slug: "best-ai-answering-service-ophthalmology",
    title: "The #1 AI Answering Service for Ophthalmology Practices",
    metaTitle: "#1 AI Answering Service for Ophthalmology",
    dek: "Looking for an AI answering service for ophthalmology? Acuity answers patient calls, books appointments into the EMR, captures after-hours demand, and helps eye care practices stop losing patients to voicemail.",
    description:
      "Ophthalmology AI answering service: Acuity answers patient calls, books into the EMR, and captures after-hours demand before it hits voicemail.",
    date: "2026-06-09",
    readingTime: "7 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Ophthalmology", tone: "stone", shape: "c", art: "rings" },
    load: () => import("@/content/blog/best-ai-answering-service-ophthalmology.mdx"),
  },
  {
    slug: "ai-receptionist-vs-traditional-answering-service",
    title: "AI Receptionist vs. Traditional Answering Service: What Eye Care Practices Should Actually Compare",
    metaTitle: "AI Receptionist vs. Answering Service",
    dek: "Traditional answering services take messages. An AI receptionist answers, books, verifies, and writes appointments into the EMR. Here is the real comparison.",
    description:
      "Traditional answering services take messages. An AI receptionist answers, books, verifies, and writes appointments into the EMR. The real comparison.",
    date: "2026-05-22",
    readingTime: "6 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Comparison", tone: "dusk", shape: "a", art: "slots" },
    load: () => import("@/content/blog/ai-receptionist-vs-traditional-answering-service.mdx"),
  },
  {
    slug: "after-hours-call-capture-ophthalmology",
    title: "After-Hours Call Capture: Where Ophthalmology Practices Are Quietly Losing Patients",
    metaTitle: "After-Hours Call Capture for Ophthalmology",
    dek: "Roughly 15% of patient call demand in eye care arrives after the front desk has gone home. Most of it leaks to voicemail. Here is what to fix first.",
    description:
      "Roughly 15% of patient call demand in eye care arrives after the front desk has gone home. Most of it leaks to voicemail. Here is what to fix first.",
    date: "2026-05-20",
    readingTime: "5 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "After hours", tone: "dusk", shape: "b", art: "wave" },
    load: () => import("@/content/blog/after-hours-call-capture-ophthalmology.mdx"),
  },
  {
    slug: "the-cost-of-a-missed-call-in-ophthalmology",
    title: "The Real Cost of a Missed Call in Ophthalmology",
    metaTitle: "The Cost of a Missed Call in Ophthalmology",
    dek: "Missed calls are usually framed as a front-desk efficiency problem. The bigger cost is the appointment, the patient, and the lifetime relationship behind it.",
    description:
      "Missed calls are framed as a front-desk efficiency problem. The bigger cost is the appointment, the patient, and the lifetime relationship behind it.",
    date: "2026-05-18",
    readingTime: "6 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Missed calls", tone: "ember", shape: "c", art: "bars" },
    load: () => import("@/content/blog/the-cost-of-a-missed-call-in-ophthalmology.mdx"),
  },
  {
    slug: "ai-receptionists-first-layer-of-triage-eye-care",
    title: "AI Receptionists in Eye Care: The First Layer of Triage",
    metaTitle: "AI Receptionist Triage in Eye Care",
    dek: "AI receptionists in eye care are not just answering phones. They are becoming the first layer of triage — medical vs. vision, urgent vs. routine, scheduled vs. escalated.",
    description:
      "AI receptionists in eye care are becoming the first layer of triage: medical vs. vision, urgent vs. routine, scheduled vs. escalated.",
    date: "2026-04-20",
    readingTime: "3 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Triage", tone: "stone", shape: "a", art: "network" },
    load: () => import("@/content/blog/ai-receptionists-first-layer-of-triage-eye-care.mdx"),
  },
  {
    slug: "how-eye-care-practices-should-measure-patient-engagement",
    title: "How Eye Care Practices Should Measure Patient Engagement",
    metaTitle: "Measuring Patient Engagement in Eye Care",
    dek: "Patient engagement should be measured through responsiveness, completion, and continuity, not just message volume.",
    description:
      "Patient engagement should be measured through responsiveness, completion, and continuity, not just message volume.",
    date: "2026-04-20",
    readingTime: "5 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Engagement", tone: "mist", shape: "c", art: "bars" },
    load: () => import("@/content/blog/how-eye-care-practices-should-measure-patient-engagement.mdx"),
  },
  {
    slug: "front-desk-overload-what-to-fix-first",
    title: "Front-Desk Overload: What to Fix First",
    dek: "When the front desk is overwhelmed, the problem is rarely just staffing. It is usually a mix of repetitive volume, poor routing, and communication design.",
    description:
      "When the front desk is overwhelmed, the problem is rarely just staffing. It is usually a mix of repetitive volume, poor routing, and communication design.",
    date: "2026-04-20",
    readingTime: "4 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Front desk", tone: "sand", shape: "b", art: "slots" },
    load: () => import("@/content/blog/front-desk-overload-what-to-fix-first.mdx"),
  },
  {
    slug: "patient-engagement-starts-before-the-visit",
    title: "Patient Engagement Starts Before the Visit",
    dek: "By the time a patient walks into the office, they have already formed a judgment about how responsive and organized the practice feels.",
    description:
      "By the time a patient walks into the office, they have already formed a judgment about how responsive and organized the practice feels.",
    date: "2026-04-20",
    readingTime: "4 min read",
    category: "Perspectives",
    author: acuityTeam,
    cover: { label: "Before the visit", tone: "ember", shape: "a", art: "calendar" },
    load: () => import("@/content/blog/patient-engagement-starts-before-the-visit.mdx"),
  },
]

export function getBlogPost(slug: string) {
  return blogPosts.find((post) => post.slug === slug)
}

export function formatBlogDate(date: string) {
  return new Date(`${date}T12:00:00Z`).toLocaleDateString("en-US", {
    month: "long",
    day: "numeric",
    year: "numeric",
    timeZone: "UTC",
  })
}
