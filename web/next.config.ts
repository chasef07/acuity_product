import createMDX from "@next/mdx"
import type { NextConfig } from "next"

const restoredInsights = [
  "after-hours-call-capture-ophthalmology",
  "ai-receptionist-vs-traditional-answering-service",
  "ai-receptionists-first-layer-of-triage-eye-care",
  "best-ai-answering-service-dermatology",
  "best-ai-answering-service-ophthalmology",
  "front-desk-overload-what-to-fix-first",
  "how-eye-care-practices-should-measure-patient-engagement",
  "medical-vs-cosmetic-dermatology-call-triage",
  "patient-engagement-starts-before-the-visit",
  "the-cost-of-a-missed-call-in-ophthalmology",
]

const nextConfig: NextConfig = {
  output: "standalone",
  experimental: {
    turbopackFileSystemCacheForBuild: true,
  },
  async redirects() {
    return [
      {
        source: "/about",
        destination: "/who-we-are",
        permanent: true,
      },
      {
        source: "/advancedmd-ai-receptionist",
        destination: "/integrations/advancedmd",
        permanent: true,
      },
      {
        source: "/partners/advancedmd",
        destination: "/integrations/advancedmd",
        permanent: true,
      },
      {
        source: "/partners",
        destination: "/integrations",
        permanent: true,
      },
      {
        source: "/partnerships",
        destination: "/integrations",
        permanent: true,
      },
      {
        source: "/method",
        destination: "/platform/strategy",
        permanent: true,
      },
      {
        source: "/insights",
        destination: "/blog",
        permanent: true,
      },
      ...restoredInsights.map((slug) => ({
        source: `/insights/${slug}`,
        destination: `/blog/${slug}`,
        permanent: true,
      })),
      {
        source: "/insights/hidden-cost-of-missed-calls-ophthalmology",
        destination: "/blog/the-cost-of-a-missed-call-in-ophthalmology",
        permanent: true,
      },
      {
        source: "/ai-receptionist-vs-medical-answering-service",
        destination: "/blog/ai-receptionist-vs-traditional-answering-service",
        permanent: true,
      },
      {
        source: "/medical-answering-service-alternative",
        destination: "/ophthalmology-answering-service",
        permanent: true,
      },
      {
        source: "/specialties/ophthalmology",
        destination: "/ai-receptionist-for-ophthalmology",
        permanent: true,
      },
      {
        source: "/specialties/dermatology",
        destination: "/ai-receptionist",
        permanent: true,
      },
      {
        source: "/case-studies/ophthalmology-patient-access",
        destination: "/blog/abita-eye-group",
        permanent: true,
      },
    ]
  },
  async headers() {
    return [
      {
        source: "/:path*",
        headers: [
          {
            key: "Strict-Transport-Security",
            value: "max-age=31536000",
          },
          {
            key: "X-Content-Type-Options",
            value: "nosniff",
          },
          {
            key: "Referrer-Policy",
            value: "strict-origin-when-cross-origin",
          },
          {
            key: "Permissions-Policy",
            value: "camera=(), geolocation=(), payment=()",
          },
        ],
      },
    ]
  },
}

export default createMDX()(nextConfig)
