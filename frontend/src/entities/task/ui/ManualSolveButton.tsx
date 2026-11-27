import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { recordManualSolve, type Attempt } from '@/shared/api/attempts'
import { queryKeys } from '@/shared/api/queryKeys'

export function ManualSolveButton({ taskSlug, language, className }: {
  taskSlug: string
  language: Attempt['language']
  className: string
}) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const solve = useMutation({
    mutationFn: () => recordManualSolve(taskSlug, language),
    onSuccess: () => Promise.all([
      queryClient.invalidateQueries({ queryKey: queryKeys.stats }),
      queryClient.invalidateQueries({ queryKey: queryKeys.attempts(taskSlug) }),
    ]),
  })

  return (
    <button type="button" className={className} disabled={solve.isPending} title={t('task.manualSolveHint')} onClick={() => solve.mutate()}>
      {solve.isPending ? t('task.manualSolving') : solve.isError ? t('task.manualSolveFailed') : t('task.manualSolve')}
    </button>
  )
}
