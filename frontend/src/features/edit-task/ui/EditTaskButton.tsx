import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Icon, Modal } from '@/shared/ui'
import { TaskForm } from './TaskForm'

/** Opens the task editor drawer from a problem list or task page. */
export function EditTaskButton({ slug, title, iconOnly = false }: { slug: string; title: string; iconOnly?: boolean }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const close = () => setOpen(false)
  const label = t('task.editTitle', { title })
  return (
    <>
      <button
        type="button"
        className={iconOnly ? 'icon-btn' : 'btn-ghost'}
        aria-label={label}
        title={iconOnly ? label : undefined}
        aria-haspopup="dialog"
        onClick={() => setOpen(true)}
      >
        {iconOnly ? <Icon name="edit" /> : <><span aria-hidden="true">✎</span> {t('task.edit')}</>}
      </button>
      <Modal open={open} drawer title={label} onClose={close}>
        {/* Mounted only while open, so every opening starts from the saved task. */}
        {open && <TaskForm slug={slug} compact onDone={close} onCancel={close} />}
      </Modal>
    </>
  )
}
