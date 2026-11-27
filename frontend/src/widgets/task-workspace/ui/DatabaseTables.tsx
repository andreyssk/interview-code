import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { queryKeys } from '@/shared/api/queryKeys'
import { fetchSQLTables, type SQLTable } from '@/shared/api/run'

const isSystemTable = ({ schema }: SQLTable) => schema.startsWith('pg_') || schema === 'information_schema'

export function DatabaseTables() {
  const { t } = useTranslation()
  const tables = useQuery({
    queryKey: queryKeys.sqlTables,
    queryFn: ({ signal }) => fetchSQLTables(signal),
  })
  const practiceTables = tables.data?.filter((table) => !isSystemTable(table)) ?? []
  const systemTables = tables.data?.filter(isSystemTable) ?? []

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
      {tables.data && (
        <>
          {practiceTables.length > 0 ? (
            <TableList tables={practiceTables} />
          ) : (
            <p className="text-[var(--muted)]">{t('task.noDatabaseTables')}</p>
          )}
          {systemTables.length > 0 && (
            <details className="mt-4">
              <summary className="mb-2 cursor-pointer">{t('task.systemTables', { count: systemTables.length })}</summary>
              <TableList tables={systemTables} />
            </details>
          )}
        </>
      )}
    </section>
  )
}

function TableList({ tables }: { tables: SQLTable[] }) {
  const { t } = useTranslation()
  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-left text-sm">
        <thead>
          <tr className="border-b border-[var(--border)]">
            <th scope="col" className="px-2 py-1.5">{t('task.tableSchema')}</th>
            <th scope="col" className="px-2 py-1.5">{t('task.tableName')}</th>
          </tr>
        </thead>
        <tbody>
          {tables.map(({ schema, name }) => (
            <tr key={JSON.stringify([schema, name])} className="border-b border-[var(--border)] font-mono">
              <td className="break-all px-2 py-1.5">{schema}</td>
              <td className="break-all px-2 py-1.5">{name}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
