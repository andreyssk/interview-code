import { Link } from 'react-router-dom'

interface Props {
  to: string
  glyph: string
  color: string
  title: string
  meta: string
}

export function CategoryTile({ to, glyph, color, title, meta }: Props) {
  return (
    <Link to={to} className="cat-tile" style={{ '--c': color } as React.CSSProperties}>
      <div className="cat-glyph">{glyph}</div>
      <h3>{title}</h3>
      <span className="cat-meta">{meta}</span>
    </Link>
  )
}
