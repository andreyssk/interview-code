import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { allSlug, useCategories, useSections } from '@/entities/category'
import { TaskFilters, TaskSearch, useTaskFilters } from '@/features/filter-tasks'
import { TaskBrowser } from '@/widgets/task-browser'

function FilterPills({ label, options, selected, onSelect }: {
  label: string
  options: { value: string; label: string }[]
  selected: string
  onSelect: (value: string) => void
}) {
  return (
    <div role="group" aria-label={label} className="flex flex-wrap gap-1.5">
      {options.map(({ value, label }) => (
        <button
          key={value}
          type="button"
          className={`chip ${selected === value ? 'chip-active' : ''}`}
          aria-pressed={selected === value}
          onClick={() => onSelect(value)}
        >
          {label}
        </button>
      ))}
    </div>
  )
}

/** Default problems screen: every problem with filters; categories are one link away. */
export function ProblemsPage({ allRoute = false }: { allRoute?: boolean }) {
  const { t } = useTranslation()
  const sections = useSections()
  const categories = useCategories()
  const { category, setCategory } = useTaskFilters()
  const subcategory = categories.find((item) => item.slug === category)
  const section = sections.find((item) => allSlug(item) === category || item.slug === subcategory?.section)
  const selectedSection = section ? allSlug(section) : ''
  const selected = section ? subcategory?.slug ?? selectedSection : ''
  const options = [
    { value: '', label: t('problems.allProblems') },
    ...sections.map((section) => ({ value: allSlug(section), label: section.name })),
  ]
  const subcategories = section ? categories.filter((item) => item.section === section.slug) : []

  return (
    <div>
      <Link to="/problems/categories" className="mb-3 inline-block text-sm text-[var(--muted)] hover:text-[var(--cyan)]">
        {t(allRoute ? 'problems.allCategories' : 'problems.byCategory')}
      </Link>
      <div className="mb-4 space-y-2">
        <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
          <h1 className="neon-title text-3xl font-bold">{t(allRoute ? 'problems.allProblems' : 'problems.title')}</h1>
          <FilterPills label={t('problems.categories')} options={options} selected={selectedSection} onSelect={setCategory} />
        </div>
        {section && subcategories.length > 0 && (
          <FilterPills
            label={section.name}
            options={[
              { value: selectedSection, label: t('problems.allOf', { name: section.name }) },
              ...subcategories.map((item) => ({ value: item.slug, label: item.name })),
            ]}
            selected={selected}
            onSelect={setCategory}
          />
        )}
      </div>
      <div className="with-sidebar with-sidebar-end">
        <div>
          <TaskSearch />
          <TaskBrowser key={selected} category={selected || 'all'} />
        </div>
        <aside className="sidebar panel">
          <h2>{t('filters.title')}</h2>
          <TaskFilters />
        </aside>
      </div>
    </div>
  )
}
