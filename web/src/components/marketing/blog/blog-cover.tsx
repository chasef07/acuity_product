import Image from "next/image"

import type { BlogCoverStyle } from "@/lib/blog"

import platform from "../platform.module.css"
import styles from "./blog.module.css"

export function BlogCover({
  cover,
  category,
  className,
  sizes = "(max-width: 960px) 100vw, 33vw",
  eager,
}: {
  cover: BlogCoverStyle
  category: string
  className?: string
  sizes?: string
  eager?: boolean
}) {
  return (
    <div className={`${platform.plate} ${styles.cover} ${className ?? ""}`} data-tone={cover.tone}>
      <Image className={platform.plateImage} src={cover.image} alt="" fill sizes={sizes} loading={eager ? "eager" : "lazy"} />
      <span className={styles.coverCategory}>{category}</span>
      <span className={styles.coverLabel}>{cover.label}</span>
    </div>
  )
}
