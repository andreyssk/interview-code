import { useIsMutating, useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { Link, Navigate, useLocation, useParams } from 'react-router-dom'
import { EncounterFields, FollowUpFields } from '@/entities/question'
import { createCompanyMutationKey, saveQuestion, type QuestionDraft } from '@/shared/api/admin'
import { queryKeys } from '@/shared/api/queryKeys'
import { useAuth } from '@/shared/auth/AuthContext'
import { useContent } from '@/shared/content/ContentContext'
import { Field, Icon, RichTextEditor } from '@/shared/ui'

const blank: QuestionDraft = {
  title: '', category: null, subcategory: null, encounters: [{ source: '', company: null }], followUps: [], answer: [{ p: '' }],
}

const AUTOSAVE_MS = 2000

/** Where Back and a successful save lead when the editor was not opened from somewhere specific. */
const DEFAULT_BACK = '/admin/questions'

/** The page the editor was opened from (an "edit" icon passes it in the router state), else the admin list. */
function useBackTo() {
  const from = (useLocation().state as { from?: unknown } | null)?.from
  return typeof from === 'string' && from.startsWith('/') ? from : DEFAULT_BACK
}

/**
 * Create (/admin/questions/new) or edit (/admin/questions/edit/:id) a question.
 * A focus page: the app header is hidden (see App), a sidebar holds the metadata and the answer editor is the hero.
 */
export function QuestionForm() {
  const { user } = useAuth()
  const back = useBackTo()
  const { id } = useParams()
  const { questions } = useContent()
  if (user.role !== 'admin') return <Navigate to="/" replace />
  const existing = questions.find((q) => String(q.id) === id)
  if (id && !existing) {
    return (
      <div className="flex flex-col items-start gap-3 p-5">
        <Link to={back} className="btn-ghost">
          ← Back
        </Link>
        <p className="text-[var(--pink)]">No such question.</p>
      </div>
    )
  }
  return <Form key={id ?? 'new'} initial={existing ?? blank} />
}

function Form({ initial }: { initial: QuestionDraft }) {
  const back = useBackTo()
  const queryClient = useQueryClient()
  const { questionCategories, questionSubcategories } = useContent()
  const [q, setQ] = useState(initial)
  const categorySubs = q.category ? questionSubcategories.filter((c) => c.category === q.category) : []

  // Saving keeps the form open. A new question gets its id from the first save, so later saves update it
  // instead of creating a duplicate.
  const [saved, setSaved] = useState(false)
  const save = useMutation({
    mutationFn: () => saveQuestion({ ...q, title: q.title.trim() }),
    onSuccess: (saved) => {
      setQ((p) => ({ ...p, id: saved.id }))
      queryClient.invalidateQueries({ queryKey: queryKeys.content })
      setSaved(true)
    },
  })
  useEffect(() => {
    if (!saved) return
    const timer = setTimeout(() => setSaved(false), 2500)
    return () => clearTimeout(timer)
  }, [saved])
  const creatingCompany = useIsMutating({ mutationKey: createCompanyMutationKey }) > 0
  const canSave = q.title.trim() !== '' && !save.isPending && !creatingCompany

  // Autosave after 2 seconds without changes to the answer, encounters or follow-ups. Any further change restarts
  // the wait; a pending save or an empty title just postpones it.
  const [dirty, setDirty] = useState(false)
  const { mutate } = save
  useEffect(() => {
    if (!dirty || !canSave) return
    const timer = setTimeout(() => {
      setDirty(false)
      mutate()
    }, AUTOSAVE_MS)
    return () => clearTimeout(timer)
  }, [dirty, canSave, q, mutate])

  return (
    <form
      className="fit-form grid lg:grid-cols-[19rem_minmax(0,1fr)] lg:grid-rows-[minmax(0,1fr)]"
      onSubmit={(e) => {
        e.preventDefault()
        if (canSave) {
          setDirty(false)
          save.mutate()
        }
      }}
      onKeyDown={(e) => {
        if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
          e.preventDefault()
          if (canSave) {
            setDirty(false)
            save.mutate()
          }
        }
      }}
    >
      <Link to={back} className="btn-ghost fab fixed top-3 left-4 z-30">
        ← Back
      </Link>
      <aside className="flex flex-col gap-5 p-4 pt-16 lg:min-h-0 lg:overflow-y-auto lg:border-r lg:border-[var(--border)]">
        <Field label="Question">
          <textarea className="search resize-none" rows={3} value={q.title} onChange={(e) => setQ({ ...q, title: e.target.value.replace(/\n/g, ' ') })} autoFocus />
        </Field>
        <FollowUpFields
          value={q.followUps}
          onChange={(followUps) => {
            setQ((p) => ({ ...p, followUps }))
            setDirty(true)
          }}
        />
        <Field label="Category (optional)">
          <select className="search" value={q.category ?? ''} onChange={(e) => setQ({ ...q, category: e.target.value || null, subcategory: null })}>
            <option value="">none</option>
            {questionCategories.map((c) => (
              <option key={c.slug} value={c.slug}>
                {c.name}
              </option>
            ))}
          </select>
        </Field>
        {categorySubs.length > 0 && (
          <Field label="Subcategory (optional)">
            <select className="search" value={q.subcategory ?? ''} onChange={(e) => setQ({ ...q, subcategory: e.target.value || null })}>
              <option value="">none</option>
              {categorySubs.map((c) => (
                <option key={c.slug} value={c.slug}>
                  {c.name}
                </option>
              ))}
            </select>
          </Field>
        )}
        <EncounterFields
          value={q.encounters}
          onChange={(update) => {
            setQ((p) => ({ ...p, encounters: update(p.encounters) }))
            setDirty(true)
          }}
        />
      </aside>
      <div className="flex h-[70dvh] min-h-0 flex-col lg:h-auto">
        <RichTextEditor
          flush
          initial={initial.answer}
          onChange={(b) => {
            setQ((p) => ({ ...p, answer: b }))
            setDirty(true)
          }}
          actions={
            <>
              <span role="status" className="text-sm">
                {saved && <span className="text-[var(--green)]">Saved ✓</span>}
                {save.isError && <span className="text-[var(--pink)]">{save.error.message}</span>}
              </span>
              <button type="submit" className="icon-btn" title="Save (Ctrl+S)" aria-label="Save question" disabled={!canSave}>
                <Icon name="save" />
              </button>
            </>
          }
        />
      </div>
    </form>
  )
}
