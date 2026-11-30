import { apiFetch } from './apiInstance'

export interface FunnelStep {
  step: string
  visitors: number
}

export interface RecentEvent {
  ts: number
  name: string
  who: string
  path: string
  props: Record<string, string | number | boolean>
  country: string
}

export interface SupportMessage {
  ts: number
  name: string
  email: string
  telegram: string
  message: string
  path: string
}

export interface AnalyticsSummary {
  from: string
  to: string
  generatedAt: string
  visitors: number
  users: number
  people: number
  eventsTotal: number
  byName: Record<string, number>
  peopleByName: Record<string, number>
  byDay: { day: string; visitors: number; events: number }[]
  funnels: Record<string, FunnelStep[]>
  paymentMethods: Record<string, number>
  languages: Record<string, number>
  countries: Record<string, number>
  sources: Record<string, number>
  supportMessages: SupportMessage[]
  recent: RecentEvent[]
}

interface SummaryPayload {
  from: string
  to: string
  generated_at: string
  visitors: number
  users: number
  people?: number
  events_total: number
  by_name: Record<string, number> | null
  people_by_name?: Record<string, number> | null
  by_day: { day: string; visitors: number; events: number }[] | null
  funnels: Record<string, FunnelStep[]> | null
  payment_methods: Record<string, number> | null
  languages: Record<string, number> | null
  countries: Record<string, number> | null
  sources: Record<string, number> | null
  support_messages: SupportMessage[] | null
  recent: RecentEvent[] | null
}

export async function fetchSummary(input: {
  key: string
  from: string
  to: string
}): Promise<AnalyticsSummary> {
  const query = new URLSearchParams({ key: input.key, from: input.from, to: input.to })
  const p = await apiFetch<SummaryPayload>(`/v1/analytics/summary?${query}`)
  return {
    from: p.from,
    to: p.to,
    generatedAt: p.generated_at,
    visitors: p.visitors,
    users: p.users,
    people: p.people ?? p.visitors,
    eventsTotal: p.events_total,
    byName: p.by_name ?? {},
    peopleByName: p.people_by_name ?? {},
    byDay: p.by_day ?? [],
    funnels: p.funnels ?? {},
    paymentMethods: p.payment_methods ?? {},
    languages: p.languages ?? {},
    countries: p.countries ?? {},
    sources: p.sources ?? {},
    supportMessages: p.support_messages ?? [],
    recent: p.recent ?? [],
  }
}
