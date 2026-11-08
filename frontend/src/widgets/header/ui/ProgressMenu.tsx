import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { fetchProgress, topics } from '@/shared/api/progress'
import { queryKeys } from '@/shared/api/queryKeys'

export function ProgressMenu() {
  const { t, i18n } = useTranslation()
  const { data } = useQuery({ queryKey: queryKeys.progress, queryFn: fetchProgress, refetchInterval: 60_000 })
  if (!data) return null

  const format = new Intl.NumberFormat(i18n.language)
  return (
    <details className="relative">
      <summary className="navlink cursor-pointer whitespace-nowrap">
        {t('progress.streak', { count: data.streak })}
      </summary>
      <div className="panel absolute right-0 z-20 mt-2 w-64 p-4 shadow-lg">
        <h2 className="mb-2 font-semibold">{t('progress.title')}</h2>
        <ul className="flex flex-col gap-2">
          {topics.map((topic) => {
            const xp = data.topicXp[topic]
            const level = data.levels[topic]
            return (
              <li key={topic} className="flex justify-between gap-2 text-sm">
                <span>{t(`progress.topics.${topic}`)}</span>
                <span>{t('progress.levelXp', { level, xp: format.format(xp) })}</span>
              </li>
            )
          })}
        </ul>
        <p className="mt-3 text-xs text-[var(--muted)]">{t('progress.levelRule')}</p>
      </div>
    </details>
  )
}
