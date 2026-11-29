import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router-dom'
import { useQuizzes } from '@/entities/quiz'
import { useAuth } from '@/shared/auth/AuthContext'
import { PlayButton } from '@/features/study-session'
import { useCompanies } from '@/entities/task'
import { compareByLastUpdated } from '@/shared/lib/compareByLastUpdated'
import { Icon } from '@/shared/ui'
import { QuizCard } from './QuizCard'

/** All quizzes in one list, with search, a company filter, and optional sorting. */
export function QuizzesPage() {
  const { t } = useTranslation()
  const { user } = useAuth()
  const quizzes = useQuizzes()
  const companies = useCompanies()
  const [params, setParams] = useSearchParams()
  const q = params.get('q') ?? ''
  const company = params.get('company') ?? ''
  const sort = params.get('sort') === 'updated-desc' ? 'updated-desc' : ''

  const set = (key: string, value: string) => {
    const next = new URLSearchParams(params)
    if (value) next.set(key, value)
    else next.delete(key)
    setParams(next, { replace: true })
  }

  const nameOf = (slug: string) => companies.find((c) => c.slug === slug)?.name ?? slug
  const needle = q.trim().toLowerCase()
  const visible = quizzes.filter(
    (x) =>
      (!company || x.companies.includes(company)) &&
      (!needle || [x.title, ...x.stages.map((s) => s.code), ...x.companies.map(nameOf)].some((s) => s.toLowerCase().includes(needle))),
  )
  if (sort) visible.sort(compareByLastUpdated)
  const usedCompanies = companies.filter((c) => quizzes.some((x) => x.companies.includes(c.slug)))

  return (
    <div>
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <h1 className="neon-title text-3xl font-bold">{t('quizzes.title')}</h1>
        <div className="flex items-center gap-2">
          {user.role === 'admin' && (
            <span className="tip tip-left" data-tip={t('quizzes.add')}>
              <Link to="/admin/quizzes/new" state={{ from: sort ? `/quizzes?sort=${sort}` : '/quizzes' }} className="icon-btn" aria-label={t('quizzes.add')}>
                <Icon name="plus" />
              </Link>
            </span>
          )}
          <PlayButton kind="quiz" />
        </div>
      </div>
      <div className="with-sidebar with-sidebar-end">
        <div>
          <div className="mb-4 flex flex-wrap items-end gap-3">
            <input className="search min-w-48 flex-1" placeholder={t('quizzes.searchPlaceholder')} value={q} onChange={(e) => set('q', e.target.value)} />
            <label className="field">
              <span>{t('filters.sort')}</span>
              <select className="search" value={sort} onChange={(e) => set('sort', e.target.value)}>
                <option value="">{t('quizzes.defaultSort')}</option>
                <option value="updated-desc">{t('filters.lastUpdated')}</option>
              </select>
            </label>
          </div>
          {visible.length === 0 ? (
            <div className="panel p-6 text-[var(--muted)]">{t('quizzes.none')}</div>
          ) : (
            <ul className="flex flex-col gap-1.5">
              {visible.map((x) => (
                <li key={x.id}>
                  <QuizCard quiz={x} />
                </li>
              ))}
            </ul>
          )}
        </div>
        <aside className="sidebar panel">
          <h2>{t('filters.title')}</h2>
          <h3 className="mb-2 text-xs uppercase tracking-wider text-[var(--muted)]">{t('filters.company')}</h3>
          <div className="flex flex-wrap gap-1.5">
            {usedCompanies.map((c) => (
              <button key={c.slug} className={`chip ${company === c.slug ? 'chip-active' : ''}`} onClick={() => set('company', company === c.slug ? '' : c.slug)}>
                {c.name}
              </button>
            ))}
            {usedCompanies.length === 0 && <span className="text-sm text-[var(--muted)]">—</span>}
          </div>
          {(q || company) && (
            <button className="btn-ghost mt-4 w-full" onClick={() => setParams(sort ? { sort } : {}, { replace: true })}>
              {t('filters.reset')}
            </button>
          )}
        </aside>
      </div>
    </div>
  )
}
