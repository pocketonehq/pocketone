// The diagram as SVG.
import { cut } from 'api'
import { href } from '../../collections/_private/records'
import { typeLabel } from '../../collections/_private/fieldtypes'
import { head, row, width, type Line, type Table } from './layout'

type Props = { drawing: { width: number; height: number; tables: Table[]; lines: Line[] }; names: { [id: string]: string }; locked: boolean }

export default ({ drawing, names, locked }: Props) => {
  const field = (f: any, y: number) => {
    const kind = [typeLabel(f.type), f.maxSelect > 1 && 'many', f.hidden && 'hidden'].filter(Boolean).join(', ')
    return <g><title>{f.name}: {f.type === 'relation' ? `${kind}, to ${names[f.collectionId]}` : kind}</title>
      <path d={`M0 ${y}H${width}`} />
      <text x="10" y={y + 15}>{cut(f.name, Math.max(8, 32 - kind.length))}</text><text class="kind" x={width - 10} y={y + 15} text-anchor="end">{kind}</text></g>
  }
  return <svg viewBox={`0 0 ${drawing.width} ${drawing.height}`} width={drawing.width * 0.8} height={drawing.height * 0.8} role="group" aria-label="Collections and their relations">
    <defs><marker id="arrow" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="7" markerHeight="7" orient="auto"><path d="M0 0L10 5L0 10z" /></marker></defs>
    <g class="lines">{drawing.lines.map((l) => <path d={l.d} marker-end="url(#arrow)" data-from={l.from} data-to={l.to}><title>{l.label}</title></path>)}</g>
    {drawing.tables.map(({ c, x, y, h }) => <g class={c.system ? 'table system' : 'table'} data-id={c.id} transform={`translate(${x} ${y})`}>
      <rect width={width} height={h} rx="6" />
      <path class="top" d={`M0 ${head}V6a6 6 0 0 1 6 -6H${width - 6}a6 6 0 0 1 6 6V${head}z`} />
      <a href={locked ? href(c) : href(c, 'schema')}><title>{c.name} ({c.type})</title><text class="name" x="10" y={head - 9}>{cut(c.name, 30)}</text></a>
      {c.fields.map((f: any, i: number) => field(f, head + i * row))}
    </g>)}
  </svg>
}
