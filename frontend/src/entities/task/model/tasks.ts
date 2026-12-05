import { useMemo } from 'react'
import { useContent } from '@/shared/content/ContentContext'
import { buildHarness } from '../lib/buildHarness'
import { buildJavaTemplate, buildTemplate } from '../lib/buildTemplate'
import { isSQLTask, normalizeSignature } from '@/shared/api/content'
import type { TaskDef } from './types'

/** All tasks, ordered by number, with the starter code and test harness generated from signature + tests. */
export function useTasks(): TaskDef[] {
  const { tasks, categories, defaultTimeLimitSec } = useContent()
  return useMemo(
    () =>
      tasks.map((t) => {
        const signature = normalizeSignature(t.signature)
        const isSQL = isSQLTask(t, categories)
        const hasTests = t.testCode != null || t.tests.length > 0
        return {
          ...t,
          signature,
          hasTests,
          timeLimitSec: t.timeLimitSec ?? defaultTimeLimitSec,
          leetcodeUrl: t.leetcodeUrl ?? undefined,
          solutionNotes: t.solutionNotes ?? [],
          commonMistakes: t.commonMistakes ?? [],
          solution: t.solution ?? undefined,
          complexity: t.complexity ?? undefined,
          template: (!isSQL && t.template) || buildTemplate(signature, !hasTests),
          javaTemplate: buildJavaTemplate(signature),
          isSQL,
          sqlTemplate: isSQL ? t.template ?? '' : '',
          // Nothing to run without tests (or without a function to call).
          harness: t.testCode == null && signature.name && t.tests.length > 0 ? buildHarness(signature, t.tests) : '',
        }
      }),
    [tasks, categories, defaultTimeLimitSec],
  )
}

export function useTask(slug: string | undefined): TaskDef | undefined {
  return useTasks().find((t) => t.slug === slug)
}
