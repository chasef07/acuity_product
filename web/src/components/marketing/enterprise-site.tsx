import type { ReactNode } from "react"
import Link from "next/link"
import { Geist } from "next/font/google"

import { AcuityMark } from "@/components/acuity-mark"
import {
  PortalSignInTrigger,
  SignInDialog,
} from "@/components/auth/sign-in-dialog"
import { cn } from "@/lib/utils"

import { blogPosts } from "@/lib/blog"

import { BlogCover } from "./blog/blog-cover"
import { CaseStudies } from "./case-studies"
import { PixelWaveField } from "./pixel-wave-field"
import { SiteNavigation, type NavigationFeature } from "./site-navigation"
import { stories } from "./stories"
import { StoryArt } from "./story-art"
import { WorkWithUsForm } from "./work-with-us-form"
import { WorkWithUsLink } from "./work-with-us-link"
import styles from "./enterprise-site.module.css"

const display = Geist({
  subsets: ["latin"],
  variable: "--font-acuity-display",
})

export type MarketingRoute =
  | "/"
  | "/ai-receptionist"
  | "/platform/agents"
  | "/platform/systems"
  | "/platform/teammates"
  | "/platform/deployment"
  | "/platform/strategy"
  | "/integrations"
  | "/integrations/advancedmd"
  | "/who-we-are"
  | "/work-with-us"
  | "/privacy-policy"
  | "/terms-of-service"
  | "/security"
  | "/blog"

const footerNavigation = [
  {
    label: "Platform",
    links: [
      { href: "/platform/agents", label: "Acuity Agents" },
      { href: "/platform/systems", label: "Acuity Systems" },
      { href: "/platform/teammates", label: "Acuity Teammates" },
      { href: "/platform/deployment", label: "Deployment" },
      { href: "/platform/strategy", label: "Strategy" },
      { href: "/integrations", label: "Partnerships & Integrations" },
    ],
  },
  {
    label: "Company",
    links: [
      { href: "/who-we-are", label: "Who We Are" },
      { href: "/blog", label: "Blog" },
      { href: "/work-with-us", label: "Work With Us" },
      { href: "/sign-in", label: "Sign in" },
    ],
  },
  {
    label: "Social",
    links: [
      {
        href: "https://www.linkedin.com/company/acuityhealth/",
        label: "LinkedIn",
        external: true,
      },
    ],
  },
  {
    label: "Legal",
    links: [
      { href: "/security", label: "Security, Privacy & HIPAA" },
      { href: "/privacy-policy", label: "Privacy Policy" },
      { href: "/terms-of-service", label: "Terms of Service" },
    ],
  },
] as const

function SiteFooter() {
  return (
    <footer className={styles.siteFooter}>
      <div className={styles.footerPrimary}>
        <div className={styles.footerIdentity}>
          <Link className={styles.footerBrand} href="/" aria-label="Acuity Health home">
            <AcuityMark className={styles.footerBrandMark} />
            <span>Acuity Health</span>
          </Link>
          <p className={styles.footerDescription}>Applied AI for medical enterprises.</p>
          <WorkWithUsLink className={styles.footerContact}>
            Build with us
          </WorkWithUsLink>
          <p className={styles.footerCopyright}>© {new Date().getFullYear()} Acuity Health.</p>
        </div>
        <nav className={styles.footerNavigation} aria-label="Footer navigation">
          {footerNavigation.map((section) => (
            <section className={styles.footerGroup} key={section.label}>
              <h2>{section.label}</h2>
              <ul>
                {section.links.map((link) => (
                  <li key={link.href}>
                    {link.href === "/sign-in" ? (
                      <PortalSignInTrigger />
                    ) : link.href === "/work-with-us" ? (
                      <WorkWithUsLink>{link.label}</WorkWithUsLink>
                    ) : "external" in link ? (
                      <a href={link.href} rel="noreferrer" target="_blank">
                        {link.label}
                      </a>
                    ) : (
                      <Link href={link.href}>{link.label}</Link>
                    )}
                  </li>
                ))}
              </ul>
            </section>
          ))}
        </nav>
      </div>
    </footer>
  )
}

function storyFeature(index: number, cta: string): NavigationFeature {
  const story = stories[index]
  return {
    href: story.href,
    external: story.external,
    title: story.title,
    cta,
    art: <StoryArt kind={story.art} />,
  }
}

const latestPost = [...blogPosts].sort((a, b) => b.date.localeCompare(a.date))[0]

const navigationFeatures: Record<string, NavigationFeature> = {
  Platform: storyFeature(1, "Read the LiveKit case study"),
  Integrations: storyFeature(2, "Explore the AdvancedMD integration"),
  Company: {
    href: `/blog/${latestPost.slug}`,
    external: false,
    title: latestPost.title,
    cta: "Read the article",
    art: <BlogCover cover={latestPost.cover} category={latestPost.category} />,
  },
}

export function MarketingFrame({
  children,
  current,
  initiallyOpen = false,
}: {
  children: ReactNode
  current: MarketingRoute
  initiallyOpen?: boolean
}) {
  return (
    <SignInDialog
      key={initiallyOpen ? "sign-in-open" : "sign-in-closed"}
      initiallyOpen={initiallyOpen}
    >
      <div className={cn(styles.site, display.variable)}>
        <a className={styles.skipLink} href="#main-content">
          Skip to main content
        </a>
        <SiteNavigation current={current} features={navigationFeatures} />
        <main id="main-content">{children}</main>
        <SiteFooter />
      </div>
    </SignInDialog>
  )
}

export function EnterpriseHome({
  initiallyOpen = false,
}: {
  initiallyOpen?: boolean
}) {
  return (
    <MarketingFrame current="/" initiallyOpen={initiallyOpen}>
      <section className={styles.hero}>
        <div className={styles.heroCopy}>
          <h1>Applied AI<br />for medical enterprises.</h1>
          <p className={styles.heroBody}>
            Acuity is the infrastructure platform and partner for medical practices
            to deploy, measure, and continuously improve AI agents they own,
            starting with the phone.
          </p>
          <div className={styles.heroActions}>
            <Link className={styles.darkButton} href="/work-with-us">
              Build with us
            </Link>
            <Link className={styles.textLink} href="/platform/deployment">
              How we deploy
            </Link>
          </div>
        </div>
        <PixelWaveField />
      </section>

      <CaseStudies stories={stories} />
    </MarketingFrame>
  )
}

export function WorkWithUsPageContent() {
  return (
    <MarketingFrame current="/work-with-us">
      <section className={styles.inquirySection} id="conversation">
        <div className={styles.inquiryIntro}>
          <p className={styles.eyebrow}>Request a working session</p>
          <h1>Let’s redesign one patient-access workflow together.</h1>
        </div>
        <WorkWithUsForm />
      </section>

      <section className={styles.collaborationSection}>
        <header>
          <p className={styles.eyebrow}>How we work together</p>
        </header>
        <div className={styles.collaborationSteps}>
          <article>
            <span>01</span>
            <h2>Baseline</h2>
            <p>Agree on volumes, failure modes, handoffs, and the KPIs that matter.</p>
          </article>
          <article>
            <span>02</span>
            <h2>Redesign</h2>
            <p>Map the rules, exceptions, ownership, and new workflow with the people who run it.</p>
          </article>
          <article>
            <span>03</span>
            <h2>Test</h2>
            <p>Launch a bounded pilot that tests the highest-risk assumptions in real operations.</p>
          </article>
          <article>
            <span>04</span>
            <h2>Prove</h2>
            <p>Compare results with the agreed KPIs, strengthen weak points, and expand when the evidence holds.</p>
          </article>
        </div>
      </section>
    </MarketingFrame>
  )
}
