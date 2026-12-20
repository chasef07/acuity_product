import Link from "next/link"
import { ArrowRight, BellRing, Cloud, EyeOff, FileSignature, Lock, ShieldCheck } from "lucide-react"

import { MarketingFrame } from "./enterprise-site"
import { FeatureGrid, iconProps, PageHero, Plate } from "./platform-pages"
import styles from "./platform.module.css"

const updated = { label: "December 19, 2026", iso: "2026-12-19" }
const description =
  "How Acuity Health protects patient information: HIPAA safeguards, encryption in transit and at rest, scoped access, and a signed Business Associate Agreement for every deployment."
const reviewEmail = "chase@acuityhealth.io"

const callPath = [
  {
    title: "Patient call",
    body: "The patient calls your practice line. The call reaches the agent over an encrypted connection.",
    tag: "TLS in transit",
  },
  {
    title: "Voice agent",
    body: "The agent is given only the information that call needs, and nothing from another practice.",
    tag: "Minimum necessary",
  },
  {
    title: "Acuity platform",
    body: "Calls, tasks, and transcripts are stored encrypted on Google Cloud in the United States.",
    tag: "AES-256 at rest",
  },
  {
    title: "Your system of record",
    body: "Appointments are written to your practice management system, which stays the source of truth.",
    tag: "Verified requests",
  },
]

const layers = [
  { name: "Sign-in", body: "A verified Google account, matched to an access grant your practice can revoke." },
  { name: "Access", body: "Practice boundary, location scope, and role decide what each person can open." },
  { name: "Application", body: "Requests are validated, webhooks are signature-checked, and recordings open through signed links." },
  { name: "Patient data", body: "Encrypted at rest, backed up daily, with seven days of point-in-time recovery." },
]

const response = [
  { title: "Detect", body: "Triage every report, alert, or unusual event." },
  { title: "Contain", body: "Stop suspected exposure and preserve the evidence." },
  { title: "Assess", body: "Establish scope, impact, and the obligations that apply." },
  { title: "Notify", body: "Tell affected customers as the agreement and law require." },
  { title: "Remediate", body: "Fix the cause, document it, and strengthen the control." },
]

function StructuredData() {
  const structuredData = {
    "@context": "https://schema.org",
    "@type": "WebPage",
    "@id": "https://acuityhealth.io/security#page",
    url: "https://acuityhealth.io/security",
    name: "Security, Privacy & HIPAA",
    description,
    dateModified: updated.iso,
    publisher: { "@id": "https://acuityhealth.io/#organization" },
    isPartOf: { "@id": "https://acuityhealth.io/#website" },
    inLanguage: "en-US",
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

function Flow({ steps, numbered }: { steps: Array<{ title: string; body: string; tag?: string }>; numbered?: boolean }) {
  return (
    <ol className={styles.flow} data-count={steps.length}>
      {steps.map((step, index) => (
        <li key={step.title}>
          {numbered ? <span className={styles.flowIndex}>{String(index + 1).padStart(2, "0")}</span> : null}
          <h3>{step.title}</h3>
          <p>{step.body}</p>
          {step.tag ? <span className={styles.flowTag}>{step.tag}</span> : null}
        </li>
      ))}
    </ol>
  )
}

function Layers({ depth = 0 }: { depth?: number }) {
  const layer = layers[depth]
  return (
    <div className={styles.layer} data-depth={depth}>
      <p>
        <strong>{layer.name}</strong>
        <span>{layer.body}</span>
      </p>
      {depth + 1 < layers.length ? <Layers depth={depth + 1} /> : null}
    </div>
  )
}

export function SecurityPageContent() {
  return (
    <MarketingFrame current="/security">
      <StructuredData />
      <PageHero
        plate="/marketing/plates/security-hero.jpg"
        eyebrow="Security, Privacy & HIPAA"
        title="Patient information is protected at every step."
        lead="We build to the HIPAA Security Rule, encrypt data in transit and at rest, and limit every person and every agent to what their work requires."
      />

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="call-path">
        <h2 className={styles.sectionTitle} id="call-path">
          How a patient call is protected
        </h2>
        <Flow steps={callPath} />
      </section>

      <section className={styles.section} aria-labelledby="access">
        <div className={styles.twoColumn}>
          <div>
            <h2 className={styles.sectionTitle} id="access">
              Access stops at the boundary your practice sets.
            </h2>
            <p className={styles.sectionLead}>
              A login alone opens nothing. Each person reaches only the practice, locations, and work their role
              allows, and your practice can remove that access at any time.
            </p>
          </div>
          <div className={styles.boundary} role="img" aria-label="A practice boundary containing two locations, each with its own staff roles. Other practices sit outside the boundary with no access.">
            <p className={styles.boundaryLabel}>Your practice</p>
            <div className={styles.boundaryLocations}>
              <div>
                <p>Main Street</p>
                <span>Front desk</span>
                <span>Manager</span>
              </div>
              <div>
                <p>Lakeside</p>
                <span>Front desk</span>
              </div>
            </div>
            <p className={styles.boundaryOutside}>Other practices · No access</p>
          </div>
        </div>
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="layers">
        <div className={styles.twoColumn}>
          <div>
            <h2 className={styles.sectionTitle} id="layers">
              Four layers stand between the internet and patient data.
            </h2>
            <p className={styles.sectionLead}>
              Each service runs under its own identity with its own database credentials, and secrets are supplied at
              runtime, never stored in code. One failure does not open the rest.
            </p>
          </div>
          <Layers />
        </div>
      </section>

      <section className={styles.section} aria-labelledby="standards">
        <h2 className={styles.sectionTitle} id="standards">
          The standards we build to
        </h2>
        <FeatureGrid
          items={[
            {
              icon: <ShieldCheck {...iconProps} />,
              title: "HIPAA Security Rule",
              body: "Administrative, physical, and technical safeguards for electronic protected health information. 45 CFR Part 164, Subpart C.",
            },
            {
              icon: <EyeOff {...iconProps} />,
              title: "Minimum necessary",
              body: "Agents, staff, and service providers are given only what the work requires. 45 CFR § 164.502(b).",
            },
            {
              icon: <FileSignature {...iconProps} />,
              title: "Business Associate Agreements",
              body: "A signed agreement governs every deployment that handles protected health information. 45 CFR § 164.504(e).",
            },
            {
              icon: <Lock {...iconProps} />,
              title: "Encryption",
              body: "AES-256 at rest (FIPS 197) and TLS in transit, with HTTP Strict Transport Security enforced (RFC 6797).",
            },
            {
              icon: <BellRing {...iconProps} />,
              title: "Breach notification",
              body: "Affected customers are notified as the agreement and the law require. 45 CFR §§ 164.400–414.",
            },
            {
              icon: <Cloud {...iconProps} />,
              title: "Audited infrastructure",
              body: "Hosted on Google Cloud in the United States, on infrastructure independently audited against SOC 2 and ISO/IEC 27001.",
            },
          ]}
        />
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="incidents">
        <h2 className={styles.sectionTitle} id="incidents">
          If something goes wrong, we act in this order
        </h2>
        <Flow steps={response} numbered />
      </section>

      <section className={styles.section} aria-labelledby="responsibility">
        <h2 className={styles.sectionTitle} id="responsibility">
          Security is shared, and each side is written down
        </h2>
        <div className={styles.split}>
          <Plate src="/marketing/textures/j.jpg" tone="dark" sizes="(max-width: 960px) 100vw, 55vw" className={styles.splitCard}>
            <h3>
              Acuity <span>What we protect</span>
            </h3>
            <ul>
              <li>Access to the service and the credentials we manage</li>
              <li>The workflows your practice approved, enforced as configured</li>
              <li>Incident response for everything in our scope</li>
            </ul>
          </Plate>
          <div className={styles.splitCard}>
            <h3>
              Your practice <span>What you control</span>
            </h3>
            <ul>
              <li>Who has access, and removing it when someone leaves</li>
              <li>Workflow approvals, patient notices, and escalation paths</li>
              <li>Your own devices, network, and system of record</li>
            </ul>
          </div>
        </div>
        <p className={styles.footnote}>
          Acuity supports administrative patient access. It does not diagnose, triage, prescribe, or replace emergency
          services. See also our <Link href="/privacy-policy">Privacy Policy</Link> and{" "}
          <Link href="/terms-of-service">Terms of Service</Link>. Last updated{" "}
          <time dateTime={updated.iso}>{updated.label}</time>.
        </p>
      </section>

      <Plate src="/marketing/plates/cta-band.jpg" tone="dark" sizes="100vw" className={styles.ctaBand}>
        <h2>Start a confidential security review.</h2>
        <a className={styles.pill} href={`mailto:${reviewEmail}`}>
          {reviewEmail} <ArrowRight size={16} aria-hidden="true" />
        </a>
      </Plate>
    </MarketingFrame>
  )
}
