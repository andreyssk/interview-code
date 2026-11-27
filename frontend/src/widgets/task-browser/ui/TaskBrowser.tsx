import { useLayoutEffect, useRef, useState } from 'react'
import { useVirtualizer } from '@tanstack/react-virtual'
import { useTranslation } from 'react-i18next'
import { useCategories, useCategoriesForSlug } from '@/entities/category'
import { TaskCard, taskSearchText, useCompanies, useTasks, useTaskStats } from '@/entities/task'
import { filterTasks, useTaskFilters } from '@/features/filter-tasks'
import { useAuth } from '@/shared/auth/AuthContext'
import { MoveTasksDialog } from './MoveTasksDialog'

/** Task list for one category slug, a section's "all" slug, or 'all', narrowed by the sidebar filters in the URL. */
export function TaskBrowser({ category }: { category: string }) {
  const { t } = useTranslation()
  const { q, difficulty, company, source, status } = useTaskFilters()
  const { isSolved, counts } = useTaskStats()
  const tasks = useTasks()
  const companies = useCompanies()
  const categories = useCategories()
  const scope = useCategoriesForSlug(category)
  const { user } = useAuth()
  const canMove = user.role === 'admin' && !!scope && !scope.section
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [moving, setMoving] = useState<string[] | null>(null)

  const nameOf = <T extends { slug: string; name: string }>(list: T[]) => (slug: string) => list.find((x) => x.slug === slug)?.name ?? slug
  const total = category === 'all' ? tasks.length : tasks.filter((x) => x.categories.some((c) => scope?.slugs.includes(c))).length
  const visible = filterTasks(tasks, {
    slugs: category === 'all' ? undefined : (scope?.slugs ?? []),
    q,
    difficulty,
    company,
    source,
    status,
    isSolved,
    searchText: (task) =>
      taskSearchText(task, { company: nameOf(companies), category: nameOf(categories), difficulty: t(`difficulty.${task.difficulty}`) }),
  })

  const selectedVisible = visible.filter((task) => selected.has(task.slug)).map((task) => task.slug)
  const allSelected = visible.length > 0 && selectedVisible.length === visible.length

  const listRef = useRef<HTMLUListElement>(null)
  const [scrollMargin, setScrollMargin] = useState(0)
  useLayoutEffect(() => {
    const list = listRef.current
    const scroller = list?.closest<HTMLElement>('.main')
    if (!list || !scroller) return
    const measure = () => setScrollMargin(list.getBoundingClientRect().top - scroller.getBoundingClientRect().top + scroller.scrollTop)
    measure()
    const toolbar = list.previousElementSibling
    if (!toolbar) return
    const observer = new ResizeObserver(measure)
    observer.observe(toolbar)
    return () => observer.disconnect()
  }, [visible.length === 0])
  const virtualizer = useVirtualizer({
    count: visible.length,
    getScrollElement: () => listRef.current?.closest<HTMLElement>('.main') ?? null,
    estimateSize: () => 46,
    overscan: 10,
    gap: 6,
    scrollMargin,
    getItemKey: (i) => visible[i].slug,
  })

  return (
    <>
      {visible.length === 0 ? <div className="panel p-6 text-[var(--muted)]">{t('problems.none')}</div> : (
        <>
          <div className="mb-2 flex flex-wrap items-center gap-3 text-sm text-[var(--muted)]">
            {canMove && (
              <>
                <label className="flex cursor-pointer items-center gap-2">
                  <input
                    type="checkbox"
                    className="accent-[var(--cyan)]"
                    checked={allSelected}
                    ref={(input) => { if (input) input.indeterminate = !allSelected && selectedVisible.length > 0 }}
                    onChange={(event) => setSelected(event.target.checked ? new Set(visible.map((task) => task.slug)) : new Set())}
                  />
                  {t('problems.bulk.selectAll')}
                </label>
                <button className="btn-ghost" disabled={selectedVisible.length === 0} onClick={() => setMoving(selectedVisible)}>
                  {t('problems.bulk.changeCategory')} ({selectedVisible.length})
                </button>
              </>
            )}
            <span>{t('problems.shown', { shown: visible.length, total })}</span>
          </div>
          <ul ref={listRef} className="relative" style={{ height: virtualizer.getTotalSize() }}>
            {virtualizer.getVirtualItems().map((row) => {
              const task = visible[row.index]
              return (
                <li
                  key={row.key}
                  data-index={row.index}
                  ref={virtualizer.measureElement}
                  className="absolute left-0 top-0 flex w-full items-center gap-2"
                  style={{ transform: `translateY(${row.start - virtualizer.options.scrollMargin}px)` }}
                >
                  {canMove && (
                    <input
                      type="checkbox"
                      className="ml-1 shrink-0 accent-[var(--cyan)]"
                      aria-label={t('problems.bulk.selectTask', { title: task.title })}
                      checked={selected.has(task.slug)}
                      onChange={(event) => {
                        const checked = event.target.checked
                        setSelected((current) => {
                          const next = new Set(current)
                          if (checked) next.add(task.slug)
                          else next.delete(task.slug)
                          return next
                        })
                      }}
                    />
                  )}
                  <div className="min-w-0 flex-1"><TaskCard task={task} solveCount={counts(task.slug).passed} /></div>
                </li>
              )
            })}
          </ul>
        </>
      )}
      {moving && (
        <MoveTasksDialog from={category} slugs={moving} onClose={() => setMoving(null)} onMoved={() => {
          setSelected(new Set())
          setMoving(null)
        }} />
      )}
    </>
  )
}
