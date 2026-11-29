import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { queryKeys } from '@/shared/api/queryKeys'
import { fetchSQLTables, type SQLTable } from '@/shared/api/run'

export function DatabaseTables() {
  const { t } = useTranslation()
  const tables = useQuery({
    queryKey: queryKeys.sqlTables,
    queryFn: ({ signal }) => fetchSQLTables(signal),
  })
  return (
    <section aria-label={t('task.databaseTables')}>
      <div className="mb-4 flex items-center justify-between gap-3">
        <p className="text-sm text-[var(--muted)]">{t('task.databaseTablesHint')}</p>
        <button type="button" className="btn-ghost" disabled={tables.isFetching} onClick={() => void tables.refetch()}>
          {t('task.refreshTables')}
        </button>
      </div>
      {tables.isPending && <p role="status">{t('loading')}</p>}
      {tables.isError && <p className="mb-3 text-[var(--pink)]" role="alert">{t('task.databaseTablesError')}</p>}
      {tables.data?.length === 0 && <p className="text-[var(--muted)]">{t('task.noDatabaseTables')}</p>}
      {tables.data && tables.data.length > 0 && (
        <div className="flex flex-col gap-4">
          {tables.data.map((table) => (
            <TablePreview key={JSON.stringify([table.schema, table.name])} table={table} />
          ))}
        </div>
      )}
    </section>
  )
}

function TablePreview({ table }: { table: SQLTable }) {
  const { t } = useTranslation()
  const { preview, schema, name } = table
  const qualifiedName = `${schema}.${name}`
  return (
    <section>
      <h2 className="mb-1.5 break-all font-mono text-sm font-semibold">{qualifiedName}</h2>
      {preview ? (
        <>
          <div className="box-content max-h-[13.5rem] overflow-auto rounded border border-[var(--border)]" role="region" aria-label={qualifiedName} tabIndex={0}>
            <table aria-label={qualifiedName} className="w-full border-separate border-spacing-0 text-left font-mono text-xs">
              <thead className="sticky top-0 bg-[var(--panel)]">
                <tr>
                  {preview.columns.map((column, i) => (
                    <th key={i} scope="col" className="h-6 whitespace-nowrap border-b border-[var(--border)] px-2">{column}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {preview.rows.map((row, i) => (
                  <tr key={i}>
                    {row.map((value, j) => (
                      <td key={j} className="h-6 border-b border-[var(--border)] px-2">
                        {value === null ? <span className="italic text-[var(--muted)]">NULL</span> : (
                          <span className="block max-w-80 truncate" title={value}>{value}</span>
                        )}
                      </td>
                    ))}
                  </tr>
                ))}
                {preview.rows.length === 0 && !preview.truncated && (
                  <tr><td colSpan={Math.max(1, preview.columns.length)} className="h-6 px-2 italic text-[var(--muted)]">{t('task.emptyTable')}</td></tr>
                )}
              </tbody>
            </table>
          </div>
          {preview.truncated && (
            <p className="mt-1 text-xs text-[var(--muted)]">{t('task.sqlRowsTruncated', { count: preview.rows.length })}</p>
          )}
        </>
      ) : <p className="text-sm text-[var(--pink)]">{t('task.tablePreviewError')}</p>}
    </section>
  )
}
