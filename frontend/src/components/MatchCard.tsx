import type { Match } from '../types'
import { StatusBadge } from './StatusBadge'
import { ConfidenceBadge } from './ConfidenceBadge'
import {
  TagIcon,
  PaletteIcon,
  PinIcon,
  ClockIcon,
  CheckIcon,
  CrossIcon,
  MinusIcon,
} from './Icons'

interface MatchCardProps {
  match: Match
}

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

function RenderReasonIcon({ reason }: { reason: string }) {
  const r = reason.toLowerCase()
  if (r.includes('same') || r.includes('overlaps') || r.includes('similar') || (r.includes('found') && r.includes('after'))) {
    return <CheckIcon size={13} className="reason-icon positive" />
  }
  if (r.includes('different') || r.includes('implausible') || r.includes('too far')) {
    return <CrossIcon size={13} className="reason-icon negative" />
  }
  return <MinusIcon size={13} className="reason-icon neutral" />
}

export function MatchCard({ match }: MatchCardProps) {
  const pct = Math.round(match.score * 100)

  return (
    <div className="card match-card" id={`match-${match.report.id}`}>
      <div className="match-card-top">
        {/* Score */}
        <div className="score-circle">
          <div className={`score-value ${match.confidence}`}>{pct}%</div>
          <ConfidenceBadge confidence={match.confidence} />
          <div className="score-bar-wrap" style={{ width: '100%' }}>
            <div
              className={`score-bar-fill ${match.confidence}`}
              style={{ width: `${pct}%` }}
            />
          </div>
        </div>

        {/* Report summary */}
        <div className="match-card-info">
          <div className="match-card-title">{match.report.title}</div>
          <div className="report-card-meta">
            <StatusBadge type={match.report.type} />
            <span className="meta-item">
              <TagIcon size={13} className="meta-icon" />
              <span>{match.report.category}</span>
            </span>
            {match.report.color && (
              <span className="meta-item">
                <PaletteIcon size={13} className="meta-icon" />
                <span>{match.report.color}</span>
              </span>
            )}
            <span className="meta-item">
              <PinIcon size={13} className="meta-icon" />
              <span>{match.report.location}</span>
            </span>
            <span className="meta-item">
              <ClockIcon size={13} className="meta-icon" />
              <span>{formatDate(match.report.occurred_at)}</span>
            </span>
          </div>
        </div>
      </div>

      {/* Reasons */}
      {match.reasons.length > 0 && (
        <div className="match-reasons">
          <div className="match-reasons-label">Why this matched</div>
          {match.reasons.map((reason, i) => (
            <div key={i} className="reason-item">
              <RenderReasonIcon reason={reason} />
              <span>{reason}</span>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
