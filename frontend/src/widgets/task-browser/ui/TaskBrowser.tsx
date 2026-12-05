import { useCallback, useLayoutEffect, useRef, useState } from 'react'
import { useVirtualizer } from '@tanstack/react-virtual'
import { useTranslation } from 'react-i18next'
import { useCategories, useCategoriesForSlug, useSections } from '@/entities/category'
import { TaskCard, taskSearchText, useCompanies, useTasks, useTaskStats } from '@/entities/task'
import { EditTaskButton } from '@/features/edit-task'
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
  const sections = useSections()
  const scope = useCategoriesForSlug(category)
  const { user } = useAuth()
  const canMove = user.role === 'admin' && !!scope && !scope.section
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [moving, setMoving] = useState<string[] | null>(null)

  const nameOf = <T extends { slug: string; name: string }>(list: T[]) => (slug: string) => list.find((x) => x.slug === slug)?.name ?? slug
  const visible = filterTasks(tasks, {
    slugs: category === 'all' ? undefined : (scope?.slugs ?? []),
    sectionSlug: scope?.section?.slug,
    q,
    difficulty,
    company,
    source,
    status,
    isSolved,
    searchText: (task) =>
      taskSearchText(task, {
        company: nameOf(companies),
        category: nameOf(categories),
        section: nameOf(sections),
        difficulty: t(`difficulty.${task.difficulty}`),
      }),
  })

  const selectedVisible = visible.filter((task) => selected.has(task.slug)).map((task) => task.slug)
  const hasResults = visible.length > 0
  const allSelected = hasResults && selectedVisible.length === visible.length

  const listRef = useRef<HTMLUListElement>(null)
  const counterRef = useRef<HTMLDivElement>(null)
  const [scrollMargin, setScrollMargin] = useState(0)
  const [range, setRange] = useState<{ first: number; last: number } | null>(null)
  const updateRange = useCallback(() => {
    const list = listRef.current
    const scroller = list?.closest<HTMLElement>('.main')
    if (!list || !scroller) {
      setRange(null)
      return
    }

    // The virtualizer also renders overscan rows. Count only rows that intersect
    // the scroll viewport below the sticky counter.
    const viewportTop = scroller.getBoundingClientRect().top + scroller.clientTop
    const top = Math.max(viewportTop, counterRef.current?.getBoundingClientRect().bottom ?? viewportTop)
    const bottom = viewportTop + scroller.clientHeight
    let first = 0
    let last = 0
    for (const row of list.children) {
      const bounds = row.getBoundingClientRect()
      if (bounds.bottom <= top || bounds.top >= bottom) continue
      const position = Number((row as HTMLElement).dataset.index) + 1
      if (first === 0) first = position
      last = position
    }
    setRange((current) => {
      if (first === 0) return null
      return current?.first === first && current.last === last ? current : { first, last }
    })
  }, [])

  useLayoutEffect(() => {
    const list = listRef.current
    const scroller = list?.closest<HTMLElement>('.main')
    const counter = counterRef.current
    if (!list || !scroller || !counter) return
    const measure = () => {
      setScrollMargin(list.getBoundingClientRect().top - scroller.getBoundingClientRect().top - scroller.clientTop + scroller.scrollTop)
      updateRange()
    }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(counter)
    observer.observe(scroller)
    observer.observe(list)
    if (counter.previousElementSibling) observer.observe(counter.previousElementSibling)
    let frame = 0
    const onScroll = () => {
      if (frame) return
      frame = requestAnimationFrame(() => {
        frame = 0
        updateRange()
      })
    }
    scroller.addEventListener('scroll', onScroll, { passive: true })
    return () => {
      observer.disconnect()
      scroller.removeEventListener('scroll', onScroll)
      cancelAnimationFrame(frame)
    }
  }, [hasResults, updateRange])
  const virtualizer = useVirtualizer({
    count: visible.length,
    getScrollElement: () => listRef.current?.closest<HTMLElement>('.main') ?? null,
    estimateSize: () => 46,
    overscan: 10,
    gap: 6,
    scrollMargin,
    getItemKey: (i) => visible[i].slug,
  })
  const rows = virtualizer.getVirtualItems()
  useLayoutEffect(updateRange, [rows, scrollMargin, updateRange])

  return (
    <>
      {canMove && hasResults && (
        <div className="mb-2 flex flex-wrap items-center gap-3 text-sm text-[var(--muted)]">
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
        </div>
      )}
      <div ref={counterRef} className="sticky top-0 z-[1] mb-2 flex flex-wrap items-center gap-x-3 gap-y-1 rounded-lg bg-[var(--modal-bg)] px-3 py-2 text-sm text-[var(--muted)] tabular-nums">
        {range && hasResults && <span>{t('problems.visibleRange', range)}</span>}
        <span className="ml-auto font-medium text-[var(--text)]" role="status">
          {t('problems.resultCount', { count: visible.length })}
        </span>
      </div>
      {!hasResults ? <div className="panel p-6 text-[var(--muted)]">{t('problems.none')}</div> : (
        <ul ref={listRef} className="relative" style={{ height: virtualizer.getTotalSize() }}>
          {rows.map((row) => {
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
                <div className="min-w-0 flex-1">
                  <TaskCard
                    task={task}
                    solveCount={counts(task.slug).passed}
                    actions={user.role === 'admin' && <EditTaskButton slug={task.slug} title={task.title} iconOnly />}
                  />
                </div>
              </li>
            )
          })}
        </ul>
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
