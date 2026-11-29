import { useTranslation } from 'react-i18next'
import type { QuestionEncounter } from '@/shared/api/content'
import { useContent } from '@/shared/content/ContentContext'
import { Field, Icon } from '@/shared/ui'

export function EncounterFields({ value, onChange }: {
  value: QuestionEncounter[]
  onChange: (value: QuestionEncounter[]) => void
}) {
  const { t } = useTranslation()
  const { companies } = useContent()
  const update = (index: number, encounter: QuestionEncounter) =>
    onChange(value.map((item, i) => i === index ? encounter : item))

  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-2 text-sm font-medium">{t('questions.encounterCount', { count: value.length })}</legend>
      {value.map((encounter, index) => (
        <div key={index} className="flex items-start gap-2 rounded border border-[var(--border)] p-2">
          <div className="flex min-w-0 flex-1 flex-col gap-2">
            <Field label={t('questions.encounterSource')}>
              <textarea
                className="search search-sm resize-y"
                rows={1}
                value={encounter.source}
                onChange={(e) => update(index, { ...encounter, source: e.target.value })}
              />
            </Field>
            <Field label={t('filters.company')}>
              <select
                className="search search-sm"
                value={encounter.company ?? ''}
                onChange={(e) => update(index, { ...encounter, company: e.target.value || null })}
              >
                <option value="">{t('questions.noEncounterCompany')}</option>
                {companies.map((company) => (
                  <option key={company.slug} value={company.slug}>{company.name}</option>
                ))}
              </select>
            </Field>
          </div>
          {value.length > 1 && (
            <button type="button" className="icon-btn" aria-label={t('questions.removeEncounter')} onClick={() => onChange(value.filter((_, i) => i !== index))}>
              <Icon name="close" />
            </button>
          )}
        </div>
      ))}
      <button type="button" className="btn-ghost self-start" onClick={() => onChange([...value, { source: '', company: null }])}>
        {t('questions.addEncounter')}
      </button>
    </fieldset>
  )
}
