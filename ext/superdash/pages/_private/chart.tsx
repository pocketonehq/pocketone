// A bar chart, drawn on the server: one bar for each point, with its text when you point at it, and a table of the same for
// screen readers.  <%- require('chart')({ title: 'Requests', points: [{ label: '2026-12-25', value: 3, text: '3 requests' }] }) %>
// A point's from and to are for a page's script that selects several bars (logs/logs.js), and in: true marks a bar.
type Point = { label: string; value: number; text?: string; href?: string; from?: string; to?: string; in?: boolean }

export default ({ title, points }: { title: string; points: Point[] }) => {
  const width = 1000, height = 160, max = Math.max(...points.map((p) => p.value), 0) || 1, step = width / (points.length || 1)
  const bar = (p: Point, i: number) => {
    const h = p.value ? Math.max(2, (p.value / max) * height) : 0
    return <g class={p.in ? 'in' : undefined} data-from={p.from} data-to={p.to}><title>{p.label}: {p.text ?? p.value}</title><rect class="hit" x={i * step} y="0" width={step} height={height} /><rect class="bar" x={i * step + step * 0.1} y={height - h} width={step * 0.8} height={h} /></g>
  }
  return <figure class="chart">
    <svg viewBox={`0 0 ${width} ${height}`} preserveAspectRatio="none" role="img" aria-label={title}>{points.map((p, i) => p.href ? <a href={p.href}>{bar(p, i)}</a> : bar(p, i))}</svg>
    <figcaption><span>{points[0]?.label}</span><span>{title}</span><span>{points.at(-1)?.label}</span></figcaption>
    <table class="unseen"><caption>{title}</caption><tbody>{points.map((p) => <tr><th scope="row">{p.label}</th><td>{p.text ?? p.value}</td></tr>)}</tbody></table>
  </figure>
}
