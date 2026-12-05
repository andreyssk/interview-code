import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useId, useMemo, useState } from 'react'
import { createTask, saveTask } from '@/shared/api/admin'
import { isSQLTask, normalizeSignature, type ApiTask, type Difficulty, type Signature, type TestCase } from '@/shared/api/content'
import { queryKeys } from '@/shared/api/queryKeys'
import { useContent } from '@/shared/content/ContentContext'
import { BlockEditor, CodeEditor, CompanyPicker, Field, MultiSelect, RichTextEditor } from '@/shared/ui'
import { TaskCategoryFields } from './TaskCategoryFields'

const blank: Initial = {
  slug: '',
  title: '',
  difficulty: 'easy',
  categories: [],
  companies: [],
  sources: [],
  leetcodeUrl: null,
  description: [{ p: '' }],
  solutionNotes: null,
  commonMistakes: null,
  solution: null,
  signature: { name: '', params: [{ name: '', type: '' }], returns: '' },
  tests: [],
  complexity: null,
  template: null,
  sqlSetup: null,
  timeLimitSec: null,
}

/** Blank rows are dropped; an entirely empty signature is saved as {} (a task with no function to write). */
function cleanSignature(sig: Signature): Partial<Signature> {
  const params = sig.params.filter((p) => p.name.trim() || p.type.trim())
  if (!sig.name && params.length === 0 && !sig.returns && !sig.mutates) return {}
  return { ...sig, params, returns: sig.returns || undefined, mutates: sig.mutates || undefined, compare: sig.compare || undefined }
}

const TESTS_HINT = '[{ "name": "example 1", "input": { "param": value }, "expected": value }, …]'

const tabs = ['Main', 'Code', 'Test', 'Solution', 'Meta', 'Legacy'] as const
type Tab = (typeof tabs)[number]

function TaskCodeField({ label, hint, value, onChange, language = 'go' }: {
  label: string
  hint?: string
  value: string
  onChange: (value: string) => void
  language?: 'go' | 'sql'
}) {
  return (
    <Field label={label} hint={hint} group>
      <div className="h-56 min-w-0 overflow-hidden rounded-xl border border-[var(--border)] focus-within:border-[var(--accent-line)]">
        <CodeEditor label={label} value={value} onChange={onChange} language={language} />
      </div>
    </Field>
  )
}

interface Props {
  /** The task to edit; omit to create a new one */
  slug?: string
  /** Called after a successful save */
  onDone: () => void
  onCancel: () => void
  /** Inside a dialog that already has a title: no heading and no top Cancel button */
  compact?: boolean
}

/** Create or edit a task. Used as an admin page and as a dialog on the task page. */
export function TaskForm({ slug, onDone, onCancel, compact }: Props) {
  const { tasks, categories, sections } = useContent()
  const existing = tasks.find((t) => t.slug === slug)
  if (slug && !existing) return <p className="text-[var(--pink)]">No such task.</p>
  return (
    <Form
      key={slug ?? 'new'}
      initial={existing ? { ...existing, signature: normalizeSignature(existing.signature) } : blank}
      isNew={!existing}
      categories={categories}
      sections={sections}
      onDone={onDone}
      onCancel={onCancel}
      compact={compact}
    />
  )
}

/** What the form edits: like a stored task, but the signature is always complete. */
type Initial = Omit<ApiTask, 'number' | 'signature'> & { signature: Signature }

function Form({
  initial,
  isNew,
  categories,
  sections,
  onDone,
  onCancel,
  compact,
}: { initial: Initial; isNew: boolean } & Pick<ReturnType<typeof useContent>, 'categories' | 'sections'> & Pick<Props, 'onDone' | 'onCancel' | 'compact'>) {
  const queryClient = useQueryClient()
  const { defaultTimeLimitSec, sources } = useContent()
  const tabsId = useId()
  const [tab, setTab] = useState<Tab>('Main')
  const [t, setT] = useState(initial)
  const [useClassicEditor, setUseClassicEditor] = useState(false)
  const [testsText, setTestsText] = useState(() => JSON.stringify(initial.tests, null, 2))
  const [testMode, setTestMode] = useState(isNew || initial.testCode != null ? 'go' : 'json')
  const [testCode, setTestCode] = useState(initial.testCode ?? '')
  const isSQL = isSQLTask(t, categories)
  const usesCodeTests = !isSQL && testMode === 'go'
  const language = isSQL ? 'sql' : 'go'
  const panelProps = (name: Tab) => ({
    id: `${tabsId}-${name}-panel`,
    'aria-labelledby': `${tabsId}-${name}-tab`,
    role: 'tabpanel',
    hidden: tab !== name,
  })

  const set = <K extends keyof Initial>(k: K, v: Initial[K]) => setT((p) => ({ ...p, [k]: v }))
  const setSig = (p: Partial<Signature>) => set('signature', { ...t.signature, ...p })

  const parsed = useMemo((): { tests?: TestCase[]; error?: string } => {
    try {
      const v: unknown = JSON.parse(testsText)
      return Array.isArray(v) ? { tests: v as TestCase[] } : { error: 'Tests must be a JSON array' }
    } catch (e) {
      return { error: e instanceof Error ? e.message : 'Invalid JSON' }
    }
  }, [testsText])

  const payload = (): Omit<ApiTask, 'number'> => ({
    ...t,
    tests: parsed.tests ?? initial.tests,
    testCode: usesCodeTests ? testCode : null,
    leetcodeUrl: t.leetcodeUrl?.trim() || null,
    solution: t.solution?.trim() ? t.solution : null,
    solutionNotes: t.solutionNotes && t.solutionNotes.length > 0 ? t.solutionNotes : null,
    commonMistakes: t.commonMistakes && t.commonMistakes.length > 0 ? t.commonMistakes : null,
    complexity: t.complexity && (t.complexity.time || t.complexity.space) ? t.complexity : null,
    template: t.template?.trim() ? t.template : null,
    sqlSetup: t.sqlSetup?.trim() ? t.sqlSetup : null,
    signature: cleanSignature(t.signature),
  })

  const save = useMutation({
    mutationFn: async () => {
      if (isNew) await createTask(payload())
      else await saveTask(payload())
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.content })
      onDone()
    },
  })

  const testError = usesCodeTests ? (testCode.trim() ? undefined : 'Enter a Go test file.') : parsed.error
  const canSave = t.title.trim() !== '' && !testError && !save.isPending

  return (
    <form
      className="flex flex-col gap-5"
      onSubmit={(e) => {
        e.preventDefault()
        if (canSave) save.mutate()
      }}
    >
      {!compact && (
        <div className="flex items-center justify-between gap-3">
          <h2 className="text-xl font-semibold">{isNew ? 'New task' : `Edit ${initial.title}`}</h2>
          <button type="button" className="btn-ghost" onClick={onCancel}>
            Cancel
          </button>
        </div>
      )}

      <div role="tablist" aria-label="Problem form" className="flex flex-wrap border-b border-[var(--border)]">
        {tabs.map((name, index) => (
          <button
            key={name}
            type="button"
            id={`${tabsId}-${name}-tab`}
            role="tab"
            aria-selected={tab === name}
            aria-controls={`${tabsId}-${name}-panel`}
            tabIndex={tab === name ? 0 : -1}
            className={`tab${tab === name ? ' tab-active' : ''}`}
            onClick={() => setTab(name)}
            onKeyDown={(e) => {
              const next = e.key === 'ArrowRight' ? (index + 1) % tabs.length
                : e.key === 'ArrowLeft' ? (index + tabs.length - 1) % tabs.length
                : e.key === 'Home' ? 0
                : e.key === 'End' ? tabs.length - 1
                : null
              if (next === null) return
              e.preventDefault()
              setTab(tabs[next])
              e.currentTarget.parentElement?.querySelectorAll('button')[next]?.focus()
            }}
          >
            {name}
          </button>
        ))}
      </div>

      <div {...panelProps('Main')} className="space-y-4">
        <Field label="Title">
          <input className="search" value={t.title} onChange={(e) => set('title', e.target.value)} />
        </Field>
        <TaskCategoryFields
          sections={sections}
          categories={categories}
          initial={initial.categories}
          initialSections={initial.sectionSlugs ?? []}
          onChange={(categories, sectionSlugs) => setT((previous) => ({ ...previous, categories, sectionSlugs }))}
        />
        <div role="group" aria-label="Statement" className="flex flex-col gap-1.5">
          <label className="flex w-fit cursor-pointer items-center gap-2 self-end text-sm text-[var(--muted)]">
            <input
              type="checkbox"
              role="switch"
              aria-label="Shitty editor mode"
              className="peer sr-only"
              checked={useClassicEditor}
              onChange={(e) => setUseClassicEditor(e.target.checked)}
            />
            <span aria-hidden="true" className="peer-not-checked:text-[var(--text)]">Normal</span>
            <span aria-hidden="true" className="relative h-6 w-11 rounded-full border border-[var(--border)] bg-[var(--green)] peer-checked:bg-lime-500 peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-[var(--accent-line)] motion-safe:transition-colors">
              <span className={`absolute top-0.5 left-0.5 size-[18px] rounded-full bg-white shadow-sm motion-safe:transition-transform${useClassicEditor ? ' translate-x-5' : ''}`} />
            </span>
            <span aria-hidden="true" className="peer-checked:text-[var(--text)]">Shitty</span>
          </label>
          {useClassicEditor ? (
            <BlockEditor initial={t.description} onChange={(blocks) => set('description', blocks)} />
          ) : (
            <RichTextEditor initial={t.description} onChange={(blocks) => set('description', blocks)} />
          )}
        </div>
      </div>

      <div {...panelProps('Code')} className="space-y-4">
        <TaskCodeField
          label={isSQL ? 'Starter SQL' : 'Starter code'}
          hint={isSQL ? undefined : 'Leave empty to generate starter code from the signature in Legacy.'}
          value={t.template ?? ''}
          onChange={(value) => set('template', value)}
          language={language}
        />
      </div>

      <div {...panelProps('Test')} className="space-y-4">
        {!isSQL && (
          <Field label="Test mode">
            <select className="search" value={testMode} onChange={(e) => setTestMode(e.target.value)}>
              <option value="go">Go code</option>
              <option value="json">JSON cases</option>
            </select>
          </Field>
        )}

        {usesCodeTests ? (
          <>
            <TaskCodeField
              label="Go test file"
              hint="Use package main and add your Test… functions and helpers in one file."
              value={testCode}
              onChange={setTestCode}
            />
            {testError && <p className="text-sm text-[var(--pink)]">{testError}</p>}
          </>
        ) : (
          <Field label="Tests (JSON)" hint={TESTS_HINT}>
            <textarea className="search font-mono text-sm" rows={10} value={testsText} onChange={(e) => setTestsText(e.target.value)} spellCheck={false} />
            {parsed.error ? (
              <span className="text-sm text-[var(--pink)]">{parsed.error}</span>
            ) : parsed.tests?.length ? (
              <span className="text-sm text-[var(--green)]">{parsed.tests.length} test(s)</span>
            ) : (
              <span className="text-sm text-[var(--amber)]">No tests: users can run their code but cannot submit it until you add some.</span>
            )}
          </Field>
        )}
      </div>

      <div {...panelProps('Solution')} className="space-y-4">
        <TaskCodeField
          label={isSQL ? 'Reference SQL query' : 'Reference solution code'}
          value={t.solution ?? ''}
          onChange={(value) => set('solution', value)}
          language={language}
        />
        <Field label="Solution notes" group>
          <RichTextEditor initial={t.solutionNotes ?? []} onChange={(blocks) => set('solutionNotes', blocks)} />
        </Field>
        <details className="panel p-4">
          <summary className="cursor-pointer text-sm">Complexity and common mistakes</summary>
          <div className="mt-4 space-y-4">
            <div className="grid gap-3 md:grid-cols-2">
              <Field label="Time complexity">
                <input className="search" value={t.complexity?.time ?? ''} onChange={(e) => set('complexity', { time: e.target.value, space: t.complexity?.space ?? '' })} placeholder="O(n)" />
              </Field>
              <Field label="Space complexity">
                <input className="search" value={t.complexity?.space ?? ''} onChange={(e) => set('complexity', { time: t.complexity?.time ?? '', space: e.target.value })} placeholder="O(1)" />
              </Field>
            </div>
            <Field label="Common mistakes" group>
              <RichTextEditor initial={t.commonMistakes ?? []} onChange={(blocks) => set('commonMistakes', blocks)} />
            </Field>
          </div>
        </details>
      </div>

      <div {...panelProps('Meta')} className="space-y-4">
        <div className="grid gap-4 md:grid-cols-2">
          <Field label="Difficulty">
            <select className="search" value={t.difficulty} onChange={(e) => set('difficulty', e.target.value as Difficulty)}>
              <option value="easy">easy</option>
              <option value="medium">medium</option>
              <option value="hard">hard</option>
            </select>
          </Field>
          <Field label="LeetCode link (optional)">
            <input className="search" value={t.leetcodeUrl ?? ''} onChange={(e) => set('leetcodeUrl', e.target.value)} placeholder="https://leetcode.com/problems/…" />
          </Field>
        </div>
        <Field label="Companies" group>
          <CompanyPicker value={t.companies} onChange={(v) => set('companies', v)} />
        </Field>
        <Field label="Sources" group>
          <MultiSelect label="Sources" placeholder="Search sources…" options={sources.map((s) => ({ value: s.slug, label: s.name }))} value={t.sources} onChange={(v) => set('sources', v)} />
        </Field>
        <Field label="Time limit per run (seconds)" hint={`Empty = the default of ${defaultTimeLimitSec} s. Between 1 and 30. Shown to users on the task page.`}>
          <input
            className="search search-sm"
            type="number"
            min={1}
            max={30}
            step={1}
            placeholder={`default (${defaultTimeLimitSec})`}
            value={t.timeLimitSec ?? ''}
            onChange={(e) => set('timeLimitSec', e.target.value === '' ? null : Math.max(1, Math.min(30, Math.round(Number(e.target.value)))))}
          />
        </Field>
        <TaskCodeField
          label="PostgreSQL setup (optional)"
          hint="Use CREATE TEMP TABLE and INSERT to set up sample data. This script runs when a user clicks Run setup."
          value={t.sqlSetup ?? ''}
          onChange={(value) => set('sqlSetup', value)}
          language="sql"
        />
      </div>

      <div {...panelProps('Legacy')} className="space-y-4">
        <fieldset className="panel flex flex-col gap-3 p-4">
          <legend className="px-2 text-xs uppercase tracking-wider text-[var(--muted)]">Function signature (Go)</legend>
          <div className="grid gap-3 md:grid-cols-2">
            <Field label="Function name">
              <input className="search" value={t.signature.name} onChange={(e) => setSig({ name: e.target.value.trim() })} placeholder="twoSum" />
            </Field>
            <Field label="Returns (empty for in-place)">
              <input className="search" value={t.signature.returns ?? ''} onChange={(e) => setSig({ returns: e.target.value.trim() })} placeholder="[]int" />
            </Field>
          </div>
          <div className="flex flex-col gap-2">
            <span className="text-xs uppercase tracking-wider text-[var(--muted)]">Parameters</span>
            {t.signature.params.map((p, i) => (
              <div key={i} className="flex gap-2">
                <input className="search" placeholder="name" value={p.name} onChange={(e) => setSig({ params: t.signature.params.map((x, j) => (j === i ? { ...x, name: e.target.value.trim() } : x)) })} />
                <input className="search" placeholder="Go type, e.g. []int" value={p.type} onChange={(e) => setSig({ params: t.signature.params.map((x, j) => (j === i ? { ...x, type: e.target.value } : x)) })} />
                <button type="button" className="btn-danger" aria-label="Remove parameter" onClick={() => setSig({ params: t.signature.params.filter((_, j) => j !== i) })}>
                  ✕
                </button>
              </div>
            ))}
            <div>
              <button type="button" className="chip" onClick={() => setSig({ params: [...t.signature.params, { name: '', type: '' }] })}>
                + Parameter
              </button>
            </div>
          </div>
          <div className="grid gap-3 md:grid-cols-2">
            <Field label="Modifies in place" hint="For tasks that change an argument instead of returning">
              <select className="search" value={t.signature.mutates ?? ''} onChange={(e) => setSig({ mutates: e.target.value })}>
                <option value="">no</option>
                {t.signature.params.filter((p) => p.name).map((p) => (
                  <option key={p.name} value={p.name}>
                    {p.name}
                  </option>
                ))}
              </select>
            </Field>
            {!usesCodeTests && (
              <Field label="Compare results" hint="Unordered: the answer may come in any order">
                <select className="search" value={t.signature.compare ?? ''} onChange={(e) => setSig({ compare: (e.target.value || undefined) as Signature['compare'] })}>
                  <option value="">exactly</option>
                  <option value="unordered">unordered</option>
                </select>
              </Field>
            )}
          </div>
        </fieldset>
      </div>

      {save.isError && <p role="alert" className="text-sm text-[var(--pink)]">{save.error.message}</p>}
      {testError && tab !== 'Test' && (
        <div className="flex items-center gap-2 text-sm text-[var(--pink)]">
          <span>{testError}</span>
          <button
            type="button"
            className="btn-ghost"
            onClick={() => {
              setTab('Test')
              document.getElementById(`${tabsId}-Test-tab`)?.focus()
            }}
          >
            Open Test tab
          </button>
        </div>
      )}
      <div className="flex gap-2">
        <button type="submit" className="btn-run" disabled={!canSave}>
          {save.isPending ? 'Saving…' : 'Save task'}
        </button>
        <button type="button" className="btn-ghost" onClick={onCancel}>
          Cancel
        </button>
      </div>
    </form>
  )
}
