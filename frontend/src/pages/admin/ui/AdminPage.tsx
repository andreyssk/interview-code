import { NavLink, Navigate, Route, Routes } from 'react-router-dom'
import { useAuth } from '@/shared/auth/AuthContext'
import { ADMIN_TABS } from '@/shared/lib/adminTabs'
import { ArticleForm } from './ArticleForm'
import { ArticlesAdmin } from './ArticlesAdmin'
import { TaskFormPage } from './TaskFormPage'
import { TasksAdmin } from './TasksAdmin'
import { QuestionCategoriesAdmin, QuestionsAdmin } from './QuestionsAdmin'
import { QuizForm } from './QuizForm'
import { QuizzesAdmin } from './QuizzesAdmin'
import { CompaniesAdmin, SourcesAdmin, TaxonomyAdmin } from './TaxonomyAdmin'
import { ProgressAdmin } from './ProgressAdmin'
import { UsersAdmin } from './UsersAdmin'

/** Admin panel (admins only): content management and access control. */
export function AdminPage() {
  const { user } = useAuth()
  if (user.role !== 'admin') return <Navigate to="/" replace />

  return (
    <div>
      <nav className="mb-5 flex flex-wrap gap-1 border-b border-[var(--border)] pb-3">
        {ADMIN_TABS.map(([path, label]) => (
          <NavLink key={path} to={`/admin/${path}`} className={({ isActive }) => `navlink ${isActive ? 'navlink-active' : ''}`}>
            {label}
          </NavLink>
        ))}
      </nav>
      <Routes>
        <Route index element={<Navigate to="tasks" replace />} />
        <Route path="tasks" element={<TasksAdmin />} />
        <Route path="tasks/new" element={<TaskFormPage />} />
        <Route path="tasks/edit/:slug" element={<TaskFormPage />} />
        <Route path="articles" element={<ArticlesAdmin />} />
        <Route path="articles/new" element={<ArticleForm />} />
        <Route path="articles/edit/:slug" element={<ArticleForm />} />
        <Route path="questions" element={<QuestionsAdmin />} />
        <Route path="quizzes" element={<QuizzesAdmin />} />
        <Route path="quizzes/new" element={<QuizForm />} />
        <Route path="quizzes/edit/:id" element={<QuizForm />} />
        <Route path="question-categories" element={<QuestionCategoriesAdmin />} />
        <Route path="taxonomy" element={<TaxonomyAdmin />} />
        <Route path="companies" element={<CompaniesAdmin />} />
        <Route path="sources" element={<SourcesAdmin />} />
        <Route path="progress" element={<ProgressAdmin />} />
        <Route path="users" element={<UsersAdmin />} />
        <Route path="*" element={<Navigate to="tasks" replace />} />
      </Routes>
    </div>
  )
}
