import Link from "next/link"
import {
  ArrowRight,
  ArrowUpRight,
  Cable,
  CalendarCheck,
  CalendarClock,
  CalendarX,
  Check,
  Eye,
  Hash,
  ShieldPlus,
  UserPlus,
  Workflow,
} from "lucide-react"

import { CaseStudies } from "./case-studies"
import { MarketingFrame } from "./enterprise-site"
import { FeatureAccordion } from "./platform-interactive"
import {
  CtaBand,
  FaqStructuredData,
  FeatureGrid,
  iconProps,
  PageHero,
  Plate,
  PlatformTrio,
  Visual,
} from "./platform-pages"
import { VignettePanel, vignettes } from "./platform-vignettes"
import {
  advancedMdListingUrl,
  liveKitCaseStudyUrl,
  modMedListingUrl,
  stories,
} from "./stories"
import { WorkWithUsLink } from "./work-with-us-link"
import styles from "./platform.module.css"

const arrow = <ArrowUpRight size={16} aria-hidden="true" />

export function IntegrationsPageContent() {
  return (
    <MarketingFrame current="/integrations">
      <PageHero
        plate="/marketing/plates/integrations-hero.jpg"
        eyebrow="Partnerships & Integrations"
        title="Agents that work inside the systems your practice already runs."
        lead="Acuity is an AdvancedMD marketplace partner, is listed on the ModMed SynapSYS Marketplace, and builds its voice agents on LiveKit."
      />

      <section className={styles.section} aria-labelledby="marketplace-title">
        <h2 className={styles.sectionTitle} id="marketplace-title">
          Listed on the marketplaces your practice already uses
        </h2>
        <div className={styles.partners}>
          <Plate
            src="/marketing/textures/c.jpg"
            tone="dark"
            sizes="(max-width: 960px) 100vw, 50vw"
            className={`${styles.partnerCard} ${styles.anchor}`}
            id="advancedmd"
          >
            <p className={styles.partnerLabel}>
              <span>EHR & PMS</span>
              <span>Marketplace partner</span>
            </p>
            <VignettePanel vignette={vignettes.hubBooking} />
            <div>
              <h3>AdvancedMD</h3>
              <p>
                Agents read your providers, locations, appointment types, and live schedule from AdvancedMD, then book
                the visit while the patient is on the phone.
              </p>
              <div className={styles.actions}>
                <Link className={styles.pill} href="/integrations/advancedmd">
                  Explore the AdvancedMD integration <ArrowRight size={16} aria-hidden="true" />
                </Link>
                <a className={styles.arrowLink} href={advancedMdListingUrl} target="_blank" rel="noopener">
                  View our marketplace listing {arrow}
                </a>
              </div>
            </div>
          </Plate>

          <Plate
            src="/marketing/textures/d.jpg"
            tone="light"
            sizes="(max-width: 960px) 100vw, 50vw"
            className={`${styles.partnerCard} ${styles.anchor}`}
            id="modmed"
          >
            <p className={styles.partnerLabel}>
              <span>EHR & PMS</span>
              <span>SynapSYS Marketplace</span>
            </p>
            <VignettePanel vignette={vignettes.hubListing} />
            <div>
              <h3>ModMed</h3>
              <p>
                Practices on ModMed can find Acuity on the SynapSYS Marketplace. We build each agent around your
                scheduling rules and workflows, and scope the work with your team before rollout.
              </p>
              <div className={styles.actions}>
                <a className={styles.pill} data-tone="ink" href={modMedListingUrl} target="_blank" rel="noopener">
                  View our SynapSYS Marketplace listing {arrow}
                </a>
              </div>
            </div>
          </Plate>
        </div>
      </section>

      <section
        className={`${styles.section} ${styles.sectionCanvas} ${styles.anchor}`}
        aria-labelledby="livekit-title"
        id="livekit"
      >
        <h2 className={styles.sectionTitle} id="livekit-title">
          Voice agents built on LiveKit
        </h2>
        <p className={styles.sectionLead}>
          Every Acuity voice agent runs on LiveKit. We test each release against patient scenarios before a patient
          hears it.
        </p>
        <div className={styles.split}>
          <Plate src="/marketing/textures/k.jpg" tone="dark" sizes="(max-width: 960px) 100vw, 55vw" className={styles.splitCard}>
            <VignettePanel vignette={vignettes.hubSimulation} />
            <h3>
              Tested before release <span>LiveKit Simulations</span>
            </h3>
            <p>Simulated callers talk to the real agent over audio, so a change is checked against edge cases first.</p>
          </Plate>
          <div className={styles.splitCard}>
            <p className={styles.stat}>
              <strong>80%</strong>
              <span>Calls fully contained by AI agents, per LiveKit’s case study.</span>
            </p>
            <h3>
              Built as code <span>Not configured from a template</span>
            </h3>
            <p>Each agent is written for one practice, with its providers, locations, and rules.</p>
            <div className={styles.actions}>
              <a className={styles.pill} data-tone="ink" href={liveKitCaseStudyUrl} target="_blank" rel="noopener">
                Read the LiveKit case study {arrow}
              </a>
            </div>
          </div>
        </div>
      </section>

      <section className={styles.section} aria-labelledby="more-partners">
        <h2 className={styles.sectionTitle} id="more-partners">
          More partners and systems
        </h2>
        <FeatureGrid
          items={[
            {
              icon: <Eye {...iconProps} />,
              title: "Whitecotton Vision",
              body: "Our sales and implementation partner in eye care. Their team helps ophthalmology and optometry practices assess fit and supports rollout.",
              action: (
                <a className={styles.arrowLink} href="https://whitecottonvision.com/acuity-health" target="_blank" rel="noopener">
                  Acuity with Whitecotton Vision {arrow}
                </a>
              ),
            },
            {
              icon: <Cable {...iconProps} />,
              title: "Other EHR & PMS systems",
              body: "We scope new connections with each practice, including Nextech, athenahealth, and Compulink.",
            },
            {
              icon: <Workflow {...iconProps} />,
              title: "A system we haven’t listed",
              body: "Tell us what you run. We assess a custom connection around the work your practice needs done.",
              action: (
                <Link className={styles.arrowLink} href="/work-with-us">
                  Talk to us <ArrowRight size={16} aria-hidden="true" />
                </Link>
              ),
            },
          ]}
        />
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="integration-setup">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="integration-setup">
            How integration setup works
          </h2>
          <ul className={styles.checkList}>
            <li><Check size={18} aria-hidden="true" /> We map the work with your team: scheduling rules, insurance requirements, and the moments that need staff.</li>
            <li><Check size={18} aria-hidden="true" /> We confirm system access, then build the agent against your real setup.</li>
            <li><Check size={18} aria-hidden="true" /> We verify the connection before rollout, and your team stays involved as we refine it.</li>
          </ul>
        </div>
      </section>

      <PlatformTrio current="/integrations" />
      <CtaBand />
    </MarketingFrame>
  )
}

const marketplaceInquiryUrl =
  "/work-with-us?utm_source=advancedmd_marketplace&utm_medium=referral&utm_campaign=amd_marketplace"

const advancedMdFaqs = [
  {
    question: "Is there an AI receptionist for AdvancedMD?",
    answer:
      "Yes. Acuity’s AI agent answers your practice’s patient calls, books in AdvancedMD, and hands anything it can’t finish to your staff.",
  },
  {
    question: "Can AI schedule appointments in AdvancedMD?",
    answer:
      "Yes. The agent reads your appointment types and live schedule, then books, reschedules, or cancels visits in AdvancedMD, following the rules your practice sets.",
  },
  {
    question: "What does setup involve?",
    answer:
      "We review your AdvancedMD scheduler setup and scheduling workflows with your team, confirm the access the integration needs, and agree on the work your agent should handle before rollout.",
  },
  {
    question: "Does AdvancedMD stay our source of truth?",
    answer:
      "Yes. AdvancedMD remains the system of record for scheduling, patient information, and insurance. The agent reads from it and writes appointments back to it.",
  },
  {
    question: "What happens when the agent can’t book?",
    answer:
      "It transfers the call or creates a staff task with what the patient needs, so your team finishes the request with the context in front of them.",
  },
] as const

export function AdvancedMDPageContent() {
  return (
    <MarketingFrame current="/integrations/advancedmd">
      <FaqStructuredData faqs={advancedMdFaqs} />
      <PageHero
        plate="/marketing/plates/advancedmd-hero.jpg"
        eyebrow="AdvancedMD · Marketplace partner"
        title="AI agents for AdvancedMD."
        lead="Acuity answers patient calls and books directly in AdvancedMD, working from the scheduler setup, appointment types, and rules your practice already has."
        actions={
          <>
            <a className={styles.pill} href={advancedMdListingUrl} target="_blank" rel="noopener">
              View our AdvancedMD Marketplace listing {arrow}
            </a>
            <WorkWithUsLink className={styles.arrowLink}>
              Discuss AdvancedMD <ArrowRight size={16} aria-hidden="true" />
            </WorkWithUsLink>
          </>
        }
      />

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="amd-arrival">
        <h2 className={styles.sectionTitle} id="amd-arrival">
          Found us on the AdvancedMD Marketplace?
        </h2>
        <p className={styles.sectionLead}>
          Tell us how your practice handles calls and scheduling today. We’ll review your AdvancedMD setup with your
          team and agree on what an agent should handle first.
        </p>
        <div className={styles.actions}>
          <Link className={styles.pill} data-tone="ink" href={marketplaceInquiryUrl}>
            Request a working session <ArrowRight size={16} aria-hidden="true" />
          </Link>
        </div>
      </section>

      <section className={styles.section} aria-labelledby="amd-marketplace">
        <h2 className={styles.sectionTitle} id="amd-marketplace">
          An AdvancedMD Marketplace partner
        </h2>
        <div className={styles.split}>
          <Plate src="/marketing/textures/a.jpg" tone="light" sizes="(max-width: 960px) 100vw, 55vw" className={styles.splitCard}>
            <VignettePanel vignette={vignettes.amdListing} />
            <h3>
              Listed on the AdvancedMD Marketplace <span>Find Acuity Health where you manage your integrations</span>
            </h3>
            <div className={styles.actions}>
              <a className={styles.pill} data-tone="ink" href={advancedMdListingUrl} target="_blank" rel="noopener">
                Open the marketplace listing {arrow}
              </a>
            </div>
          </Plate>
          <div className={styles.splitCard}>
            <h3>
              AdvancedMD stays your system of record <span>Acuity adds the agents</span>
            </h3>
            <p>
              Scheduling, patient information, and insurance stay in AdvancedMD. Agents answer calls, book appointments,
              and turn exceptions into staff work, without a second schedule to maintain.
            </p>
          </div>
        </div>
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="amd-reads">
        <h2 className={styles.sectionTitle} id="amd-reads">
          What the agent reads from your AdvancedMD
        </h2>
        <FeatureAccordion
          items={[
            {
              title: "Your scheduler setup",
              body: "Each schedule column, with its provider, location, hours, slot length, and work week, read from AdvancedMD instead of retyped into another tool.",
              visual: <Visual image="/marketing/textures/e.jpg" vignette={vignettes.amdColumns} />,
            },
            {
              title: "Your appointment types",
              body: "The agent books with your AdvancedMD appointment types, matched per office to new or established, adult or pediatric, and post-op visits.",
              visual: <Visual image="/marketing/textures/f.jpg" vignette={vignettes.amdAppointmentTypes} />,
            },
            {
              title: "Your live schedule",
              body: "Existing appointments and block holds are read before a time is offered, so callers only hear openings that are really open.",
              visual: <Visual image="/marketing/textures/b.jpg" vignette={vignettes.amdOpenings} />,
            },
            {
              title: "Your patients and carriers",
              body: "The agent finds the caller’s record, sees their visit history, and matches their plan to an AdvancedMD carrier your practice accepts.",
              visual: <Visual image="/marketing/textures/l.jpg" vignette={vignettes.amdPatient} />,
            },
          ]}
        />
      </section>

      <section className={styles.section} aria-labelledby="amd-writes">
        <h2 className={styles.sectionTitle} id="amd-writes">
          What it writes back
        </h2>
        <FeatureGrid
          items={[
            { icon: <CalendarCheck {...iconProps} />, title: "Appointments booked", body: "The visit lands on the right column in AdvancedMD while the patient is still on the phone." },
            { icon: <CalendarClock {...iconProps} />, title: "Reschedules", body: "A patient moves their own visit to another opening without waiting for a callback." },
            { icon: <CalendarX {...iconProps} />, title: "Cancellations", body: "Cancelled visits come off the schedule, so the time can be offered to the next caller." },
            { icon: <UserPlus {...iconProps} />, title: "New patients", body: "New callers get a patient record created in AdvancedMD before the visit is booked." },
            { icon: <ShieldPlus {...iconProps} />, title: "Insurance on file", body: "The carrier the caller gives is added to their record for your team to review." },
            { icon: <Hash {...iconProps} />, title: "An ID for every booking", body: "Each booking comes back with an AdvancedMD appointment ID your team can check." },
          ]}
        />
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="amd-rules">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="amd-rules">
            Your rules sit on top of your AdvancedMD setup.
          </h2>
          <ul className={styles.checkList}>
            <li><Check size={18} aria-hidden="true" /> Who sees whom: the providers, locations, and visit types each kind of patient can book.</li>
            <li><Check size={18} aria-hidden="true" /> Which plans each doctor accepts at each office, from the list your staff maintains.</li>
            <li><Check size={18} aria-hidden="true" /> When to stop and hand the request to staff instead of booking.</li>
          </ul>
        </div>
      </section>

      <CaseStudies stories={stories.filter((story) => story.href !== "/integrations/advancedmd")} />

      <section className={styles.section} aria-labelledby="amd-faq">
        <h2 className={styles.sectionTitle} id="amd-faq">
          Questions AdvancedMD practices ask
        </h2>
        <dl className={styles.faqList}>
          {advancedMdFaqs.map(({ question, answer }) => (
            <div key={question}>
              <dt>{question}</dt>
              <dd>{answer}</dd>
            </div>
          ))}
        </dl>
        <div className={styles.actions}>
          <Link className={styles.arrowLink} href="/integrations">
            All partnerships & integrations <ArrowRight size={16} aria-hidden="true" />
          </Link>
        </div>
      </section>

      <PlatformTrio current="/integrations/advancedmd" />
      <CtaBand />
    </MarketingFrame>
  )
}
