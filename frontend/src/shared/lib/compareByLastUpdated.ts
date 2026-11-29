type UpdatedItem = { id: number; updatedAt: string | null }

function updateTime(value: string | null) {
  const time = Date.parse(value ?? '')
  return Number.isFinite(time) ? time : Number.NEGATIVE_INFINITY
}

export function compareByLastUpdated(a: UpdatedItem, b: UpdatedItem) {
  return updateTime(b.updatedAt) - updateTime(a.updatedAt) || a.id - b.id
}
