import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { CompanyTag } from '@/entities/task'
import { QuestionDialog, QuestionFollowUps, QuestionFrequency, useQuestionCategories, useQuestionSubcategories, type Question } from '@/entities/question'
import { useAuth } from '@/shared/auth/AuthContext'
import { Chevron, Icon, RichBlocks } from '@/shared/ui'
import { QuestionEncounters } from './QuestionEncounters'
import { QuestionViewer } from './QuestionViewer'

/**
 * A question as an accordion row with its title, category, and companies.
 * Icons: view it at viewport size, view it in browser fullscreen, and (admins) edit.
 */
export function QuestionCard({ question, defaultOpen = false }: { question: Question; defaultOpen?: boolean }) {
  const { t } = useTranslation()
  const categories = useQuestionCategories()
  const subcategories = useQuestionSubcategories()
  const category = categories.find((item) => item.slug === question.category)?.name
    ?? question.category ?? t('questions.uncategorized')
  const subcategory = subcategories.find((item) => item.slug === question.subcategory && item.category === question.category)?.name
    ?? question.subcategory
  const [open, setOpen] = useState(defaultOpen)
  const [editing, setEditing] = useState(false)
  const [viewer, setViewer] = useState<null | 'viewport' | 'fullscreen'>(null)
  const { user } = useAuth()
  return (
    <div className="panel">
      <div className="flex items-center">
        <button className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1 py-3 pr-2 pl-4 text-left" aria-expanded={open} onClick={() => setOpen((v) => !v)}>
          <span className="min-w-0 flex-1 basis-60">
            <span className="block font-medium">{question.title}</span>
            <span className="block text-xs text-[var(--muted)]">
              {category}{subcategory && ` › ${subcategory}`}
            </span>
          </span>
          <span className="flex flex-wrap items-center gap-1.5">
            {question.companies.map((c) => (
              <CompanyTag key={c} slug={c} />
            ))}
          </span>
          <QuestionFrequency count={question.encounters.length} />
        </button>
        <button type="button" className="icon-btn" title="Open full size" aria-label="Open full size" onClick={() => setViewer('viewport')}>
          <Icon name="expand" />
        </button>
        <button type="button" className="icon-btn" title="Full screen" aria-label="Full screen" onClick={() => setViewer('fullscreen')}>
          <Icon name="maximize" />
        </button>
        {user.role === 'admin' && (
          <button type="button" className="icon-btn" title={t('questions.editTitle')} aria-label={t('questions.editTitle')} onClick={() => setEditing(true)}>
            <Icon name="edit" />
          </button>
        )}
        {/* The arrow is a second click target for the same toggle; the row button above is the accessible one. */}
        <button className="shrink-0 self-stretch py-3 pr-4 pl-2 text-[var(--muted)]" tabIndex={-1} aria-hidden="true" onClick={() => setOpen((v) => !v)}>
          <Chevron open={open} />
        </button>
      </div>
      {viewer && <QuestionViewer question={question} fullscreen={viewer === 'fullscreen'} onClose={() => setViewer(null)} />}
      {editing && <QuestionDialog question={question} onClose={() => setEditing(false)} />}
      {open && (
        <div className="border-t border-[var(--border)] px-5 py-4">
          <RichBlocks blocks={question.answer} />
          <QuestionFollowUps followUps={question.followUps} />
          <QuestionEncounters encounters={question.encounters} />
        </div>
      )}
    </div>
  )
}
