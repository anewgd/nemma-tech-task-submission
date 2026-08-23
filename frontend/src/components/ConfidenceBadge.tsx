import { ZapIcon, TargetIcon, MinusIcon } from './Icons'

interface ConfidenceBadgeProps {
  confidence: 'strong' | 'possible' | 'weak'
}

export function ConfidenceBadge({ confidence }: ConfidenceBadgeProps) {
  return (
    <span className={`badge badge-${confidence}`}>
      {confidence === 'strong' && <ZapIcon size={12} />}
      {confidence === 'possible' && <TargetIcon size={12} />}
      {confidence === 'weak' && <MinusIcon size={12} />}
      <span>
        {confidence === 'strong' && 'Strong Match'}
        {confidence === 'possible' && 'Possible Match'}
        {confidence === 'weak' && 'Weak Match'}
      </span>
    </span>
  )
}
