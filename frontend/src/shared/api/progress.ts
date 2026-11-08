import { useMutation, useQueryClient } from '@tanstack/react-query'
import { jsonInit, request } from './http'
import { queryKeys } from './queryKeys'

export const topics = ['go', 'sql', 'java', 'other'] as const

interface Progress {
  topicXp: Record<(typeof topics)[number], number>
  levels: Record<(typeof topics)[number], number>
  streak: number
}

export const fetchProgress = () => request<Progress>('/api/progress')

export function useCompletePractice(kind: 'quiz' | 'skill', id: number, onComplete?: () => void) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (correct: boolean) => request<void>(`/api/progress/${kind}/${id}`, jsonInit('PUT', { correct })),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: queryKeys.progress })
      onComplete?.()
    },
  })
}
