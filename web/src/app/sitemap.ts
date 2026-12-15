import type { MetadataRoute } from "next"

import { blogPosts } from "@/lib/blog"
import { siteConfig } from "@/lib/site"

const publicRoutes = [
  { path: "/", changeFrequency: "weekly", priority: 1, lastModified: "2026-10-28" },
  { path: "/platform/agents", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-10-28" },
  { path: "/platform/systems", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-10-28" },
  { path: "/platform/teammates", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-11-29" },
  { path: "/platform/deployment", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-10-28" },
  { path: "/platform/strategy", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-10-28" },
  { path: "/integrations", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-10-28" },
  { path: "/integrations/stedi", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-09-13" },
  { path: "/integrations/advancedmd", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-09-06" },
  { path: "/security", changeFrequency: "monthly", priority: 0.6, lastModified: "2026-08-30" },
  {
    path: "/privacy-policy",
    changeFrequency: "yearly",
    priority: 0.4,
    lastModified: "2026-08-30",
  },
  {
    path: "/terms-of-service",
    changeFrequency: "yearly",
    priority: 0.4,
    lastModified: "2026-08-30",
  },
  { path: "/who-we-are", changeFrequency: "monthly", priority: 0.7, lastModified: "2026-09-06" },
  { path: "/work-with-us", changeFrequency: "monthly", priority: 0.8, lastModified: "2026-09-06" },
  { path: "/blog", changeFrequency: "weekly", priority: 0.7, lastModified: "2026-12-15" },
  { path: "/ai-receptionist", changeFrequency: "monthly", priority: 0.9, lastModified: "2026-12-15" },
  {
    path: "/ai-receptionist-for-ophthalmology",
    changeFrequency: "monthly",
    priority: 0.8,
    lastModified: "2026-12-15",
  },
  {
    path: "/ophthalmology-answering-service",
    changeFrequency: "monthly",
    priority: 0.7,
    lastModified: "2026-12-15",
  },
  {
    path: "/after-hours-answering-service-ophthalmology",
    changeFrequency: "monthly",
    priority: 0.7,
    lastModified: "2026-12-15",
  },
  { path: "/faq", changeFrequency: "monthly", priority: 0.6, lastModified: "2026-12-15" },
] as const

export default function sitemap(): MetadataRoute.Sitemap {
  const blogRoutes: MetadataRoute.Sitemap = blogPosts.map((post) => ({
    url: new URL(`/blog/${post.slug}`, siteConfig.url).toString(),
    changeFrequency: "monthly",
    priority: 0.7,
    lastModified: post.date,
  }))

  const pageRoutes: MetadataRoute.Sitemap = publicRoutes.map(
    ({ path, changeFrequency, priority, lastModified }) => ({
      url: new URL(path, siteConfig.url).toString(),
      changeFrequency,
      priority,
      lastModified,
      ...(path === "/who-we-are"
        ? { images: [`${siteConfig.url}/marketing/michael-venincasa-md.jpg`] }
        : {}),
    }),
  )

  return [...pageRoutes, ...blogRoutes]
}
