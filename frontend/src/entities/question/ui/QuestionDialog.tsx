import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import type { Question, QuestionEncounter } from '@/shared/api/content'
import { EncounterFields } from './EncounterFields'
import { FollowUpFields } from './FollowUpFields'
import { QuestionCategoryFields } from './QuestionCategoryFields'
import { createCompanyMutationKey, createQuestionCategoryMutationKey, saveQuestion } from '@/shared/api/admin'
import { queryKeys } from '@/shared/api/queryKeys'
import { Field, Modal, RichTextEditor, type Block } from '@/shared/ui'

/** Create or edit a question without leaving the current list. */
export function QuestionDialog({ question, onClose, initialCategory = '', initialCompany = null }: {
  question?: Question
  onClose: () => void
  initialCategory?: string
  initialCompany?: string | null
}) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [title, setTitle] = useState(question?.title ?? '')
  const [category, setCategory] = useState<string | null>(question?.category ?? (initialCategory || null))
  const [subcategory, setSubcategory] = useState<string | null>(question?.subcategory ?? null)
  const [encounters, setEncounters] = useState<QuestionEncounter[]>(question?.encounters ?? [{ source: '', company: initialCompany }])
  const [followUps, setFollowUps] = useState<string[]>(question?.followUps ?? [])
  const [answer, setAnswer] = useState<Block[]>(question?.answer ?? [{ p: '' }])

  const save = useMutation({
    mutationFn: () =>
      saveQuestion({ id: question?.id, title: title.trim(), category, subcategory, encounters, followUps, answer }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.content })
      onClose()
    },
  })
  const creatingCompany = useIsMutating({ mutationKey: createCompanyMutationKey }) > 0
  const creatingCategory = useIsMutating({ mutationKey: createQuestionCategoryMutationKey }) > 0
  const canSave = title.trim() !== '' && !save.isPending && !creatingCompany && !creatingCategory

  return (
    <Modal open form title={t(question ? 'questions.editTitle' : 'questions.addTitle')} onClose={onClose}>
      <form
        className="flex flex-col gap-4"
        onSubmit={(e) => {
          e.preventDefault()
          if (canSave) save.mutate()
        }}
      >
        <Field label={t('questions.fieldQuestion')}>
          <textarea className="search resize-none" rows={2} value={title} onChange={(e) => setTitle(e.target.value.replace(/\n/g, ' '))} autoFocus />
        </Field>
        <FollowUpFields value={followUps} onChange={setFollowUps} />
        <div className="grid gap-4 sm:grid-cols-2">
          <QuestionCategoryFields
            category={category}
            subcategory={subcategory}
            onChange={(category, subcategory) => {
              setCategory(category)
              setSubcategory(subcategory)
            }}
          />
          <EncounterFields value={encounters} onChange={setEncounters} />
        </div>
        <Field label={t('questions.fieldAnswer')} group>
          <div className="flex h-72 min-h-0 flex-col">
            <RichTextEditor initial={answer} onChange={setAnswer} />
          </div>
        </Field>
        {save.isError && (
          <p role="alert" className="text-sm text-[var(--pink)]">
            {save.error.message}
          </p>
        )}
        <div className="modal-actions">
          <button type="button" className="btn-ghost" onClick={onClose}>
            {t('dialog.cancel')}
          </button>
          <button type="submit" className="btn-run" disabled={!canSave}>
            {save.isPending ? t('questions.saving') : t('questions.save')}
          </button>
        </div>
      </form>
    </Modal>
  )
}
