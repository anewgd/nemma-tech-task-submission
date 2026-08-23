import { useState, useEffect } from 'react'
import { api } from '../api/client'
import type { Report, Match } from '../types'
import { StatusBadge } from './StatusBadge'
import { MatchCard } from './MatchCard'
import {
  LinkIcon,
  SearchIcon,
  CrossIcon,
  AlertIcon,
} from './Icons'

interface MatchPanelProps {
  report: Report | null
  onClose: () => void
}

export function MatchPanel({ report, onClose }: MatchPanelProps) {
  const [matches, setMatches] = useState<Match[]>([])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!report) return
    setMatches([])
    setError('')
    setLoading(true)

    api.getMatches(report.id)
      .then(res => {
        setMatches(res.matches ?? [])
      })
      .catch(() => {
        setError('Could not load matches. Make sure the backend is running.')
      })
      .finally(() => {
        setLoading(false)
      })
  }, [report])

  if (!report) {
    return (
      <div>
        <div className="section-header">
          <h2 className="section-title">
            <LinkIcon size={20} />
            <span>Potential Matches</span>
          </h2>
          <p className="section-subtitle">Click "View Matches" on any report to see potential matches here</p>
        </div>
        <div className="empty-state">
          <div className="empty-icon">
            <LinkIcon size={44} />
          </div>
          <div className="empty-title">No report selected</div>
          <div className="empty-text">
            Browse the reports list and click "View Matches" on any item.
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="match-panel">
      <div className="match-panel-header">
        <div>
          <h2 className="section-title">
            <LinkIcon size={20} />
            <span>Potential Matches</span>
          </h2>
          <div className="match-source">
            For: <strong>{report.title}</strong>&nbsp;
            <StatusBadge type={report.type} />
          </div>
        </div>
        <button
          id="close-matches"
          className="btn btn-ghost btn-sm"
          onClick={onClose}
          title="Close match panel"
        >
          <CrossIcon size={14} />
          <span>Close</span>
        </button>
      </div>

      {loading && (
        <div className="loading-state">
          <div className="spinner" />
          <span>Finding matches…</span>
        </div>
      )}

      {error && (
        <div className="error-state" role="alert">
          <AlertIcon size={16} />
          <span>{error}</span>
        </div>
      )}

      {!loading && !error && matches.length === 0 && (
        <div className="empty-state">
          <div className="empty-icon">
            <SearchIcon size={44} />
          </div>
          <div className="empty-title">No potential matches found</div>
          <div className="empty-text">
            No matches meet the minimum score threshold (40%) right now.<br />
            Try checking back later as new reports are submitted.
          </div>
        </div>
      )}

      {!loading && !error && matches.length > 0 && (
        <>
          <div className="report-count">
            {matches.length} potential match{matches.length !== 1 ? 'es' : ''} found
          </div>
          <div className="match-panel">
            {matches.map(m => (
              <MatchCard key={m.report.id} match={m} />
            ))}
          </div>
        </>
      )}
    </div>
  )
}
