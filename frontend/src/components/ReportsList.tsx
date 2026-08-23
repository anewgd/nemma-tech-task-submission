import { useState, useEffect, useCallback } from 'react'
import { api } from '../api/client'
import type { Report } from '../types'
import { StatusBadge } from './StatusBadge'
import {
  ClipboardIcon,
  SearchIcon,
  PackageIcon,
  TagIcon,
  PaletteIcon,
  PinIcon,
  ClockIcon,
  LinkIcon,
  AlertIcon,
  EmptyInboxIcon,
} from './Icons'

interface ReportsListProps {
  onViewMatches: (report: Report) => void
  refreshTrigger: number
}

type FilterType = 'all' | 'lost' | 'found'

function formatDate(isoString: string): string {
  const d = new Date(isoString)
  return d.toLocaleDateString('en-US', {
    weekday: 'short',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

export function ReportsList({ onViewMatches, refreshTrigger }: ReportsListProps) {
  const [reports, setReports] = useState<Report[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [filter, setFilter] = useState<FilterType>('all')

  const fetchReports = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const res = await api.listReports(filter === 'all' ? undefined : filter)
      setReports(res.reports ?? [])
    } catch {
      setError('Could not load reports. Make sure the backend is running.')
    } finally {
      setLoading(false)
    }
  }, [filter])

  useEffect(() => {
    fetchReports()
  }, [fetchReports, refreshTrigger])

  return (
    <div>
      <div className="section-header">
        <h2 className="section-title">
          <ClipboardIcon size={20} />
          <span>Reports</span>
        </h2>
        <p className="section-subtitle">Browse lost and found item reports</p>
      </div>

      {/* Filter bar */}
      <div className="filter-bar" role="group" aria-label="Filter reports">
        {(['all', 'lost', 'found'] as FilterType[]).map(f => (
          <button
            key={f}
            id={`filter-${f}`}
            className={`filter-btn ${filter === f ? 'active' : ''}`}
            onClick={() => setFilter(f)}
          >
            {f === 'all' && <span>All</span>}
            {f === 'lost' && (
              <>
                <SearchIcon size={13} />
                <span>Lost</span>
              </>
            )}
            {f === 'found' && (
              <>
                <PackageIcon size={13} />
                <span>Found</span>
              </>
            )}
          </button>
        ))}
      </div>

      {loading && (
        <div className="loading-state">
          <div className="spinner" />
          <span>Loading reports…</span>
        </div>
      )}

      {error && (
        <div className="error-state" role="alert">
          <AlertIcon size={16} />
          <span>{error}</span>
        </div>
      )}

      {!loading && !error && reports.length === 0 && (
        <div className="empty-state">
          <div className="empty-icon">
            <EmptyInboxIcon size={44} />
          </div>
          <div className="empty-title">No reports yet</div>
          <div className="empty-text">
            Submit a lost or found report using the form. Seed data should appear automatically.
          </div>
        </div>
      )}

      {!loading && !error && reports.length > 0 && (
        <>
          <div className="report-count">{reports.length} report{reports.length !== 1 ? 's' : ''}</div>
          <div className="reports-grid">
            {reports.map(report => (
              <div key={report.id} className="card report-card" id={`report-${report.id}`}>
                <div className="report-card-left">
                  <div className="report-card-title">{report.title}</div>
                  <div className="report-card-meta">
                    <StatusBadge type={report.type} />
                    <span className="meta-item">
                      <TagIcon size={13} className="meta-icon" />
                      <span>{report.category}</span>
                    </span>
                    {report.color && (
                      <span className="meta-item">
                        <PaletteIcon size={13} className="meta-icon" />
                        <span>{report.color}</span>
                      </span>
                    )}
                    <span className="meta-item">
                      <PinIcon size={13} className="meta-icon" />
                      <span>{report.location}</span>
                    </span>
                    <span className="meta-item">
                      <ClockIcon size={13} className="meta-icon" />
                      <span>{formatDate(report.occurred_at)}</span>
                    </span>
                  </div>
                  {report.description && (
                    <div style={{ fontSize: '0.8125rem', color: 'var(--text-muted)', marginTop: '0.25rem' }}>
                      {report.description.length > 120
                        ? report.description.slice(0, 120) + '…'
                        : report.description}
                    </div>
                  )}
                </div>
                <button
                  id={`view-matches-${report.id}`}
                  className="btn btn-matches btn-sm"
                  onClick={() => onViewMatches(report)}
                  title="View potential matches for this report"
                >
                  <LinkIcon size={14} />
                  <span>View Matches</span>
                </button>
              </div>
            ))}
          </div>
        </>
      )}
    </div>
  )
}
