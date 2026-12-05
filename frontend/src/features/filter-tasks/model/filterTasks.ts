import { matchesTaskCategory } from '@/entities/category'
import type { TaskDef } from '@/entities/task'

interface Filters {
  /** Category slugs the list is limited to; undefined = every task */
  slugs?: string[]
  sectionSlug?: string
  q: string
  difficulty?: string
  /** A task matches when it has any of these companies / sources */
  company?: string[]
  source?: string[]
  status?: 'solved' | 'unsolved' | ''
  isSolved?: (slug: string) => boolean
  /** Strings the query is matched against (title, company, difficulty and category names) */
  searchText: (task: TaskDef) => string[]
}

export function filterTasks(tasks: TaskDef[], { slugs, sectionSlug, q, difficulty, company, source, status, isSolved, searchText }: Filters): TaskDef[] {
  const needle = q.trim().toLowerCase()
  return tasks.filter((t) => {
    if (slugs && !matchesTaskCategory(t, slugs, sectionSlug)) return false
    if (difficulty && t.difficulty !== difficulty) return false
    if (company?.length && !company.some((c) => t.companies.includes(c))) return false
    if (source?.length && !source.some((s) => t.sources.includes(s))) return false
    if (status && isSolved && isSolved(t.slug) !== (status === 'solved')) return false
    if (!needle) return true
    return searchText(t).some((s) => s.toLowerCase().includes(needle))
  })
}
