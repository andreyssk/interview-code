import { useTranslation } from 'react-i18next'
import type { QuestionEncounter } from '@/entities/question'
import { CompanyTag } from '@/entities/task'

export function QuestionEncounters({ encounters }: { encounters: QuestionEncounter[] }) {
  const { t } = useTranslation()
  return (
    <div className="mt-4 border-t border-[var(--border)] pt-3 text-sm">
      <h3 className="font-medium">{t('questions.encounters')}</h3>
      <ul className="mt-2 space-y-1.5">
        {encounters.map(({ source, company }, index) => (
          <li key={index} className="flex flex-wrap items-center gap-2">
            {company && <CompanyTag slug={company} />}
            {source && <span className="min-w-0 whitespace-pre-wrap wrap-anywhere text-[var(--prose)]">{source}</span>}
            {!source && !company && <span className="text-[var(--muted)]">{t('questions.noEncounterDetails')}</span>}
          </li>
        ))}
      </ul>
    </div>
  )
}
