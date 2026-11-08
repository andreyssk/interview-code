import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router-dom'
import { useSections } from '@/entities/category'
import { useAuth } from '@/shared/auth/AuthContext'
import { GlobalSearchForm } from '@/features/filter-tasks'
import { CategoryGrid } from '@/widgets/category-grid'
import { StatsSidebar } from '@/widgets/stats-sidebar'

export function ProblemCategoriesPage() {
  const { t } = useTranslation()
  const { domain } = useParams()
  const { user } = useAuth()
  const sections = useSections()
  const section = sections.find((s) => s.slug === domain)
  return (
    <div>
      <Link to={domain ? '/problems/categories' : '/problems'} className="mb-3 inline-block text-sm text-[var(--muted)] hover:text-[var(--cyan)]">
        {t(domain ? 'problems.backToCategories' : 'problems.backToAll')}
      </Link>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <h1 className="neon-title text-3xl font-bold">{section?.name ?? t('problems.categories')}</h1>
        {user.role === 'admin' && (
          <Link to="/admin/taxonomy" className="btn-ghost">
            {t('problems.manageCategories')}
          </Link>
        )}
      </div>
      <div className="with-sidebar with-sidebar-end">
        <div>
          <GlobalSearchForm />
          {domain && !section ? (
            <p>{t('problems.domainNotFound')}</p>
          ) : (
            <CategoryGrid domain={domain} />
          )}
        </div>
        <StatsSidebar />
      </div>
    </div>
  )
}
