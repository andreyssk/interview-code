import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useCategories, useSections } from '@/entities/category'
import { moveTasksToCategory } from '@/shared/api/admin'
import { queryKeys } from '@/shared/api/queryKeys'
import { Modal } from '@/shared/ui'

export function MoveTasksDialog({ from, slugs, onClose, onMoved }: {
  from: string
  slugs: string[]
  onClose: () => void
  onMoved: () => void
}) {
  const { t } = useTranslation()
  const categories = useCategories()
  const sections = useSections()
  const queryClient = useQueryClient()
  const [to, setTo] = useState('')
  const move = useMutation({
    mutationFn: () => moveTasksToCategory(slugs, from, to),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: queryKeys.content })
      onMoved()
    },
  })

  return (
    <Modal open form title={t('problems.bulk.changeCategory')} onClose={() => { if (!move.isPending) onClose() }}>
      <form className="flex flex-col gap-4" onSubmit={(event) => {
        event.preventDefault()
        move.mutate()
      }}>
        <p>{t('problems.bulk.moveDescription', { count: slugs.length })}</p>
        <label className="flex flex-col gap-1">
          {t('problems.bulk.destination')}
          <select className="search" value={to} onChange={(event) => setTo(event.target.value)} required disabled={move.isPending}>
            <option value="">{t('problems.bulk.chooseCategory')}</option>
            {sections.map((section) => (
              <optgroup key={section.slug} label={section.name}>
                {categories.filter((category) => category.section === section.slug && category.slug !== from).map((category) => (
                  <option key={category.slug} value={category.slug}>{category.name}</option>
                ))}
              </optgroup>
            ))}
          </select>
        </label>
        {move.isError && <p role="alert" className="text-[var(--pink)]">{move.error.message}</p>}
        <div className="modal-actions">
          <button type="button" className="btn-ghost" onClick={onClose} disabled={move.isPending}>{t('dialog.cancel')}</button>
          <button className="btn-run" disabled={!to || move.isPending}>{t('problems.bulk.move')}</button>
        </div>
      </form>
    </Modal>
  )
}
