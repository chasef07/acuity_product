import type { ReactNode } from "react"
import Image from "next/image"
import Link from "next/link"
import {
  BadgeCheck,
  BarChart3,
  BookOpen,
  Bot,
  CalendarCheck,
  Check,
  Code2,
  FileText,
  Inbox,
  Lock,
  MapPin,
  MoonStar,
  ShieldCheck,
  Users,
} from "lucide-react"

import { AcuityMark } from "@/components/acuity-mark"

import { CaseStudies } from "./case-studies"
import { channels } from "./channel-marks"
import { MarketingFrame, type MarketingRoute } from "./enterprise-site"
import { FeatureAccordion, PhaseTabs } from "./platform-interactive"
import { stories } from "./stories"
import { VignettePanel, vignettes, type Vignette } from "./platform-vignettes"
import { WorkWithUsLink } from "./work-with-us-link"
import styles from "./platform.module.css"

type PlateTone = "dark" | "light"

export function Plate({
  src,
  tone,
  sizes,
  className,
  id,
  children,
}: {
  src: string
  tone: PlateTone
  sizes: string
  className?: string
  id?: string
  children?: ReactNode
}) {
  return (
    <div className={`${styles.plate} ${className ?? ""}`} data-tone={tone} id={id}>
      <Image className={styles.plateImage} src={src} alt="" fill sizes={sizes} />
      {children}
    </div>
  )
}

export function PageHero({
  plate,
  eyebrow,
  title,
  lead,
  actions,
  long,
}: {
  plate: string
  eyebrow: string
  title: string
  lead: string
  actions?: ReactNode
  long?: boolean
}) {
  return (
    <section className={styles.plateHero}>
      <Image className={styles.plateHeroImage} src={plate} alt="" fill priority sizes="100vw" />
      <p className={styles.plateHeroLockup}>
        <AcuityMark className={styles.plateHeroMark} />
        {eyebrow}
      </p>
      <div className={styles.plateHeroCopy} data-long={long || undefined}>
        <h1>{title}</h1>
        <p>{lead}</p>
        {actions ? <div className={styles.plateHeroActions}>{actions}</div> : null}
      </div>
    </section>
  )
}

function Tiles({
  items,
}: {
  items: Array<{ title: string; body: string; image: string; tone: PlateTone; vignette?: Vignette }>
}) {
  return (
    <div className={styles.tiles}>
      {items.map((item) => (
        <Plate
          src={item.image}
          tone={item.tone}
          sizes="(max-width: 900px) 100vw, 33vw"
          className={styles.tile}
          key={item.title}
        >
          {item.vignette ? <VignettePanel vignette={item.vignette} /> : null}
          <h3>{item.title}</h3>
          <p>{item.body}</p>
        </Plate>
      ))}
    </div>
  )
}

export function FeatureGrid({
  items,
}: {
  items: Array<{ icon: ReactNode; title: string; body: string; action?: ReactNode }>
}) {
  return (
    <ul className={styles.featureGrid}>
      {items.map((item) => (
        <li key={item.title}>
          {item.icon}
          <h3>{item.title}</h3>
          <p>{item.body}</p>
          {item.action}
        </li>
      ))}
    </ul>
  )
}

const products: Array<{
  href: MarketingRoute
  name: string
  body: string
  image: string
}> = [
  {
    href: "/platform/agents",
    name: "Acuity Agents",
    body: "Voice agents that answer, book, and hand off.",
    image: "/marketing/plates/agents-hero.jpg",
  },
  {
    href: "/platform/systems",
    name: "Acuity Systems",
    body: "The staff workspace behind every agent.",
    image: "/marketing/plates/systems-hero.jpg",
  },
  {
    href: "/platform/teammates",
    name: "Acuity Teammates",
    body: "A personal AI agent for every staff member.",
    image: "/marketing/plates/teammates-hero.jpg",
  },
  {
    href: "/platform/deployment",
    name: "Deployment",
    body: "On-site with your team until you own it.",
    image: "/marketing/plates/deployment-hero.jpg",
  },
  {
    href: "/platform/strategy",
    name: "Strategy",
    body: "Start with one workflow. Scale on evidence.",
    image: "/marketing/plates/strategy-hero.jpg",
  },
]

export function PlatformTrio({ current }: { current: MarketingRoute }) {
  return (
    <section className={styles.section} aria-labelledby="platform-title">
      <h2 className={styles.sectionTitle} id="platform-title">
        One platform for patient access
      </h2>
      <div className={styles.trio}>
        {products
          .filter((product) => product.href !== current)
          .slice(0, 3)
          .map((product) => (
            <Link href={product.href} key={product.href}>
              <Plate src={product.image} tone="dark" sizes="(max-width: 900px) 100vw, 33vw" className={styles.trioCard}>
                <strong>{product.name}</strong>
                <div>
                  <p>{product.body}</p>
                  <span>Explore</span>
                </div>
              </Plate>
            </Link>
          ))}
      </div>
    </section>
  )
}

export function CtaBand() {
  return (
    <Plate src="/marketing/plates/cta-band.jpg" tone="dark" sizes="100vw" className={styles.ctaBand}>
      <h2>Let’s redesign one patient-access workflow together.</h2>
      <WorkWithUsLink className={styles.pill}>
        Build with us
      </WorkWithUsLink>
    </Plate>
  )
}

export function Visual({ image, vignette }: { image: string; vignette: Vignette }) {
  return (
    <Plate src={image} tone="dark" sizes="(max-width: 900px) 100vw, 55vw" className={styles.accordionVisual}>
      <VignettePanel vignette={vignette} />
    </Plate>
  )
}

export const iconProps = { size: 22, strokeWidth: 1.5, "aria-hidden": true } as const

export function AgentsPageContent() {
  return (
    <MarketingFrame current="/platform/agents">
      <PageHero
        plate="/marketing/plates/agents-hero.jpg"
        eyebrow="Acuity Agents"
        title="AI agents for the patient phone line."
        lead="Acuity Agents answer patient calls, book in your practice management system, and hand everything else to your staff with context."
      />

      <section className={styles.section} aria-labelledby="agent-work">
        <h2 className={styles.sectionTitle} id="agent-work">
          The work an agent takes off the front desk
        </h2>
        <Tiles
          items={[
            {
              title: "Answer the call",
              body: "Common questions, scheduling requests, and after-hours calls, answered from your practice’s own knowledge base.",
              image: "/marketing/textures/g.jpg",
              tone: "dark",
              vignette: vignettes.answerCall,
            },
            {
              title: "Book in your system",
              body: "Appointments booked directly in AdvancedMD with your providers, locations, appointment types, and rules.",
              image: "/marketing/textures/h.jpg",
              tone: "light",
              vignette: vignettes.booked,
            },
            {
              title: "Hand off with context",
              body: "Anything the agent can’t finish becomes a staff task with the call and what the patient needs.",
              image: "/marketing/tiles/front-desk.jpg",
              tone: "dark",
            },
          ]}
        />
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="agent-fit">
        <h2 className={styles.sectionTitle} id="agent-fit">
          Built around how your practice works
        </h2>
        <FeatureAccordion
          items={[
            {
              title: "Your scheduling rules",
              body: "Each agent books with your providers, locations, appointment types, and the rules that decide who sees whom.",
              visual: <Visual image="/marketing/textures/i.jpg" vignette={vignettes.schedulingRules} />,
            },
            {
              title: "Your insurance list",
              body: "Callers hear whether your practice accepts their plan, from the insurance list your staff maintains.",
              visual: <Visual image="/marketing/textures/j.jpg" vignette={vignettes.insuranceList} />,
            },
            {
              title: "Your knowledge base",
              body: "Answers come from your practice’s own knowledge base, which your team keeps current with a history of every change.",
              visual: <Visual image="/marketing/textures/k.jpg" vignette={vignettes.knowledgeBase} />,
            },
            {
              title: "Tested against real scenarios",
              body: "Agents are built as code and pressure-tested with LiveKit Simulations against patient profiles and edge cases.",
              visual: <Visual image="/marketing/textures/l.jpg" vignette={vignettes.scenarios} />,
            },
          ]}
        />
      </section>

      <CaseStudies stories={stories} />

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="agent-features">
        <h2 className={styles.sectionTitle} id="agent-features">
          Built to run inside a medical practice
        </h2>
        <FeatureGrid
          items={[
            { icon: <MoonStar {...iconProps} />, title: "After-hours coverage", body: "Calls that arrive after the office closes still get answered." },
            { icon: <CalendarCheck {...iconProps} />, title: "Direct booking", body: "Appointments land in AdvancedMD, not in a message queue." },
            { icon: <FileText {...iconProps} />, title: "Every call transcribed", body: "Staff can review each call the agent handled, with the full transcript." },
            { icon: <BarChart3 {...iconProps} />, title: "Measured", body: "Bookings, call volume, and call duration, tracked day by day." },
            { icon: <ShieldCheck {...iconProps} />, title: "HIPAA safeguards", body: "Built with the privacy and security controls described on our Security page." },
            { icon: <Code2 {...iconProps} />, title: "Built as code", body: "Each agent is tailored to one practice, not configured from a template." },
          ]}
        />
      </section>

      <PlatformTrio current="/platform/agents" />
      <CtaBand />
    </MarketingFrame>
  )
}

export function SystemsPageContent() {
  return (
    <MarketingFrame current="/platform/systems">
      <PageHero
        plate="/marketing/plates/systems-hero.jpg"
        eyebrow="Acuity Systems"
        title="The staff workspace behind every agent."
        lead="The requests agents hand off, the calls they handle, and the numbers that show whether it is working, in one place."
      />

      <section className={styles.section} aria-labelledby="systems-why">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="systems-why">
            Agents do the routine. Staff see everything.
          </h2>
          <ul className={styles.checkList}>
            <li><Check size={18} aria-hidden="true" /> Work arrives as tasks, not voicemails to transcribe.</li>
            <li><Check size={18} aria-hidden="true" /> Staff call and text patients back without switching tools.</li>
            <li><Check size={18} aria-hidden="true" /> Every call the agent handled is there to review.</li>
          </ul>
        </div>
        <Tiles
          items={[
            {
              title: "Task inbox",
              body: "Requests an agent could not finish arrive as tasks, with the call and what the patient needs.",
              image: "/marketing/textures/a.jpg",
              tone: "light",
              vignette: vignettes.taskInbox,
            },
            {
              title: "Calls and texts",
              body: "Call and text patients back from the same workspace.",
              image: "/marketing/textures/b.jpg",
              tone: "dark",
              vignette: vignettes.textThread,
            },
            {
              title: "Call history",
              body: "Review every call your agent handled, with the full transcript.",
              image: "/marketing/textures/c.jpg",
              tone: "dark",
              vignette: vignettes.callHistory,
            },
          ]}
        />
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="systems-features">
        <h2 className={styles.sectionTitle} id="systems-features">
          Everything your team needs to run it
        </h2>
        <FeatureGrid
          items={[
            { icon: <BarChart3 {...iconProps} />, title: "Analytics", body: "Bookings, call volume, and call duration, day by day." },
            { icon: <Users {...iconProps} />, title: "Staff activity", body: "See the work your team completes alongside the agent." },
            { icon: <BookOpen {...iconProps} />, title: "Knowledge base", body: "Keep the agent’s answers current, with a history of every change." },
            { icon: <ShieldCheck {...iconProps} />, title: "Insurance list", body: "Keep the plans your practice accepts current. The agent uses the same list." },
            { icon: <Bot {...iconProps} />, title: "Agent overview", body: "See what your agent does and the tools it can use." },
            { icon: <MapPin {...iconProps} />, title: "Locations", body: "Scope the work and the numbers by location." },
          ]}
        />
      </section>

      <PlatformTrio current="/platform/systems" />
      <CtaBand />
    </MarketingFrame>
  )
}

export function TeammatesPageContent() {
  return (
    <MarketingFrame current="/platform/teammates">
      <PageHero
        plate="/marketing/plates/teammates-hero.jpg"
        eyebrow="Acuity Teammates"
        title="A personal AI agent for everyone on your staff."
        lead="Acuity Teammates connect to the systems your practice runs on and own work from request to outcome, within the access your practice grants."
      />

      <section className={styles.section} aria-labelledby="teammates-work">
        <h2 className={styles.sectionTitle} id="teammates-work">
          Put Teammates to work across your practice
        </h2>
        <Tiles
          items={[
            {
              title: "Connected to your systems",
              body: "Teammates work in your practice management system and the Acuity workspace, so they already know the schedule, the patients, and the open tasks.",
              image: "/marketing/textures/e.jpg",
              tone: "dark",
              vignette: vignettes.connected,
            },
            {
              title: "Give it a goal",
              body: "Assign a task or a goal, like working this month’s recall list. It plans the work and reports back with the result.",
              image: "/marketing/textures/d.jpg",
              tone: "light",
              vignette: vignettes.goal,
            },
            {
              title: "Briefed like a colleague",
              body: "Assign work in the Acuity workspace, Slack, Teams, or email. Updates, risk flags, and approvals come back to the same thread.",
              image: "/marketing/textures/f.jpg",
              tone: "dark",
              vignette: vignettes.briefing,
            },
          ]}
        />
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="teammates-tasks">
        <h2 className={styles.sectionTitle} id="teammates-tasks">
          The work a Teammate takes off your desk
        </h2>
        <FeatureAccordion
          items={[
            {
              title: "Work the recall list",
              body: "Reach patients who are due for a visit by call or text, and book them in your practice management system.",
              visual: <Visual image="/marketing/textures/g.jpg" vignette={vignettes.recallList} />,
            },
            {
              title: "Close the loop on tasks",
              body: "Pick up tasks from the Acuity task inbox and follow each one through to a recorded outcome.",
              visual: <Visual image="/marketing/textures/i.jpg" vignette={vignettes.closeLoop} />,
            },
            {
              title: "Check coverage before the visit",
              body: "Check eligibility ahead of appointments and flag the patients whose coverage needs a person.",
              visual: <Visual image="/marketing/textures/h.jpg" vignette={vignettes.coverage} />,
            },
          ]}
        />
      </section>

      <section className={styles.section} aria-labelledby="teammates-owner">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="teammates-owner">
            Every Teammate has a human owner.
          </h2>
          <ul className={styles.checkList}>
            <li><Check size={18} aria-hidden="true" /> Each Teammate belongs to one staff member, who sets what it can do.</li>
            <li><Check size={18} aria-hidden="true" /> Bookings, cancellations, and messages to patients can wait for its owner’s approval.</li>
            <li><Check size={18} aria-hidden="true" /> Every action and approval is recorded, so the practice can verify the work.</li>
          </ul>
        </div>
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="teammates-channels">
        <h2 className={styles.channelTitle} id="teammates-channels">
          Teammates work where your staff already do.
        </h2>
        <p className={styles.sectionLead}>
          Message a Teammate the way you would message a colleague. It takes the request in the channel your team already uses and answers in the same place.
        </p>
        <ul className={styles.channelGrid}>
          {channels.map((channel) => (
            <li key={channel.name}>
              {channel.mark}
              <h3>{channel.name}</h3>
              <p>{channel.body}</p>
            </li>
          ))}
        </ul>
      </section>

      <section className={styles.section} aria-labelledby="teammates-trust">
        <h2 className={styles.sectionTitle} id="teammates-trust">
          Built for patient data
        </h2>
        <FeatureGrid
          items={[
            { icon: <ShieldCheck {...iconProps} />, title: "Data stays in your environment", body: "Teammates run under the HIPAA safeguards on our Security page, and the patient data they read and write stays there." },
            { icon: <BadgeCheck {...iconProps} />, title: "Secured like an employee", body: "Each Teammate has its own identity and the same location scope and access controls as your staff." },
            { icon: <Lock {...iconProps} />, title: "Governed access", body: "A Teammate reaches only what its work requires. Commitments to patients wait for its owner’s sign-off." },
          ]}
        />
      </section>

      <PlatformTrio current="/platform/teammates" />
      <CtaBand />
    </MarketingFrame>
  )
}

export function DeploymentPageContent() {
  return (
    <MarketingFrame current="/platform/deployment">
      <PageHero
        plate="/marketing/plates/deployment-hero.jpg"
        eyebrow="Deployment"
        title="Deployment is where practice AI succeeds or fails."
        lead="Our founders go on-site, build the agent around your workflow, and stay through rollout until your team owns it."
      />

      <section className={styles.section} aria-labelledby="deployment-team">
        <div className={styles.statRow}>
          <div>
            <h2 className={styles.sectionTitle} id="deployment-team">
              Embedded with your team
            </h2>
            <p className={styles.sectionLead}>
              The same people who build the agent sit with the staff who run the phones. Not a remote vendor: a team that
              stays involved from diagnosis through review.
            </p>
          </div>
          <p className={styles.stat}>
            <strong>80%</strong>
            <span>Calls fully contained by AI agents, per LiveKit’s case study.</span>
          </p>
        </div>
        <div className={styles.split}>
          <Plate src="/marketing/textures/e.jpg" tone="dark" sizes="(max-width: 900px) 100vw, 50vw" className={styles.splitCard}>
            <h3>
              Engineering <span>Makes it work.</span>
            </h3>
            <p>Builds the agent, connects it to your practice management system, and tests changes against real patient scenarios.</p>
          </Plate>
          <div className={styles.splitCard}>
            <h3>
              Operations <span>Makes it matter.</span>
            </h3>
            <p>Redesigns the workflow with the people who run it, trains frontline staff, and manages the change.</p>
          </div>
        </div>
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="deployment-phases">
        <h2 className={styles.sectionTitle} id="deployment-phases">
          From Acuity-led to practice-owned, by design.
        </h2>
        <PhaseTabs
          phases={[
            {
              label: "Phase 01",
              title: "Baseline the work.",
              body: "Agree on volumes, failure modes, handoffs, and the KPIs that matter before anything is built.",
              tags: ["Call volumes", "Failure modes", "KPIs"],
            },
            {
              label: "Phase 02",
              title: "Redesign the workflow.",
              body: "Map the rules, exceptions, ownership, and new workflow with the people who run it.",
              tags: ["Scheduling rules", "Exceptions", "Ownership"],
            },
            {
              label: "Phase 03",
              title: "Test it in real operations.",
              body: "Launch a bounded pilot that tests the highest-risk assumptions where the work actually happens.",
              tags: ["Bounded pilot", "On-site launch", "Staff training"],
            },
            {
              label: "Phase 04",
              title: "Prove it, then expand.",
              body: "Compare results with the agreed KPIs, strengthen weak points, and expand when the evidence holds.",
              tags: ["KPI review", "Hardening", "Expansion"],
            },
          ]}
        />
      </section>

      <PlatformTrio current="/platform/deployment" />
      <CtaBand />
    </MarketingFrame>
  )
}

export function StrategyPageContent() {
  return (
    <MarketingFrame current="/platform/strategy">
      <PageHero
        plate="/marketing/plates/strategy-hero.jpg"
        eyebrow="Strategy"
        title="Start with one workflow. Prove it. Then scale."
        lead="We help practices choose the patient-access work worth automating first, agree on what success means, and expand only when the evidence holds."
      />

      <section className={styles.section} aria-labelledby="strategy-capabilities">
        <h2 className={styles.sectionTitle} id="strategy-capabilities">
          Two capabilities make it work
        </h2>
        <div className={styles.split} data-testid="strategy-capabilities">
          <Plate src="/marketing/textures/b.jpg" tone="dark" sizes="(max-width: 900px) 100vw, 50vw" className={styles.splitCard}>
            <h3>
              Agentic system design <span>The technology</span>
            </h3>
            <ul>
              <li>Data security + HIPAA safeguards</li>
              <li>Analytics + guardrails</li>
              <li>EMR integrations</li>
            </ul>
          </Plate>
          <div className={styles.splitCard}>
            <h3>
              Workflow transformation <span>The operation</span>
            </h3>
            <ul>
              <li>Change management</li>
              <li>Workflow redesign</li>
              <li>Frontline training</li>
            </ul>
          </div>
        </div>
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="strategy-questions">
        <h2 className={styles.sectionTitle} id="strategy-questions">
          The questions we answer first
        </h2>
        <FeatureGrid
          items={[
            { icon: <BarChart3 {...iconProps} />, title: "Where is the volume?", body: "Which calls arrive most, and which ones fail or wait the longest." },
            { icon: <CalendarCheck {...iconProps} />, title: "What counts as success?", body: "The KPIs we agree on before we build, and how we will measure them." },
            { icon: <Inbox {...iconProps} />, title: "Who owns each handoff?", body: "What the agent finishes, what staff finish, and how work moves between them." },
          ]}
        />
      </section>

      <section className={styles.section} aria-labelledby="strategy-commitment">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="strategy-commitment">
            Prove it in the operation. Then earn the right to scale.
          </h2>
          <ul className={styles.checkList}>
            <li><Check size={18} aria-hidden="true" /> Founders remain involved from diagnosis through executive review.</li>
            <li><Check size={18} aria-hidden="true" /> We go on-site to understand frontline reality and support launch.</li>
            <li><Check size={18} aria-hidden="true" /> Expansion waits for performance, handoffs, adoption, and ownership.</li>
            <li><Check size={18} aria-hidden="true" /> The practice gains capability at every stage.</li>
          </ul>
        </div>
      </section>

      <PlatformTrio current="/platform/strategy" />
      <CtaBand />
    </MarketingFrame>
  )
}

const aiReceptionistFaqs = [
  {
    question: "What is an AI receptionist for a medical practice?",
    answer:
      "An AI agent that answers your patient phone line, books appointments in your practice management system with your scheduling rules, and hands anything it can’t finish to your staff with the call and context attached.",
  },
  {
    question: "Can it book directly into AdvancedMD?",
    answer:
      "Yes. Acuity is an AdvancedMD marketplace partner. Appointments are booked while the patient is on the phone, and each booking comes back from AdvancedMD with an appointment ID your team can check.",
  },
  {
    question: "What happens when the AI can’t help a caller?",
    answer:
      "The agent transfers the call or creates a staff task with what the patient needs. Managers see transfers and follow-up tasks live in the Acuity workspace.",
  },
  {
    question: "Does it replace my front desk?",
    answer:
      "No. It takes the routine and after-hours call volume so your staff can focus on the patients and requests that need a person.",
  },
  {
    question: "How is patient information protected?",
    answer:
      "The safeguards we use are described on our Security, Privacy & HIPAA page.",
  },
] as const

export function FaqStructuredData({ faqs }: { faqs: readonly { question: string; answer: string }[] }) {
  const structuredData = {
    "@context": "https://schema.org",
    "@type": "FAQPage",
    mainEntity: faqs.map(({ question, answer }) => ({
      "@type": "Question",
      name: question,
      acceptedAnswer: { "@type": "Answer", text: answer },
    })),
  }

  return (
    <script
      dangerouslySetInnerHTML={{
        __html: JSON.stringify(structuredData).replace(/</g, "\\u003c"),
      }}
      type="application/ld+json"
    />
  )
}

export function AiReceptionistPageContent() {
  return (
    <MarketingFrame current="/ai-receptionist">
      <FaqStructuredData faqs={aiReceptionistFaqs} />
      <PageHero
        plate="/marketing/plates/agents-hero.jpg"
        eyebrow="AI Receptionist"
        title="An AI receptionist built around how your practice runs."
        lead="Acuity answers your patient line, books in your practice management system with your rules, and hands everything else to your staff with context. Built with your team, not configured from a template."
      />

      <section className={styles.section} aria-labelledby="receptionist-work">
        <h2 className={styles.sectionTitle} id="receptionist-work">
          What it handles
        </h2>
        <FeatureGrid
          items={[
            { icon: <CalendarCheck {...iconProps} />, title: "Scheduling", body: "New and existing patient appointments, reschedules, and cancellations, booked in your system." },
            { icon: <MoonStar {...iconProps} />, title: "After hours", body: "Nights and weekends answered, with bookings made while the patient is on the phone." },
            { icon: <BadgeCheck {...iconProps} />, title: "Insurance questions", body: "Callers hear whether you accept their plan, from the list your staff maintains." },
            { icon: <Inbox {...iconProps} />, title: "Handoffs", body: "Anything the agent can’t finish becomes a staff task with the call attached." },
            { icon: <MapPin {...iconProps} />, title: "Multi-location rules", body: "Books by provider, location, appointment type, plan, and specialty." },
            { icon: <BarChart3 {...iconProps} />, title: "Live visibility", body: "Managers see call volume, transfers, and tasks as they happen, and update office information the same day." },
          ]}
        />
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="receptionist-compare">
        <h2 className={styles.sectionTitle} id="receptionist-compare">
          An answering service takes a message. An AI receptionist books the visit.
        </h2>
        <div className={styles.compareTableWrap}>
          <table className={styles.compareTable}>
            <thead>
              <tr>
                <th scope="col" />
                <th scope="col">Answering service</th>
                <th scope="col">Acuity AI receptionist</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <th scope="row">Outcome of a call</th>
                <td>A message for staff to return</td>
                <td>An appointment in your system</td>
              </tr>
              <tr>
                <th scope="row">Busy moments</th>
                <td>One caller per person on shift</td>
                <td>Many callers at once</td>
              </tr>
              <tr>
                <th scope="row">Your scheduling rules</th>
                <td>Written instructions</td>
                <td>Built into the agent with your team</td>
              </tr>
              <tr>
                <th scope="row">Visibility</th>
                <td>Call logs</td>
                <td>Every call, transfer, and task in one workspace</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <CaseStudies stories={stories} />

      <section className={styles.section} aria-labelledby="faq">
        <h2 className={styles.sectionTitle} id="faq">
          Questions practices ask
        </h2>
        <dl className={styles.faqList}>
          {aiReceptionistFaqs.map(({ question, answer }) => (
            <div key={question}>
              <dt>{question}</dt>
              <dd>
                {answer}
                {question.startsWith("How is patient information") ? (
                  <>
                    {" "}
                    <Link href="/security">Read the Security page</Link>.
                  </>
                ) : null}
              </dd>
            </div>
          ))}
        </dl>
      </section>

      <PlatformTrio current="/ai-receptionist" />
      <CtaBand />
    </MarketingFrame>
  )
}
