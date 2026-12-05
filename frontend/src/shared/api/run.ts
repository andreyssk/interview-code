import { jsonInit, request } from './http'

export interface SQLResult {
  columns: string[]
  rows: (string | null)[][]
  truncated: boolean
}

export interface RunResult {
  attemptId?: number
  status: 'passed' | 'failed' | 'compile' | 'timeout'
  ok: boolean
  stage: 'build' | 'run'
  output: string
  sql?: SQLResult
  exitCode: number
  timedOut: boolean
  durationMs: number
  /** The run limit that applied, in seconds */
  timeLimitSec?: number
}

/** Runs the solution; the backend records the attempt under `taskSlug` (and `solveTimeMs` if it passes). */
/** `dryRun`: run and show the output without recording an attempt (the editor's Run; Submit records). */
/** `timeLimitSec` is only honored for admins running without a task (verifying a solution in the task form). */
export const runGo = (taskSlug: string, code: string, harness: string, solveTimeMs?: number, dryRun?: boolean, timeLimitSec?: number, testCode?: string) =>
  request<RunResult>('/api/run', jsonInit('POST', { taskSlug, code, harness, solveTimeMs, dryRun, timeLimitSec, testCode }))

export const runSQL = (taskSlug: string, input: { code: string } | { prepare: true }) =>
  request<RunResult>('/api/run/sql', jsonInit('POST', { taskSlug, ...input }))

export interface SQLTable {
  schema: string
  name: string
  preview: SQLResult | null
}

export const fetchSQLTables = (signal?: AbortSignal) => request<SQLTable[]>('/api/sql/tables', { signal })

/** Stores code as a "saved" submission without running it. */
export const saveSolution = (taskSlug: string, code: string, language: string) =>
  request<{ id: number }>(`/api/tasks/${encodeURIComponent(taskSlug)}/saved`, jsonInit('POST', { code, language }))
