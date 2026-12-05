import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { CategoryTile, allSlug, matchesTaskCategory, useCategories, useSections } from '@/entities/category'
import { useTasks, useTaskStats } from '@/entities/task'

export function CategoryGrid({ domain }: { domain?: string }) {
  const { t } = useTranslation()
  const { solvedCount } = useTaskStats()
  const tasks = useTasks()
  const sections = useSections().filter((section) => !domain || section.slug === domain)
  const categories = useCategories()

  const meta = (slugs: string[], sectionSlug?: string) => {
    const list = tasks.filter((task) => matchesTaskCategory(task, slugs, sectionSlug))
    const done = solvedCount(list.map((x) => x.slug))
    return `${t('counts.task', { count: list.length })} · ${t('counts.solved', { count: done })}`
  }

  return (
    <div className="flex flex-col gap-8">
      {sections.map((s) => {
        const cats = categories.filter((c) => c.section === s.slug)

        return (
          <section key={s.slug}>
            {!domain && (
              <h2 className="mb-3 text-xl font-semibold">
                <Link className="hover:text-[var(--cyan)]" to={`/problems/categories/${s.slug}`}>
                  {s.name} →
                </Link>
              </h2>
            )}
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <CategoryTile
                to={`/problems/${allSlug(s)}`}
                glyph="☰"
                color="var(--text)"
                title={t('problems.allProblems')}
                meta={meta(cats.map((c) => c.slug), s.slug)}
              />
              {cats.map((c) => (
                <CategoryTile
                  key={c.slug}
                  to={`/problems/${c.slug}`}
                  glyph={c.glyph}
                  color={c.color}
                  title={c.name}
                  meta={meta([c.slug])}
                />
                ))}
            </div>
          </section>
        )
      })}
    </div>
  )
}
