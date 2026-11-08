/** Admin panel tabs: route segment under /admin and its label. */
export const ADMIN_TABS = [
  ['tasks', 'Tasks'],
  ['articles', 'Articles'],
  ['questions', 'Questions'],
  ['quizzes', 'Quizzes'],
  ['question-categories', 'Question categories'],
  ['taxonomy', 'Sections & categories'],
  ['companies', 'Companies'],
  ['sources', 'Sources'],
  ['progress', 'Progress'],
  ['users', 'Users & access'],
] as const

/** Breadcrumb trail for an /admin/... path, e.g. ["Admin", "Tasks", "New"]. */
export function adminCrumbs(pathname: string): string[] {
  const [root, tab, action] = pathname.split('/').filter(Boolean)
  if (root !== 'admin') return []
  const label = ADMIN_TABS.find(([path]) => path === tab)?.[1]
  const crumbs = ['Admin']
  if (!label) return crumbs
  crumbs.push(label)
  if (action === 'new') crumbs.push('New')
  else if (action === 'edit') crumbs.push('Edit')
  return crumbs
}
