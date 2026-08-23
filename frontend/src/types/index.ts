export type ReportType = 'lost' | 'found'

export interface Report {
  id: string
  type: ReportType
  title: string
  description?: string
  category: string
  color?: string
  location: string
  occurred_at: string
  created_at: string
}

export interface Match {
  score: number
  confidence: 'strong' | 'possible' | 'weak'
  reasons: string[]
  report: Report
}

export interface MatchesResponse {
  matches: Match[]
}

export interface ReportsResponse {
  reports: Report[]
}

export interface CreateReportPayload {
  type: ReportType
  title: string
  description?: string
  category: string
  color?: string
  location: string
  occurred_at: string
}

export interface APIError {
  error: {
    message: string
    details?: Record<string, string>
  }
}
