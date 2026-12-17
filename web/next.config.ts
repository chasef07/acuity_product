import createMDX from "@next/mdx"
import type { NextConfig } from "next"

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
        // Temporary: customer story on hold until the customer approves being named in writing.
        source: "/blog/abita-eye-group",
        destination: "/blog",
        permanent: false,
      },
      {
        source: "/method",
        destination: "/platform/strategy",
        permanent: true,
      },
      ...[
        "/ai-receptionist-for-ophthalmology",
        "/ophthalmology-answering-service",
        "/after-hours-answering-service-ophthalmology",
        "/insights/best-ai-answering-service-ophthalmology",
        "/insights/ai-receptionist-vs-traditional-answering-service",
        "/faq",
      ].map((source) => ({
        source,
        destination: "/ai-receptionist",
        permanent: true,
      })),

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
