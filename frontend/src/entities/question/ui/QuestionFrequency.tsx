import { useTranslation } from 'react-i18next'
import { Icon } from '@/shared/ui'

export function QuestionFrequency({ count }: { count: number }) {
  const { t } = useTranslation()
  const label = t('questions.encounterCount', { count })

  return (
    <span className="inline-flex shrink-0 items-center gap-1 text-xs text-[var(--muted)] tabular-nums" title={label}>
      <Icon name="repeat" />
      <span aria-hidden="true">{count}</span>
      <span className="sr-only">{label}</span>
    </span>
  )
}
