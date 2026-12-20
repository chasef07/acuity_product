import type { StaticImageData } from "next/image"
import Image from "next/image"

import { cn } from "@/lib/utils"

import { MarketingFrame } from "./enterprise-site"
import { CtaBand, PageHero, PlatformTrio } from "./platform-pages"
import site from "./enterprise-site.module.css"
import styles from "./platform.module.css"

import chasePortrait from "../../../public/marketing/chase-fagen-v2.png"
import kylePortrait from "../../../public/marketing/kyle-shechtman-2026.png"
import venincasaPortrait from "../../../public/marketing/michael-venincasa-md.jpg"
import puertoRicoTalk from "../../../public/marketing/speaking-puerto-rico-2026.jpg"

const talks = [
  {
    date: "Oct 2026",
    title: "AI in Focus: Using AI in Eye Care",
    venue: "Colegio de Optómetras de Puerto Rico, 25th Optometric Congress",
  },
  {
    date: "Sep 2026",
    title: "AI in patient management",
    venue: "Florida Society of Ophthalmic Administrators",
    audience: "Executives and practice managers of large ophthalmology practices",
  },
  {
    date: "May 2026",
    title: "How AI is changing patient access",
    venue: "2026 Civetta Meeting",
    audience: "Optical retail",
  },
  {
    date: "Mar 2026",
    title: "From Fear to Focus: Incorporating AI into Vision Care",
    venue: "Academy of Ophthalmic Education",
    audience: "2-hour COPE-accredited CE",
  },
  {
    date: "Mar 2026",
    title: "The Patient Is Already Using AI. The Question Is Whether Your Practice Is.",
    venue: "Vision Expo, Innovation Stage",
  },
]

const principles = [
  {
    name: "Radical simplicity",
    origin: "KANSO · 簡素",
    body: "We solve the real problem with fewer moving parts.",
  },
  {
    name: "Continuous improvement",
    origin: "KAIZEN · 改善",
    body: "We surface problems, learn from them, and strengthen the system.",
  },
  {
    name: "Craft",
    origin: "MONOZUKURI · ものづくり",
    body: "We make every interaction, handoff, and outcome precise and dependable.",
  },
]

function LinkedInLogo() {
  return (
    <svg viewBox="0 0 24 24" width="20" height="20" fill="currentColor" aria-hidden="true" focusable="false">
      <path d="M20.45 20.45h-3.56v-5.57c0-1.33-.02-3.04-1.85-3.04-1.85 0-2.14 1.45-2.14 2.94v5.67H9.35V9h3.41v1.56h.05c.48-.9 1.64-1.85 3.37-1.85 3.6 0 4.27 2.37 4.27 5.46v6.28ZM5.34 7.43a2.06 2.06 0 1 1 0-4.13 2.06 2.06 0 0 1 0 4.13ZM7.12 20.45H3.56V9h3.56v11.45ZM22.22 0H1.77C.79 0 0 .77 0 1.73v20.54C0 23.23.79 24 1.77 24h20.45c.98 0 1.78-.77 1.78-1.73V1.73C24 .77 23.2 0 22.22 0Z" />
    </svg>
  )
}

function FounderPanel({
  fullName,
  role,
  linkedinHref,
  imageSrc,
  portraitClassName,
}: {
  fullName: string
  role: string
  linkedinHref: `https://${string}`
  imageSrc: StaticImageData
  portraitClassName?: string
}) {
  return (
    <article className={site.founderPanel}>
      <div className={cn(site.founderPortrait, portraitClassName)}>
        <Image
          alt={`${fullName}, Acuity Health co-founder`}
          fill
          placeholder="blur"
          sizes="(max-width: 860px) calc(100vw - 48px), 46vw"
          src={imageSrc}
        />
      </div>
      <div className={site.founderIdentity}>
        <h3>{fullName}</h3>
        <div className={site.founderProfile}>
          <p>{role}</p>
          <a href={linkedinHref} rel="noreferrer" target="_blank" aria-label={`${fullName} on LinkedIn`}>
            <LinkedInLogo />
          </a>
        </div>
      </div>
    </article>
  )
}

export function WhoWeArePageContent() {
  return (
    <MarketingFrame current="/who-we-are">
      <script
        dangerouslySetInnerHTML={{
          __html: JSON.stringify({
            "@context": "https://schema.org",
            "@graph": [
              {
                "@type": "Person",
                "@id": "https://acuityhealth.io/who-we-are#kyle-shechtman",
                name: "Kyle Shechtman",
                jobTitle: "Co-founder and CEO",
                sameAs: ["https://www.linkedin.com/in/kyle-shechtman"],
                worksFor: { "@id": "https://acuityhealth.io/#organization" },
              },
              {
                "@type": "Person",
                "@id": "https://acuityhealth.io/who-we-are#chase-fagen",
                name: "Chase Fagen",
                jobTitle: "Co-founder and Head of AI Engineering",
                sameAs: ["https://www.linkedin.com/in/chase-fagen-198947180"],
                worksFor: { "@id": "https://acuityhealth.io/#organization" },
              },
              {
                "@type": "Person",
                "@id": "https://acuityhealth.io/who-we-are#dr-venincasa",
                name: "Michael Venincasa, MD",
                jobTitle: "Chief Medical Officer",
                image: {
                  "@type": "ImageObject",
                  url: "https://acuityhealth.io/marketing/michael-venincasa-md.jpg",
                  width: venincasaPortrait.width,
                  height: venincasaPortrait.height,
                  caption: "Michael Venincasa, MD, Acuity Health Chief Medical Officer",
                },
                worksFor: { "@id": "https://acuityhealth.io/#organization" },
              },
            ],
          }).replace(/</g, "\\u003c"),
        }}
        type="application/ld+json"
      />
      <PageHero
        plate="/marketing/plates/company-hero.jpg"
        eyebrow="Our mission"
        title="Free medical practices from administrative overload so every patient can be treated like a VIP."
        lead="Our vision is a future where AI runs the administration, humans elevate the care, and no patient falls through the cracks."
        long
      />

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="founding-story">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="founding-story">
            From consulting to Acuity.
          </h2>
          <div className={site.storyBody}>
            <p>
              Acuity grew out of consulting work with medical practices. We learned
              how scheduling rules, insurance requirements, and handoffs shape the
              work of staff and the experience of patients.
            </p>
            <p>
              We built our voice AI agents around those realities, connecting them
              to existing systems and giving staff clear roles in the workflow.
            </p>
            <p>
              Today, our founders stay involved from workflow design through rollout.
              We build alongside your team and keep improving the operation together.
            </p>
          </div>
        </div>
      </section>

      <section className={styles.section} aria-labelledby="founders">
        <h2 className={styles.sectionTitle} id="founders">
          The same people stay in the work.
        </h2>
        <div className={site.founderGrid}>
          <FounderPanel
            fullName="Kyle Shechtman"
            imageSrc={kylePortrait}
            linkedinHref="https://www.linkedin.com/in/kyle-shechtman"
            portraitClassName={site.founderPortraitKyle}
            role="Co-founder & CEO"
          />
          <FounderPanel
            fullName="Chase Fagen"
            imageSrc={chasePortrait}
            linkedinHref="https://www.linkedin.com/in/chase-fagen-198947180"
            portraitClassName={site.founderPortraitChase}
            role="Co-founder & Head of AI Engineering"
          />
        </div>
        <article aria-labelledby="dr-venincasa" className={site.clinicalLeadership}>
          <Image
            alt="Michael Venincasa, MD, Acuity Health Chief Medical Officer"
            className={site.clinicalPortrait}
            placeholder="blur"
            loading="lazy"
            sizes="(max-width: 427px) calc(100vw - 48px), (max-width: 640px) 380px, (max-width: 860px) 300px, 380px"
            src={venincasaPortrait}
          />
          <div className={site.clinicalProfile}>
            <h3 id="dr-venincasa">Michael Venincasa<span>, MD</span></h3>
            <p className={site.clinicalRole}>Chief Medical Officer</p>
            <div className={site.clinicalBio}>
              <p>
                Dr. Venincasa is a comprehensive ophthalmologist with a special
                interest in cataract surgery and advanced lens replacement.
              </p>
              <p>
                He earned his medical degree at the University of Miami Miller
                School of Medicine and completed his residency at Bascom Palmer
                Eye Institute. His commitment to improving patients’ vision and
                lives guides his work at Acuity Health, where he helps shape AI
                that gives medical teams more time to focus on care.
              </p>
            </div>
          </div>
        </article>
      </section>

      <section className={`${styles.section} ${styles.sectionCanvas}`} aria-labelledby="speaking">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="speaking">
            In the room with doctors and operators.
          </h2>
          <ol className={site.talkList}>
            {talks.map((talk) => (
              <li key={talk.title}>
                <span>{talk.date}</span>
                <div>
                  <h3>{talk.title}</h3>
                  <p>{talk.venue}</p>
                  {talk.audience && <p>{talk.audience}</p>}
                </div>
              </li>
            ))}
          </ol>
        </div>
        <figure className={site.talkPhoto}>
          <Image
            alt="Kyle Shechtman and Michael Venincasa, MD, presenting to an audience at the 25th Optometric Congress in San Juan, Puerto Rico"
            placeholder="blur"
            sizes="(max-width: 640px) calc(100vw - 48px), 92vw"
            src={puertoRicoTalk}
          />
          <figcaption>
            Kyle Shechtman and Dr. Michael Venincasa teaching AI in Focus at the
            25th Optometric Congress, San Juan, October 2026.
          </figcaption>
        </figure>
      </section>

      <section className={styles.section} aria-labelledby="principles">
        <div className={styles.twoColumn}>
          <h2 className={styles.sectionTitle} id="principles">
            How we build
          </h2>
          <div className={site.principles}>
            {principles.map((principle) => (
              <article key={principle.name}>
                <div>
                  <h3>{principle.name}</h3>
                  <small>{principle.origin}</small>
                </div>
                <p>{principle.body}</p>
              </article>
            ))}
          </div>
        </div>
      </section>

      <PlatformTrio current="/who-we-are" />
      <CtaBand />
    </MarketingFrame>
  )
}
