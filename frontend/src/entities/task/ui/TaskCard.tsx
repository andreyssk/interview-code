import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import type { TaskDef } from '../model/types'
import { ManualSolveButton } from './ManualSolveButton'
import { DifficultyTag } from './tags'
import { TagStack } from './TagStack'

interface Props {
  task: TaskDef
  solveCount: number
  actions?: ReactNode
}

/**
 * One compact line: title on the left, difficulty / solved and the company and source stacks on the right.
 * The title link spans the row, with the stacks and solve button above it.
 */
export function TaskCard({ task, solveCount, actions }: Props) {
  const { t } = useTranslation()
  return (
    <div className={`task-row panel relative flex flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2 transition hover-glow${solveCount > 0 ? ' task-row-solved' : ''}`}>
      <span className="w-10 shrink-0 text-sm tabular-nums text-[var(--muted)]">#{task.number}</span>
      <Link to={`/tasks/${task.slug}`} className="min-w-0 flex-1 basis-60 truncate font-medium after:absolute after:inset-0 after:content-['']">
        {task.title}
      </Link>
      <div className="flex flex-wrap items-center gap-1.5">
        <DifficultyTag difficulty={task.difficulty} />
        <span aria-live="polite" className={solveCount > 0 ? undefined : 'sr-only'}>
          {solveCount > 0 && (
            <span className="task-row-solve-count" title={t('task.statsSolved', { count: solveCount })}>
              <span aria-hidden="true">{solveCount}</span>
              <span className="sr-only">{t('task.statsSolved', { count: solveCount })}</span>
            </span>
          )}
        </span>
        <TagStack kind="company" slugs={task.companies} />
        <TagStack kind="source" slugs={task.sources} />
        {!task.hasTests && <ManualSolveButton taskSlug={task.slug} language="go" className="btn-ghost relative z-10" />}
        {actions && <div className="relative z-10">{actions}</div>}
      </div>
    </div>
  )
}
