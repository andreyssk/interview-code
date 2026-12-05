import type { ApiArticle, ApiTask, Category, Company, Question, Source, QuestionCategory, Quiz, QuestionSubcategory, Section } from './content'
import { slugify } from '../lib/slugify'
import { jsonInit, request } from './http'

export interface AdminUser {
  id: number
  username: string
  role: 'user' | 'admin'
  mustChangePassword: boolean
  createdAt: string
}

const put = <T>(path: string, body: unknown) => request<T>(path, jsonInit('PUT', body))
const del = (path: string) => request<void>(path, { method: 'DELETE' })

// The number is never sent: the server assigns it on create and keeps it on update.
export const saveTask = (task: Omit<ApiTask, 'number'>) => put<void>(`/api/admin/tasks/${task.slug}`, task)
export const createTask = (task: Omit<ApiTask, 'number' | 'slug'>) =>
  request<{ slug: string }>('/api/admin/tasks', jsonInit('POST', { ...task, slug: slugify(task.title) || 'problem' }))
export const deleteTask = (slug: string) => del(`/api/admin/tasks/${slug}`)
export const saveArticle = (article: ApiArticle) => put<void>(`/api/admin/articles/${article.slug}`, article)
export const deleteArticle = (slug: string) => del(`/api/admin/articles/${slug}`)

export const saveSection = (s: Section) => put<Section>(`/api/admin/sections/${s.slug}`, s)
export const deleteSection = (slug: string) => del(`/api/admin/sections/${slug}`)
export const saveCategory = (c: Category) => put<Category>(`/api/admin/categories/${c.slug}`, c)
export const deleteCategory = (slug: string) => del(`/api/admin/categories/${slug}`)
export const saveCompany = (c: Company) => put<Company>(`/api/admin/companies/${c.slug}`, c)
export const createCompanyMutationKey = ['create-company'] as const
export const createCompany = (name: string, slug: string) =>
  request<Company>('/api/admin/companies', jsonInit('POST', { name, slug }))
export const deleteCompany = (slug: string) => del(`/api/admin/companies/${slug}`)
export const saveSource = (s: Pick<Source, 'slug' | 'name' | 'link'>) => put<Source>(`/api/admin/sources/${s.slug}`, s)
export const deleteSource = (slug: string) => del(`/api/admin/sources/${slug}`)
/** The image is sent as the raw request body. */
export const uploadSourceIcon = (slug: string, file: Blob) =>
  request<void>(`/api/admin/sources/${slug}/icon`, { method: 'PUT', headers: { 'Content-Type': file.type || 'application/octet-stream' }, body: file })
export const deleteSourceIcon = (slug: string) => del(`/api/admin/sources/${slug}/icon`)

export const saveQuestionCategory = (c: QuestionCategory) => put<QuestionCategory>(`/api/admin/question-categories/${c.slug}`, c)
export const createQuestionCategoryMutationKey = ['create-question-category'] as const
export const createQuestionCategory = (name: string, slug: string) =>
  request<QuestionCategory>('/api/admin/question-categories', jsonInit('POST', { name, slug }))
export const deleteQuestionCategory = (slug: string) => del(`/api/admin/question-categories/${slug}`)
export const saveQuestionSubcategory = (c: QuestionSubcategory) => put<QuestionSubcategory>(`/api/admin/question-subcategories/${c.slug}`, c)
export const deleteQuestionSubcategory = (slug: string) => del(`/api/admin/question-subcategories/${slug}`)
export type QuestionDraft = Omit<Question, 'id' | 'companies' | 'updatedAt'> & { id?: number }
/** Creates a question (no id yet) or replaces an existing one. */
export const saveQuestion = ({ id, title, category, subcategory, encounters, followUps, answer }: QuestionDraft) => {
  const body = { title, category, subcategory, encounters, followUps: followUps.map((text) => text.trim()).filter(Boolean), answer }
  return id ? put<Question>(`/api/admin/questions/${id}`, body) : request<Question>('/api/admin/questions', jsonInit('POST', body))
}
export const deleteQuestion = (id: number) => del(`/api/admin/questions/${id}`)

export type QuizDraft = Omit<Quiz, 'id' | 'updatedAt'> & { id?: number }
/** Creates a quiz (no id yet) or replaces an existing one. */
export const saveQuiz = ({ id, title, language, stages, companies, sources }: QuizDraft) => {
  const body = { title, language, stages, companies, sources }
  return id ? put<Quiz>(`/api/admin/quizzes/${id}`, body) : request<Quiz>('/api/admin/quizzes', jsonInit('POST', body))
}
export const deleteQuiz = (id: number) => del(`/api/admin/quizzes/${id}`)

export const fetchUsers = () => request<AdminUser[]>('/api/admin/users')
export const resetPassword = (id: number) => request<{ password: string }>(`/api/admin/users/${id}/reset-password`, jsonInit('POST'))
export const fetchSettings = () => request<{ signupEnabled: boolean }>('/api/admin/settings')
export const saveSettings = (v: { signupEnabled: boolean }) => put<{ signupEnabled: boolean }>('/api/admin/settings', v)

export interface LevelSettings {
  costs: number[]
  growthPercent: number
}

export const fetchLevelSettings = () => request<LevelSettings>('/api/admin/level-settings')
export const saveLevelSettings = (settings: LevelSettings) => put<LevelSettings>('/api/admin/level-settings', settings)

export const moveTasksToCategory = (slugs: string[], from: string, to: string) =>
  request<void>('/api/admin/tasks/move-category', jsonInit('POST', { slugs, from, to }))
