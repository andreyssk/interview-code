import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { createQuestionCategory, createQuestionCategoryMutationKey } from '@/shared/api/admin'
import type { Content } from '@/shared/api/content'
import { queryKeys } from '@/shared/api/queryKeys'
import { useContent } from '@/shared/content/ContentContext'
import { slugify } from '@/shared/lib/slugify'
import { Field } from '@/shared/ui'

export function QuestionCategoryFields({ category, subcategory, onChange }: {
  category: string | null
  subcategory: string | null
  onChange: (category: string | null, subcategory: string | null) => void
}) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const { questionCategories, questionSubcategories } = useContent()
  const [name, setName] = useState('')
  const subcategories = questionSubcategories.filter((item) => item.category === category)
  const selectCategory = (slug: string | null) => {
    if (slug !== category) onChange(slug, null)
  }

  const add = useMutation({
    mutationKey: createQuestionCategoryMutationKey,
    mutationFn: (name: string) => createQuestionCategory(name, slugify(name) || 'question-category'),
    onSuccess: async (created) => {
      await queryClient.cancelQueries({ queryKey: queryKeys.content })
      queryClient.setQueryData<Content>(queryKeys.content, (content) => {
        if (!content || content.questionCategories.some((item) => item.slug === created.slug)) return content
        const questionCategories = [...content.questionCategories, created]
          .sort((a, b) => a.position - b.position || a.slug.localeCompare(b.slug))
        return { ...content, questionCategories }
      })
      selectCategory(created.slug)
      setName('')
      void queryClient.invalidateQueries({ queryKey: queryKeys.content })
    },
  })
  const canAdd = name.trim() !== '' && !add.isPending
  const submit = () => {
    if (canAdd) add.mutate(name.trim())
  }

  return (
    <div className="flex min-w-0 flex-col gap-3">
      <Field label={t('questions.category')}>
        <select className="search" value={category ?? ''} disabled={add.isPending} onChange={(e) => selectCategory(e.target.value || null)}>
          <option value="">—</option>
          {questionCategories.map((item) => <option key={item.slug} value={item.slug}>{item.name}</option>)}
        </select>
      </Field>
      <div className="flex gap-2">
        <input
          className="search search-sm min-w-0 flex-1"
          placeholder={t('questions.newCategory')}
          aria-label={t('questions.newCategory')}
          value={name}
          disabled={add.isPending}
          onChange={(e) => setName(e.target.value)}
          onKeyDown={(e) => {
            if (e.key !== 'Enter' || e.nativeEvent.isComposing) return
            e.preventDefault()
            submit()
          }}
        />
        <button type="button" className="btn-ghost" disabled={!canAdd} onClick={submit}>
          {add.isPending ? t('questions.adding') : t('questions.addShort')}
        </button>
      </div>
      {add.isError && <p role="alert" className="text-sm text-[var(--pink)]">{add.error.message}</p>}
      {subcategories.length > 0 && (
        <Field label={t('questions.subcategory')}>
          <select
            className="search"
            value={subcategory ?? ''}
            disabled={add.isPending}
            onChange={(e) => onChange(category, e.target.value || null)}
          >
            <option value="">—</option>
            {subcategories.map((item) => <option key={item.slug} value={item.slug}>{item.name}</option>)}
          </select>
        </Field>
      )}
    </div>
  )
}
