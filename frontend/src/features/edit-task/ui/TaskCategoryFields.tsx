import { useState } from 'react'
import type { Category, Section } from '@/shared/api/content'
import { Field, Icon } from '@/shared/ui'

const empty = { section: '', category: '' }

export function TaskCategoryFields({ sections, categories, initial, initialSections, onChange }: {
  sections: Section[]
  categories: Category[]
  initial: string[]
  initialSections: string[]
  onChange: (categories: string[], sectionSlugs: string[]) => void
}) {
  const [rows, setRows] = useState(() => {
    const assigned = [
      ...initial.map((slug) => ({ section: categories.find((category) => category.slug === slug)?.section ?? '', category: slug })),
      ...initialSections.map((section) => ({ section, category: '' })),
    ]
    return assigned.length ? assigned : [empty]
  })

  const update = (next: typeof rows) => {
    setRows(next.length ? next : [empty])
    onChange(
      next.map((row) => row.category).filter(Boolean),
      [...new Set(next.filter((row) => row.section && !row.category).map((row) => row.section))],
    )
  }

  return (
    <fieldset className="flex flex-col gap-3" aria-label="Categories">
      {rows.map((row, index) => {
        const options = categories.filter((category) => category.section === row.section)
        const replace = (value: typeof empty) => update(rows.map((item, i) => i === index ? value : item))
        return (
          <div key={index} className="grid items-end gap-3 sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_auto]">
            <Field label="Category">
              <select className="search" value={row.section} onChange={(e) => replace({ section: e.target.value, category: '' })}>
                <option value="">Select category</option>
                {row.section && !sections.some((section) => section.slug === row.section) && (
                  <option value={row.section}>{row.section}</option>
                )}
                {sections.map((section) => <option key={section.slug} value={section.slug}>{section.name}</option>)}
              </select>
            </Field>
            <Field label="Subcategory">
              <select
                className="search"
                value={row.category}
                disabled={!row.section && !row.category}
                onChange={(e) => replace({ ...row, category: e.target.value })}
              >
                <option value="">{row.section ? 'No subcategory' : 'Select subcategory'}</option>
                {row.category && !options.some((category) => category.slug === row.category) && (
                  <option value={row.category}>{row.category}</option>
                )}
                {options.map((category) => (
                  <option
                    key={category.slug}
                    value={category.slug}
                    disabled={category.slug !== row.category && rows.some((item) => item.category === category.slug)}
                  >
                    {category.name}
                  </option>
                ))}
              </select>
            </Field>
            {(rows.length > 1 || row.section || row.category) && (
              <button
                type="button"
                className="icon-btn size-9 self-center justify-self-end"
                aria-label="Remove category"
                title="Remove category"
                onClick={() => update(rows.filter((_, i) => i !== index))}
              >
                <Icon name="close" />
              </button>
            )}
          </div>
        )
      })}
      <div>
        <button type="button" className="btn-ghost" onClick={() => setRows([...rows, empty])}>
          Add category
        </button>
      </div>
    </fieldset>
  )
}
