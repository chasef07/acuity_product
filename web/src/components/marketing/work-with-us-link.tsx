"use client"

import { useSyncExternalStore, type ComponentProps } from "react"
import Link from "next/link"

export const campaignFields = ["utm_source", "utm_medium", "utm_campaign"] as const

const subscribe = () => () => {}

function campaignQuery() {
  const current = new URLSearchParams(window.location.search)
  const campaign = new URLSearchParams()
  for (const field of campaignFields) {
    const value = current.get(field)
    if (value) campaign.set(field, value)
  }
  return campaign.toString()
}

export function WorkWithUsLink(props: Omit<ComponentProps<typeof Link>, "href">) {
  const query = useSyncExternalStore(subscribe, campaignQuery, () => "")
  return <Link {...props} href={query ? `/work-with-us?${query}` : "/work-with-us"} />
}
