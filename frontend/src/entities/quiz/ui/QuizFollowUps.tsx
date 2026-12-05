import { useTranslation } from 'react-i18next'
import type { QuizFollowUp } from '@/shared/api/content'

export function QuizFollowUps({ items }: { items?: QuizFollowUp[] }) {
  const { t } = useTranslation()
  if (!items?.length) return null

  return (
    <section className="flex flex-col gap-2 border-t border-[var(--border)] pt-3">
      <h4 className="text-sm font-semibold">{t('quizzes.followUps')}</h4>
      {items.map(({ question, answer }, i) => (
        <details key={i} className="rounded-lg border border-[var(--border)] px-3 py-2 text-sm">
          <summary className="cursor-pointer whitespace-pre-wrap wrap-break-word">{question}</summary>
          <p className="mt-2 whitespace-pre-wrap wrap-break-word text-[var(--muted)]">{answer}</p>
        </details>
      ))}
    </section>
  )
}
