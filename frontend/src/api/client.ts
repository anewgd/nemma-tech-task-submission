import type {
  Report,
  ReportsResponse,
  Match,
  MatchesResponse,
  CreateReportPayload,
  APIError,
} from '../types'

const API_BASE = import.meta.env.VITE_API_URL ?? 'http://localhost:8080'

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })

  if (!res.ok) {
    const err: APIError = await res.json().catch(() => ({
      error: { message: `HTTP ${res.status}` },
    }))
    throw err
  }

  return res.json() as Promise<T>
}

export const api = {
  createReport(payload: CreateReportPayload): Promise<Report> {
    return request<Report>('/api/reports', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
  },

  listReports(type?: 'lost' | 'found'): Promise<ReportsResponse> {
    const q = type ? `?type=${type}` : ''
    return request<ReportsResponse>(`/api/reports${q}`)
  },

  getMatches(reportId: string): Promise<MatchesResponse> {
    return request<MatchesResponse>(`/api/reports/${reportId}/matches`)
  },
}

export type { Report, Match, ReportsResponse, MatchesResponse, APIError }
