import type { ReactNode } from "react"
import Link from "next/link"
import { ArrowRight, Check } from "lucide-react"

import { siteConfig } from "@/lib/site"

import { CaseStudies } from "./case-studies"
import { MarketingFrame, type MarketingRoute } from "./enterprise-site"
import { CtaBand, FeatureGrid, PageHero } from "./platform-pages"
import { stories } from "./stories"
import styles from "./platform.module.css"

type SolutionFaq = {
  question: string
  answer: string
}

export type SolutionPageSpec = {
  route: MarketingRoute
  plate: string
  eyebrow: string
  title: string
  lead: string
  serviceName: string
  serviceDescription: string
  highlights?: {
    title: string
    items: string[]
  }
  features: {
    title: string
    items: Array<{ icon: ReactNode; title: string; body: string }>
  }
  steps?: {
    title: string
    items: Array<{ title: string; body: string }>
  }
  comparison?: {
    title: string
    rows: Array<{ traditional: string; acuity: string }>
  }
  showStories?: boolean
  faqs: {
    title: string
    items: SolutionFaq[]
  }
  related: Array<{ href: string; label: string; body: string }>
}

function JsonLd({ data }: { data: object }) {
  return (
    <script
      type="application/ld+json"
      dangerouslySetInnerHTML={{ __html: JSON.stringify(data).replace(/</g, "\\u003c") }}
    />
  )
}

export function FaqSection({ title, items }: { title: string; items: SolutionFaq[] }) {
  return (
    <section className={styles.section} aria-labelledby="faq-title">
      <JsonLd
        data={{
          "@context": "https://schema.org",
          "@type": "FAQPage",
          mainEntity: items.map(({ question, answer }) => ({
            "@type": "Question",
            name: question,
            acceptedAnswer: { "@type": "Answer", text: answer },
          })),
        }}
      />
      <div className={styles.twoColumn}>
        <h2 className={styles.sectionTitle} id="faq-title">
          {title}
        </h2>
        <dl className={styles.faqList}>
          {items.map(({ question, answer }) => (
            <div key={question}>
              <dt>{question}</dt>
              <dd>{answer}</dd>
            </div>
          ))}
        </dl>
      </div>
    </section>
  )
}

export function RelatedLinks({ links }: { links: SolutionPageSpec["related"] }) {
  return (
    <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="related-title">
      <h2 className={styles.sectionTitle} id="related-title">
        Keep exploring
      </h2>
      <ul className={styles.relatedList}>
        {links.map((link) => (
          <li key={link.href}>
            <Link href={link.href}>
              <strong>{link.label}</strong>
              <span>{link.body}</span>
              <ArrowRight size={18} aria-hidden="true" />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}

export function SolutionPageContent({ spec }: { spec: SolutionPageSpec }) {
  const url = new URL(spec.route, siteConfig.url).toString()

  return (
    <MarketingFrame current={spec.route}>
      <JsonLd
        data={{
          "@context": "https://schema.org",
          "@type": "Service",
          name: spec.serviceName,
          serviceType: spec.serviceName,
          description: spec.serviceDescription,
          url,
          provider: { "@id": `${siteConfig.url}/#organization` },
          areaServed: { "@type": "Country", name: "United States" },
        }}
      />
      <PageHero plate={spec.plate} eyebrow={spec.eyebrow} title={spec.title} lead={spec.lead} />

      {spec.highlights ? (
        <section className={styles.section} aria-labelledby="highlights-title">
          <div className={styles.twoColumn}>
            <h2 className={styles.sectionTitle} id="highlights-title">
              {spec.highlights.title}
            </h2>
            <ul className={styles.checkList}>
              {spec.highlights.items.map((item) => (
                <li key={item}>
                  <Check size={18} aria-hidden="true" /> {item}
                </li>
              ))}
            </ul>
          </div>
        </section>
      ) : null}

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="features-title">
        <h2 className={styles.sectionTitle} id="features-title">
          {spec.features.title}
        </h2>
        <FeatureGrid items={spec.features.items} />
      </section>

      {spec.steps ? (
        <section className={styles.section} aria-labelledby="steps-title">
          <h2 className={styles.sectionTitle} id="steps-title">
            {spec.steps.title}
          </h2>
          <ol className={styles.stepList}>
            {spec.steps.items.map((step, index) => (
              <li key={step.title}>
                <span>{String(index + 1).padStart(2, "0")}</span>
                <h3>{step.title}</h3>
                <p>{step.body}</p>
              </li>
            ))}
          </ol>
        </section>
      ) : null}

      {spec.comparison ? (
        <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="comparison-title">
          <h2 className={styles.sectionTitle} id="comparison-title">
            {spec.comparison.title}
          </h2>
          <table className={styles.comparison}>
            <thead>
              <tr>
                <th scope="col">Traditional answering service</th>
                <th scope="col">Acuity Health</th>
              </tr>
            </thead>
            <tbody>
              {spec.comparison.rows.map((row) => (
                <tr key={row.acuity}>
                  <td>{row.traditional}</td>
                  <td>{row.acuity}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      ) : null}

      {spec.showStories ? <CaseStudies stories={stories} /> : null}

      <FaqSection title={spec.faqs.title} items={spec.faqs.items} />
      <RelatedLinks links={spec.related} />
      <CtaBand />
    </MarketingFrame>
  )
}
