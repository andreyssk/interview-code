import { useTranslation } from 'react-i18next'

export function QuestionFollowUps({ followUps }: { followUps: string[] }) {
  const { t } = useTranslation()
  if (followUps.length === 0) return null

  return (
    <section className="mt-4 space-y-2 text-sm">
      <h3 className="font-medium">{t('questions.followUps')}</h3>
      <ol className="list-decimal space-y-1.5 pl-5">
        {followUps.map((text, index) => <li key={index} className="whitespace-pre-wrap wrap-anywhere">{text}</li>)}
      </ol>
    </section>
  )
}
