import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { createCompany, createCompanyMutationKey } from '@/shared/api/admin'
import type { Content, QuestionEncounter } from '@/shared/api/content'
import { queryKeys } from '@/shared/api/queryKeys'
import { useContent } from '@/shared/content/ContentContext'
import { slugify } from '@/shared/lib/slugify'
import { Field, Icon } from '@/shared/ui'

export function EncounterFields({ value, onChange }: {
  value: QuestionEncounter[]
  onChange: (update: (current: QuestionEncounter[]) => QuestionEncounter[]) => void
}) {
  const { t } = useTranslation()
  const { companies } = useContent()
  const queryClient = useQueryClient()
  const [draft, setDraft] = useState<{ index: number; name: string } | null>(null)
  const update = (index: number, patch: Partial<QuestionEncounter>) =>
    onChange((current) => current.map((item, i) => i === index ? { ...item, ...patch } : item))
  const addCompany = useMutation({
    mutationKey: createCompanyMutationKey,
    mutationFn: async ({ name }: { index: number; name: string }) => {
      const existing = companies.find((company) => company.name.toLowerCase() === name.toLowerCase())
      return existing ?? createCompany(name, slugify(name) || 'company')
    },
    onSuccess: async (company, { index }) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.content })
      queryClient.setQueryData<Content>(queryKeys.content, (content) => {
        if (!content || content.companies.some((item) => item.slug === company.slug)) return content
        return { ...content, companies: [...content.companies, company].sort((a, b) => a.name.localeCompare(b.name)) }
      })
      update(index, { company: company.slug })
      setDraft(null)
      void queryClient.invalidateQueries({ queryKey: queryKeys.content })
    },
  })
  const submitCompany = () => {
    const name = draft?.name.trim()
    if (draft && name && !addCompany.isPending) addCompany.mutate({ index: draft.index, name })
  }
  const closeCompany = () => {
    setDraft(null)
    addCompany.reset()
  }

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
                onChange={(e) => update(index, { source: e.target.value })}
              />
            </Field>
            <Field label={t('filters.company')}>
              <select
                className="search search-sm"
                value={encounter.company ?? ''}
                onChange={(e) => update(index, { company: e.target.value || null })}
                disabled={addCompany.isPending && draft?.index === index}
              >
                <option value="">{t('questions.noEncounterCompany')}</option>
                {companies.map((company) => (
                  <option key={company.slug} value={company.slug}>{company.name}</option>
                ))}
              </select>
            </Field>
            {draft?.index === index ? (
              <div className="flex flex-col gap-2">
                <Field label={t('questions.companyName')}>
                  <input
                    className="search search-sm"
                    value={draft.name}
                    disabled={addCompany.isPending}
                    onChange={(e) => setDraft({ index, name: e.target.value })}
                    onKeyDown={(e) => {
                      if (e.key !== 'Enter' || e.nativeEvent.isComposing) return
                      e.preventDefault()
                      submitCompany()
                    }}
                    autoFocus
                  />
                </Field>
                <div className="flex flex-wrap gap-2">
                  <button type="button" className="btn-ghost" disabled={!draft.name.trim() || addCompany.isPending} onClick={submitCompany}>
                    {addCompany.isPending ? t('questions.adding') : t('questions.addShort')}
                  </button>
                  <button type="button" className="btn-ghost" disabled={addCompany.isPending} onClick={closeCompany}>
                    {t('dialog.cancel')}
                  </button>
                </div>
                {addCompany.isError && <p role="alert" className="text-sm text-[var(--pink)]">{addCompany.error.message}</p>}
              </div>
            ) : (
              <button
                type="button"
                className="btn-ghost self-start"
                disabled={addCompany.isPending}
                onClick={() => {
                  addCompany.reset()
                  setDraft({ index, name: '' })
                }}
              >
                {t('questions.newCompany')}
              </button>
            )}
          </div>
          {value.length > 1 && (
            <button
              type="button"
              className="icon-btn"
              aria-label={t('questions.removeEncounter')}
              disabled={addCompany.isPending}
              onClick={() => {
                closeCompany()
                onChange((current) => current.filter((_, i) => i !== index))
              }}
            >
              <Icon name="close" />
            </button>
          )}
        </div>
      ))}
      <button type="button" className="btn-ghost self-start" onClick={() => onChange((current) => [...current, { source: '', company: null }])}>
        {t('questions.addEncounter')}
      </button>
    </fieldset>
  )
}
