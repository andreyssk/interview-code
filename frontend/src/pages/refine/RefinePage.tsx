import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { jsonInit, request } from '@/shared/api/http'
import { useCompletePractice } from '@/shared/api/progress'
import { useAuth } from '@/shared/auth/AuthContext'
import { highlight, type EditorLanguage } from '@/shared/lib/highlight'
import { CodeEditor, Modal } from '@/shared/ui'

interface Skill {
  id: number
  name: string
  questionCount: number
}

interface Question {
  id: number
  prompt: string
  language: EditorLanguage
  answer: string
  starterCode: string
}

const skillsKey = ['refine', 'skills'] as const
const questionsKey = (id: number) => ['refine', 'questions', id] as const
const skillsURL = '/api/refine/skills'
const adminURL = '/api/admin/refine/skills'

export function RefinePage() {
  const { id } = useParams()
  const { t } = useTranslation()
  const { user } = useAuth()
  const [creating, setCreating] = useState(false)
  const skills = useQuery({ queryKey: skillsKey, queryFn: () => request<Skill[]>(skillsURL) })

  if (skills.isPending) return <p>{t('loading')}</p>
  if (skills.isError) return <p role="alert">{skills.error.message}</p>

  if (id !== undefined) {
    const skill = skills.data.find((item) => String(item.id) === id)
    return (
      <>
        <Link className="btn-ghost" to="/refine">{t('refine.back')}</Link>
        {skill ? <SkillPage key={skill.id} skill={skill} /> : <p>{t('refine.skillNotFound')}</p>}
      </>
    )
  }

  return (
    <section className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1>{t('nav.refine')}</h1>
        {user.role === 'admin' && (
          <button className="btn-run" onClick={() => setCreating(true)}>{t('refine.addSkill')}</button>
        )}
      </div>
      {skills.data.length === 0 && <p>{t('refine.noSkills')}</p>}
      <div className="grid gap-3 sm:grid-cols-2">
        {skills.data.map((skill) => (
          <Link key={skill.id} className="panel flex flex-col gap-2 p-4" to={String(skill.id)}>
            <strong>{skill.name}</strong>
            <span className="text-sm text-[var(--muted)]">{t('refine.questionCount', { count: skill.questionCount })}</span>
          </Link>
        ))}
      </div>
      {creating && user.role === 'admin' && <SkillForm onClose={() => setCreating(false)} />}
    </section>
  )
}

function SkillForm({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const client = useQueryClient()
  const [name, setName] = useState('')
  const save = useMutation({
    mutationFn: () => request<Skill>(adminURL, jsonInit('POST', { name })),
    onSuccess: async (skill) => {
      await client.invalidateQueries({ queryKey: skillsKey })
      onClose()
      navigate(`/refine/${skill.id}`)
    },
  })

  return (
    <Modal open form title={t('refine.addSkill')} onClose={() => { if (!save.isPending) onClose() }}>
      <form className="flex flex-col gap-4" onSubmit={(e) => {
        e.preventDefault()
        if (name.trim() && !save.isPending) save.mutate()
      }}>
        <label className="flex flex-col gap-2">
          {t('refine.skillName')}
          <input className="search" value={name} onChange={(e) => setName(e.target.value)} required />
        </label>
        {save.isError && <p role="alert">{save.error.message}</p>}
        <div className="modal-actions">
          <button type="button" className="btn-ghost" disabled={save.isPending} onClick={onClose}>{t('dialog.cancel')}</button>
          <button className="btn-run" disabled={!name.trim() || save.isPending}>{t('refine.save')}</button>
        </div>
      </form>
    </Modal>
  )
}

function SkillPage({ skill }: { skill: Skill }) {
  const { t } = useTranslation()
  const { user } = useAuth()
  const [dialog, setDialog] = useState<'question' | 'practice' | null>(null)
  const questions = useQuery({
    queryKey: questionsKey(skill.id),
    queryFn: () => request<Question[]>(`${skillsURL}/${skill.id}/questions`),
  })

  return (
    <section className="mt-4 flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h1>{skill.name}</h1>
        <div className="flex flex-wrap gap-2">
          {user.role === 'admin' && (
            <button className="btn-ghost" onClick={() => setDialog('question')}>{t('refine.addQuestion')}</button>
          )}
          <button className="btn-run" disabled={!questions.data?.length} onClick={() => setDialog('practice')}>
            {t('refine.start')}
          </button>
        </div>
      </div>
      {questions.isPending && <p>{t('loading')}</p>}
      {questions.isError && <p role="alert">{questions.error.message}</p>}
      {questions.data?.length === 0 && <p>{t('refine.noQuestions')}</p>}
      {user.role === 'admin' && questions.data?.map((question) => (
        <details className="panel p-4" key={question.id}>
          <summary className="cursor-pointer whitespace-pre-wrap">{question.prompt}</summary>
          <pre className="code-block mt-3">{highlight(question.answer, question.language)}</pre>
        </details>
      ))}
      {dialog === 'question' && user.role === 'admin' && (
        <QuestionForm skillId={skill.id} onClose={() => setDialog(null)} />
      )}
      {dialog === 'practice' && questions.data && (
        <Practice skill={skill} questions={questions.data} onClose={() => setDialog(null)} />
      )}
    </section>
  )
}

function QuestionForm({ skillId, onClose }: { skillId: number; onClose: () => void }) {
  const { t } = useTranslation()
  const client = useQueryClient()
  const [prompt, setPrompt] = useState('')
  const [language, setLanguage] = useState<EditorLanguage>('go')
  const [starterCode, setStarterCode] = useState('')
  const [answer, setAnswer] = useState('')
  const valid = Boolean(prompt.trim() && answer.trim())
  const save = useMutation({
    mutationFn: () => request<Question>(`${adminURL}/${skillId}/questions`, jsonInit('POST', { prompt, language, answer, starterCode })),
    onSuccess: async () => {
      await Promise.all([
        client.invalidateQueries({ queryKey: questionsKey(skillId) }),
        client.invalidateQueries({ queryKey: skillsKey }),
      ])
      onClose()
    },
  })

  return (
    <Modal open wide form title={t('refine.addQuestion')} onClose={() => { if (!save.isPending) onClose() }}>
      <form className="flex flex-col gap-4" onSubmit={(e) => {
        e.preventDefault()
        if (valid && !save.isPending) save.mutate()
      }}>
        <label className="flex flex-col gap-2">
          {t('refine.prompt')}
          <textarea className="search" rows={3} value={prompt} onChange={(e) => setPrompt(e.target.value)} required />
        </label>
        <label className="flex flex-col gap-2">
          {t('refine.language')}
          <select className="search" value={language} onChange={(e) => setLanguage(e.target.value as EditorLanguage)}>
            <option value="go">Go</option>
            <option value="java">Java</option>
            <option value="sql">SQL</option>
          </select>
        </label>
        <div>
          <p className="mb-2">{t('refine.starterCode')}</p>
          <div className="h-24">
            <CodeEditor value={starterCode} onChange={setStarterCode} language={language} label={t('refine.starterCode')} />
          </div>
        </div>
        <div>
          <p className="mb-2">{t('refine.codeAnswer')}</p>
          <div className="h-64">
            <CodeEditor value={answer} onChange={setAnswer} language={language} label={t('refine.codeAnswer')} />
          </div>
        </div>
        {save.isError && <p role="alert">{save.error.message}</p>}
        <div className="modal-actions">
          <button type="button" className="btn-ghost" disabled={save.isPending} onClick={onClose}>{t('dialog.cancel')}</button>
          <button className="btn-run" disabled={!valid || save.isPending}>{t('refine.save')}</button>
        </div>
      </form>
    </Modal>
  )
}

function Practice({ skill, questions, onClose }: { skill: Skill; questions: Question[]; onClose: () => void }) {
  const { t } = useTranslation()
  const [count, setCount] = useState(String(Math.min(10, questions.length)))
  const [deck, setDeck] = useState<Question[]>([])
  const [index, setIndex] = useState(0)
  const question = deck[index]

  return (
    <Modal open wide form title={skill.name} onClose={onClose}>
      {deck.length === 0 ? (
        <form className="flex flex-col gap-4" onSubmit={(e) => {
          e.preventDefault()
          const chosen = Number(count)
          if (!Number.isInteger(chosen) || chosen < 1 || chosen > questions.length) return
          const shuffled = [...questions]
          for (let i = shuffled.length - 1; i > 0; i--) {
            const j = Math.floor(Math.random() * (i + 1))
            ;[shuffled[i], shuffled[j]] = [shuffled[j], shuffled[i]]
          }
          setDeck(shuffled.slice(0, chosen))
        }}>
          <label className="flex flex-col gap-2">
            {t('session.count')}
            <input className="search" type="number" min={1} max={questions.length} value={count} onChange={(e) => setCount(e.target.value)} required />
          </label>
          <div className="modal-actions">
            <button type="button" className="btn-ghost" onClick={onClose}>{t('dialog.cancel')}</button>
            <button className="btn-run">{t('refine.start')}</button>
          </div>
        </form>
      ) : question ? (
        <PracticeQuestion key={question.id} question={question} index={index} total={deck.length} onNext={() => setIndex(index + 1)} />
      ) : (
        <div className="flex flex-col gap-4">
          <p role="status">{t('refine.complete', { count: deck.length })}</p>
          <div className="modal-actions">
            <button className="btn-run" onClick={onClose}>{t('refine.done')}</button>
          </div>
        </div>
      )}
    </Modal>
  )
}

function PracticeQuestion({ question, index, total, onNext }: { question: Question; index: number; total: number; onNext: () => void }) {
  const { t } = useTranslation()
  const [answer, setAnswer] = useState(question.starterCode ?? '')
  const [revealed, setRevealed] = useState(false)
  const complete = useCompletePractice('skill', question.id, onNext)
  return (
    <div className="flex flex-col gap-4">
      <p className="text-sm text-[var(--muted)]">{t('refine.progress', { current: index + 1, total })}</p>
      <p className="whitespace-pre-wrap">{question.prompt}</p>
      <div>
        <p className="mb-2">{t('refine.yourAnswer', { language: { go: 'Go', java: 'Java', sql: 'SQL' }[question.language] })}</p>
        <CodeEditor value={answer} onChange={setAnswer} language={question.language} label={t('refine.answerLabel')} />
      </div>
      {revealed && (
        <div>
          <p className="mb-2">{t('refine.codeAnswer')}</p>
          <pre className="code-block">{highlight(question.answer, question.language)}</pre>
        </div>
      )}
      <div className="modal-actions">
        {revealed ? (
          <>
            {complete.isError && <p role="alert">{t('progress.saveError')}</p>}
            <button className="btn-run" disabled={complete.isPending} onClick={() => complete.mutate(true)}>{t('progress.correct', { xp: 5 })}</button>
            <button className="btn-ghost" disabled={complete.isPending} onClick={() => complete.mutate(false)}>{t('progress.incorrect', { xp: 2.5 })}</button>
          </>
        ) : (
          <button className="btn-run" onClick={() => setRevealed(true)}>{t('session.showAnswer')}</button>
        )}
      </div>
    </div>
  )
}
