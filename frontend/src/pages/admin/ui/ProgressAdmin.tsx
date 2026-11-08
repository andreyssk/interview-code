import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { fetchLevelSettings, saveLevelSettings, type LevelSettings } from '@/shared/api/admin'
import { queryKeys } from '@/shared/api/queryKeys'
import { Spinner } from '@/shared/ui'

export function ProgressAdmin() {
  const queryClient = useQueryClient()
  const settings = useQuery({ queryKey: queryKeys.levelSettings, queryFn: fetchLevelSettings })
  const save = useMutation({
    mutationFn: saveLevelSettings,
    onSuccess: (data) => {
      queryClient.setQueryData(queryKeys.levelSettings, data)
      queryClient.invalidateQueries({ queryKey: queryKeys.progress })
    },
  })

  if (settings.isPending) return <Spinner />
  if (settings.isError) return <p role="alert">{settings.error.message}</p>
  const { costs, growthPercent } = settings.data

  return (
    <form className="panel flex max-w-xl flex-col gap-4 p-4" onSubmit={(event) => {
      event.preventDefault()
      const form = new FormData(event.currentTarget)
      const values: LevelSettings = {
        costs: costs.map((_, index) => Number(form.get(`level-${index}`))),
        growthPercent: Number(form.get('growthPercent')),
      }
      save.mutate(values)
    }}>
      <h2 className="text-lg font-semibold">Level settings</h2>
      <p className="text-sm text-[var(--muted)]">Set the extra XP needed to reach each level. Changes apply to existing XP balances across all topics.</p>
      <fieldset className="grid grid-cols-2 gap-3" disabled={save.isPending}>
        {costs.map((cost, index) => (
          <label className="flex flex-col gap-1" key={index}>
            Level {index + 1} XP cost
            <input className="search" name={`level-${index}`} type="number" defaultValue={cost} min={1} max={1_000_000} required />
          </label>
        ))}
        <label className="col-span-2 flex flex-col gap-1">
          Growth per level after level 6 (%)
          <input className="search" name="growthPercent" type="number" defaultValue={growthPercent} min={1} max={100} required />
        </label>
      </fieldset>
      <button className="btn-run self-start" disabled={save.isPending}>Save settings</button>
      {save.isError && <p role="alert">{save.error.message}</p>}
      {save.isSuccess && <p role="status">Level settings saved.</p>}
    </form>
  )
}
