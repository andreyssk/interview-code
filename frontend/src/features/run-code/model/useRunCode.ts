import { useMutation, useQueryClient } from '@tanstack/react-query'
import { runGo, runSQL, type RunResult } from '@/shared/api/run'
import { queryKeys } from '@/shared/api/queryKeys'

export type RunStatus = 'idle' | 'running' | 'error' | RunResult['status']

type RunInput =
  | { language?: 'go'; code: string; harness: string; solveTimeMs?: number }
  | ({ language: 'sql' } & ({ code: string } | { prepare: true }))

/** `dryRun`: just run and report; nothing is recorded, so counters and the submissions list stay as they are. */
export function useRunCode(taskSlug: string, { dryRun = false }: { dryRun?: boolean } = {}) {
  const queryClient = useQueryClient()
  const mutation = useMutation({
    mutationFn: (v: RunInput) => v.language === 'sql'
      ? runSQL(taskSlug, 'prepare' in v ? { prepare: true } : { code: v.code })
      : runGo(taskSlug, v.code, v.harness, v.solveTimeMs, dryRun),
    // The backend saved the attempt; refresh the counters and the submissions list.
    onSuccess: (_, v) => {
      if (dryRun || v.language === 'sql') return
      queryClient.invalidateQueries({ queryKey: queryKeys.progress })
      queryClient.invalidateQueries({ queryKey: queryKeys.stats })
      queryClient.invalidateQueries({ queryKey: queryKeys.attempts(taskSlug) })
    },
    onSettled: (_, _error, v) => {
      if (v.language === 'sql') queryClient.invalidateQueries({ queryKey: queryKeys.sqlTables })
    },
  })

  const result = mutation.data
  const status: RunStatus = mutation.isPending ? 'running' : mutation.isError ? 'error' : (result?.status ?? 'idle')

  return { run: mutation.mutate, status, result, isPending: mutation.isPending, isSQL: mutation.variables?.language === 'sql' }
}

export const statusTone: Record<RunStatus, string> = {
  idle: '',
  running: 'text-[var(--cyan)]',
  passed: 'text-[var(--green)]',
  error: 'text-[var(--pink)]',
  timeout: 'text-[var(--pink)]',
  compile: 'text-[var(--pink)]',
  failed: 'text-[var(--pink)]',
}
