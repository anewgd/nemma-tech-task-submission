import type { ReportType } from '../types'
import { SearchIcon, PackageIcon } from './Icons'

interface StatusBadgeProps {
  type: ReportType
}

export function StatusBadge({ type }: StatusBadgeProps) {
  return (
    <span className={`badge badge-${type}`}>
      {type === 'lost' ? <SearchIcon size={12} /> : <PackageIcon size={12} />}
      <span>{type}</span>
    </span>
  )
}
