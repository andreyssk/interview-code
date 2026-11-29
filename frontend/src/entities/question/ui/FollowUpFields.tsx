import { useTranslation } from 'react-i18next'
import { Field, Icon } from '@/shared/ui'

export function FollowUpFields({ value, onChange }: {
  value: string[]
  onChange: (followUps: string[]) => void
}) {
  const { t } = useTranslation()

  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-2 text-sm font-medium">{t('questions.followUps')}</legend>
      {value.map((text, index) => (
        <div key={index} className="flex items-end gap-2">
          <div className="min-w-0 flex-1">
            <Field label={t('questions.followUpNumber', { number: index + 1 })}>
              <textarea
                className="search search-sm w-full resize-y"
                rows={2}
                value={text}
                onChange={(e) => onChange(value.map((item, i) => i === index ? e.target.value : item))}
              />
            </Field>
          </div>
          <button
            type="button"
            className="icon-btn"
            aria-label={t('questions.removeFollowUp', { number: index + 1 })}
            onClick={() => onChange(value.filter((_, i) => i !== index))}
          >
            <Icon name="close" />
          </button>
        </div>
      ))}
      <button type="button" className="btn-ghost self-start" onClick={() => onChange([...value, ''])}>
        {t('questions.addFollowUp')}
      </button>
    </fieldset>
  )
}
