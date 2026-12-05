import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import { CategoryTag, useSections } from '@/entities/category'
import { CompanyTag, DifficultyTag, ManualSolveButton, ReferenceSolution, SolvedTag, TestCases, useTaskStats, type TaskDef } from '@/entities/task'
import { AddToMistakes } from '@/features/add-to-mistakes'
import { AttemptHistory } from '@/features/attempt-history'
import { SolveTimer, useSolveTimer } from '@/features/solve-timer'
import { RunConsole, RunOutput, statusTone, useRunCode, useSaveSolution } from '@/features/run-code'
import { useAuth } from '@/shared/auth/AuthContext'
import { highlight } from '@/shared/lib/highlight'
import { usePersistentState } from '@/shared/lib/storage'
import { CodeEditor, ConfirmDialog, RichBlocks } from '@/shared/ui'
import { DatabaseTables } from './DatabaseTables'

type TaskLanguage = 'go' | 'java' | 'sql'

const LANGUAGES: { id: TaskLanguage; label: string }[] = [
  { id: 'go', label: 'Go' },
  { id: 'java', label: 'Java' },
  { id: 'sql', label: 'PostgreSQL' },
]

const TABS = ['description', 'databaseSetup', 'databaseTables', 'tests', 'solution', 'attempts', 'output'] as const

/** LeetCode-style split view: statement and output on the left, editor on the right. */
export function TaskWorkspace({ task, editorActions, adminActions }: { task: TaskDef; editorActions?: ReactNode; adminActions?: ReactNode }) {
  const { t } = useTranslation()
  const sections = useSections()
  const { title, description } = task
  const { isSolved, counts } = useTaskStats()
  const { passed, failed } = counts(task.slug)
  const { user } = useAuth()
  // Drafts belong to the signed-in user; the admin also inherits drafts saved before accounts existed.
  const [preferredLanguage, setPreferredLanguage] = usePersistentState<'go' | 'java'>(`u${user.id}:editor-language`, 'go')
  const [taskLanguage, setTaskLanguage] = useState<TaskLanguage | null>(null)
  const language = taskLanguage ?? (task.isSQL ? 'sql' : preferredLanguage)
  const setLanguage = (next: TaskLanguage) => {
    if (task.isSQL || next === 'sql') setTaskLanguage(next)
    else {
      setTaskLanguage(null)
      setPreferredLanguage(next)
    }
  }
  // One draft per language; the Go key is unchanged so existing drafts are kept.
  const [goCode, setGoCode] = usePersistentState(`u${user.id}:code:${task.slug}`, task.template, user.role === 'admin' ? `code:${task.slug}` : undefined)
  const [javaCode, setJavaCode] = usePersistentState(`u${user.id}:code:java:${task.slug}`, task.javaTemplate)
  const [sqlCode, setSQLCode] = usePersistentState(`u${user.id}:code:sql:${task.slug}`, task.sqlTemplate)
  const code = { go: goCode, java: javaCode, sql: sqlCode }[language]
  const setCode = { go: setGoCode, java: setJavaCode, sql: setSQLCode }[language]
  const { hasTests } = task
  const canRun = language === 'go' || (language === 'sql' && task.isSQL)
  const canSubmit = language === 'go' && hasTests
  const tabs = TABS.filter((id) => task.isSQL || (id !== 'databaseSetup' && id !== 'databaseTables'))
  const requested = useSearchParams()[0].get('tab') // lets a tab be linked to, e.g. ?tab=attempts
  const [selectedTab, setTab] = useState<(typeof TABS)[number]>(tabs.find((x) => x === requested) ?? 'description')
  const tab = tabs.includes(selectedTab) ? selectedTab : 'description'
  const [resetting, setResetting] = useState(false)
  // Submit records an attempt (and the timer, stats, Output tab); Run only runs the code and prints into the console.
  const { run: submitRun, status, result, isPending } = useRunCode(task.slug)
  const dry = useRunCode(task.slug, { dryRun: true })
  const [consoleOpen, setConsoleOpen] = useState(false)
  const busy = isPending || dry.isPending
  const timer = useSolveTimer(task.slug)
  const saver = useSaveSolution(task.slug)
  const [justSaved, setJustSaved] = useState(false)

  // For code that cannot be submitted (no tests yet, or Java): keep it as a "saved" submission instead.
  const save = () => {
    if (!code.trim() || saver.isPending) return
    saver.mutate(
      { code, language },
      {
        onSuccess: () => {
          setJustSaved(true)
          setTimeout(() => setJustSaved(false), 2000)
        },
      },
    )
  }

  const runOnly = () => {
    if (!canRun || busy || (language === 'sql' && !code.trim())) return
    dry.run(
      language === 'sql' ? { language, code } : { code, harness: task.harness },
      { onSettled: () => setConsoleOpen(true) },
    )
  }

  const prepareDatabase = () => {
    if (busy) return
    dry.run({ language: 'sql', prepare: true }, { onSettled: () => setConsoleOpen(true) })
  }

  const submit = () => {
    if (!canSubmit || busy) return
    setTab('output')
    // Only a running timer is attached; on a pass the backend stores it and the timer freezes at that reading.
    const solveTimeMs = timer.running ? timer.elapsed() : undefined
    submitRun(
      { code, harness: task.harness, solveTimeMs },
      { onSuccess: (r) => r.status === 'passed' && solveTimeMs !== undefined && timer.finish(solveTimeMs) },
    )
  }

  return (
    <div className="workspace">
      <section className="panel flex min-h-0 flex-col">
        <div className="flex overflow-x-auto whitespace-nowrap border-b border-[var(--border)]">
          {tabs.map((id) => (
            <button key={id} onClick={() => setTab(id)} className={`tab ${tab === id ? 'tab-active' : ''}`}>
              {t(`task.${id}`)}
              {id === 'output' && status !== 'idle' && <span className={`ml-2 text-xs ${statusTone[status]}`}>●</span>}
            </button>
          ))}
        </div>

        <div className="min-h-0 flex-1 overflow-auto p-6">
          {tab === 'description' ? (
            <>
              <div className="mb-2 flex items-center justify-between gap-3 text-sm">
                <Link to="/problems" className="text-[var(--muted)] hover:text-[var(--cyan)]">
                  {t('task.back')}
                </Link>
                {adminActions}
              </div>
              <h1 className="neon-title mb-3 text-2xl font-bold">
                <span className="mr-2 text-[var(--muted)]">#{task.number}</span>
                {title}
              </h1>
              <div className="mb-5 flex flex-wrap gap-2">
                <DifficultyTag difficulty={task.difficulty} />
                {isSolved(task.slug) && <SolvedTag />}
                <span className="tag tag-cat" title={t('task.timeLimitHint')}>
                  {t('task.timeLimit', { sec: task.timeLimitSec })}
                </span>
                {sections.filter((section) => task.sectionSlugs?.includes(section.slug)).map((section) => (
                  <span key={section.slug} className="tag tag-cat">{section.name}</span>
                ))}
                {task.categories.map((c) => (
                  <CategoryTag key={c} slug={c} />
                ))}
                {task.companies.map((c) => (
                  <CompanyTag key={c} slug={c} />
                ))}
              </div>
              {(passed > 0 || failed > 0) && (
                <p className="mb-5 text-sm text-[var(--muted)]">
                  <span className="text-[var(--green)]">{t('task.statsSolved', { count: passed })}</span>
                  {' · '}
                  <span className="text-[var(--pink)]">{t('task.statsFailed', { count: failed })}</span>
                </p>
              )}
              <RichBlocks blocks={description} />
              {task.leetcodeUrl && (
                <div className="mt-6 flex justify-end border-t border-[var(--border)] pt-3">
                  <a href={task.leetcodeUrl} target="_blank" rel="noopener noreferrer" className="text-xs text-[var(--amber)] hover:underline">
                    {t('task.leetcode')}
                  </a>
                </div>
              )}
            </>
          ) : tab === 'databaseSetup' ? (
            task.sqlSetup ? (
              <>
                <p className="mb-3 text-[var(--muted)]">{t('task.databaseSetupHint')}</p>
                <pre className="code-block mb-4">{highlight(task.sqlSetup, 'sql')}</pre>
                <button className="btn-ghost" disabled={busy} onClick={prepareDatabase}>{t('task.prepareDatabase')}</button>
              </>
            ) : <p className="text-[var(--muted)]">{t('task.noDatabaseSetup')}</p>
          ) : tab === 'databaseTables' ? (
            <DatabaseTables />
          ) : tab === 'tests' ? (
            <TestCases task={task} />
          ) : tab === 'solution' ? (
            <ReferenceSolution key={task.slug} task={task} />
          ) : tab === 'attempts' ? (
            <AttemptHistory
              taskSlug={task.slug}
              renderActions={(attempt) => <AddToMistakes attempt={attempt} />}
              onRestore={(old, lang) => {
                setLanguage(lang) // the code goes back into the editor it was written in
                const restore = { go: setGoCode, java: setJavaCode, sql: setSQLCode }[lang]
                restore(old)
                setTab('description')
              }}
            />
          ) : (
            <RunOutput status={status} result={result} />
          )}
        </div>
      </section>

      <section className="panel flex min-h-0 flex-col">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-2 border-b border-[var(--border)] p-3">
          <span className="flex gap-1" role="group" aria-label={t('task.language')}>
            {LANGUAGES.filter((l) => l.id !== 'sql' || task.isSQL || language === 'sql').map((l) => (
              <button key={l.id} className={`chip ${language === l.id ? 'chip-active' : ''}`} aria-pressed={language === l.id} onClick={() => setLanguage(l.id)}>
                {l.label}
              </button>
            ))}
          </span>
          <button className="btn-ghost" onClick={() => setResetting(true)}>
            {t('task.reset')}
          </button>
          <div className="ml-auto flex flex-wrap items-center justify-end gap-x-3 gap-y-2">
            {editorActions}
            <SolveTimer timer={timer} />
            {!canSubmit && (
              <button className="btn-ghost" onClick={save} disabled={saver.isPending || !code.trim()} title={t('task.saveHint')}>
                {justSaved ? t('task.saved') : saver.isError ? t('task.saveFailed') : t('task.save')}
              </button>
            )}
            <span className="tip" data-tip={canRun ? t('task.runHint') : t(language === 'sql' ? 'task.sqlNotRunnable' : 'task.javaNotRunnable')}>
              <button className="btn-ghost" onClick={runOnly} disabled={busy || !canRun || (language === 'sql' && !code.trim())}>
                {dry.isPending && <span className="spinner" aria-hidden="true" />}
                {dry.isPending ? t('task.running') : t('task.run')}
              </button>
            </span>
            {canSubmit ? (
              <span className="tip" data-tip={t('task.submitHint')}>
                <button className="btn-run" onClick={submit} disabled={busy}>
                  {isPending && <span className="spinner" aria-hidden="true" />}
                  {isPending ? t('task.submitting') : t('task.submit')}
                </button>
              </span>
            ) : (language !== 'sql' || !hasTests) && (
              <ManualSolveButton taskSlug={task.slug} language={language} className="btn-run" />
            )}
          </div>
        </div>
        <div className="min-h-0 flex-1">
          <CodeEditor
            value={code}
            onChange={setCode}
            onRun={canRun ? runOnly : save}
            onSubmit={canSubmit ? submit : undefined}
            label={LANGUAGES.find((l) => l.id === language)?.label}
            language={language}
          />
        </div>
        <RunConsole status={dry.status} result={dry.result} isSQL={dry.isSQL} open={consoleOpen} onOpenChange={setConsoleOpen} />
      </section>
      <ConfirmDialog
        open={resetting}
        title={t('task.resetTitle')}
        message={t('task.resetConfirm')}
        confirmLabel={t('task.resetAction')}
        onConfirm={() => {
          setCode({ go: task.template, java: task.javaTemplate, sql: task.sqlTemplate }[language])
          setResetting(false)
        }}
        onCancel={() => setResetting(false)}
      />
    </div>
  )
}
