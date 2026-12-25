// Where everything in the diagram goes. Collections that relate to each other are drawn together, each one left of those
// it points to, and the ones without relations come last, in a grid.

export const width = 240, head = 28, row = 22
const gapX = 100, gapY = 36, pad = 20

export type Table = { c: any; x: number; y: number; h: number }
export type Line = { from: string; to: string; label: string; d: string }
type Node = Table & { to: Node[]; from: Node[]; layer: number }
type Box = { nodes: Node[]; w: number; h: number }

const sum = (list: number[]) => list.reduce((a, b) => a + b, 0)
const mean = (list: number[]) => sum(list) / list.length
const stacked = (nodes: Node[]) => sum(nodes.map((n) => n.h + gapY)) - gapY

export function layout(collections: any[]): { width: number; height: number; tables: Table[]; lines: Line[] } {
  const nodes: Node[] = collections.map((c) => ({ c, x: 0, y: 0, h: head + c.fields.length * row, to: [], from: [], layer: 0 }))
  const byId = new Map(nodes.map((n) => [n.c.id, n]))
  const relations: { n: Node; f: any; i: number; to: Node }[] = []
  for (const n of nodes) {
    n.c.fields.forEach((f: any, i: number) => {
      const to = f.type === 'relation' && byId.get(f.collectionId)
      if (!to) return // not a relation, or to a collection that isn't shown
      relations.push({ n, f, i, to })
      if (n !== to && !n.to.includes(to)) {
        n.to.push(to)
        to.from.push(n)
      }
    })
  }

  const boxes = groups(nodes.filter((n) => n.to.length || n.from.length)).map(related)
  const across = Math.max(4 * (width + gapX) - gapX, ...boxes.map((b) => b.w))
  const alone = nodes.filter((n) => !n.to.length && !n.from.length)
  if (alone.length) boxes.push(grid(alone, across))

  // the boxes side by side, in as many rows as it takes
  let x = pad, y = pad, tall = 0, right = 0
  for (const b of boxes) {
    if (x > pad && x + b.w > pad + across) {
      x = pad
      y += tall + 2 * gapY
      tall = 0
    }
    for (const n of b.nodes) {
      n.x += x
      n.y += y
    }
    right = Math.max(right, x + b.w)
    x += b.w + gapX
    tall = Math.max(tall, b.h)
  }
  return { width: right + pad, height: y + tall + pad, tables: nodes,
    lines: relations.map(({ n, f, i, to }) => ({ from: n.c.id, to: to.c.id, label: `${n.c.name}.${f.name} → ${to.c.name}`, d: line(n, i, to) })) }
}

/** Nodes that reach each other, the largest group first. */
function groups(nodes: Node[]): Node[][] {
  const seen = new Set<Node>(), out: Node[][] = []
  for (const n of nodes) {
    if (seen.has(n)) continue
    const group = [n]
    seen.add(n)
    for (const m of group) { // it grows meanwhile
      for (const next of [...m.to, ...m.from]) {
        if (seen.has(next)) continue
        seen.add(next)
        group.push(next)
      }
    }
    out.push(group)
  }
  return out.sort((a, b) => b.length - a.length)
}

/** A group in columns, by how far each one is from the end of its relations. */
function related(nodes: Node[]): Box {
  // the order to go in: a relation back to one we came from is left out, so a circle has an end
  const order: Node[] = [], onWay = new Set<Node>(), ahead = new Map<Node, Node[]>()
  const visit = (n: Node) => {
    onWay.add(n)
    ahead.set(n, [])
    for (const to of n.to) {
      if (onWay.has(to)) continue
      if (!ahead.has(to)) visit(to)
      ahead.get(n)!.push(to)
    }
    onWay.delete(n)
    order.unshift(n)
  }
  for (const n of [...nodes].sort((a, b) => a.from.length - b.from.length)) if (!ahead.has(n)) visit(n)
  for (const n of order) for (const to of ahead.get(n)!) to.layer = Math.max(to.layer, n.layer + 1)
  // next to what it points to, rather than as far left as it can be
  for (const n of [...order].reverse()) if (ahead.get(n)!.length) n.layer = Math.min(...ahead.get(n)!.map((to) => to.layer)) - 1

  const layers: Node[][] = []
  for (let i = 0; i <= Math.max(...nodes.map((n) => n.layer)); i++) {
    const layer = nodes.filter((n) => n.layer === i)
    if (layer.length) layers.push(layer)
  }

  // each one level with its neighbors, so fewer lines cross
  const at = new Map<Node, number>()
  const place = (layer: Node[]) => layer.forEach((n, i) => at.set(n, (i + 0.5) / layer.length))
  layers.forEach(place)
  for (let i = 0; i < 6; i++) {
    for (const layer of i % 2 ? [...layers].reverse() : layers) {
      const wish = new Map(layer.map((n) => [n, mean([...n.to, ...n.from].map((m) => at.get(m)!))]))
      place(layer.sort((a, b) => wish.get(a)! - wish.get(b)!))
    }
  }

  // a layer too tall for the group's size goes into several columns
  const most = Math.max(700, ...nodes.map((n) => n.h), Math.sqrt(sum(nodes.map((n) => (n.h + gapY) * (width + gapX)))))
  const columns = layers.flatMap((layer) => {
    const out: Node[][] = [[]]
    for (const n of layer) {
      const column = out.at(-1)!
      if (column.length && stacked([...column, n]) > most) out.push([n])
      else column.push(n)
    }
    return out
  })
  const h = Math.max(...columns.map(stacked))
  columns.forEach((column, i) => {
    let y = Math.round((h - stacked(column)) / 2)
    for (const n of column) {
      n.x = i * (width + gapX)
      n.y = y
      y += n.h + gapY
    }
  })
  return { nodes, w: columns.length * (width + gapX) - gapX, h }
}

/** Nodes without relations: each goes under the shortest column. */
function grid(nodes: Node[], across: number): Box {
  const gap = gapX / 2, bottoms: number[] = Array(Math.min(nodes.length, Math.floor((across + gap) / (width + gap)))).fill(0)
  for (const n of nodes) {
    const i = bottoms.indexOf(Math.min(...bottoms))
    n.x = i * (width + gap)
    n.y = bottoms[i]
    bottoms[i] += n.h + gapY
  }
  return { nodes, w: bottoms.length * (width + gap) - gap, h: Math.max(...bottoms) - gapY }
}

/** From field i of a collection to the first row of the other, where its id is. */
function line(from: Node, i: number, to: Node): string {
  const y1 = from.y + head + (i + 0.5) * row, y2 = to.y + head + row / 2
  if (from.x === to.x) { // around the side
    const x = from.x + width
    return `M${x} ${y1}C${x + 60} ${y1} ${x + 60} ${y2} ${x + 3} ${y2}`
  }
  const way = from.x < to.x ? 1 : -1
  const x1 = from.x + (way > 0 ? width : 0), x2 = to.x + (way > 0 ? -3 : width + 3), bend = way * Math.max(40, Math.abs(x2 - x1) / 2)
  return `M${x1} ${y1}C${x1 + bend} ${y1} ${x2 - bend} ${y2} ${x2} ${y2}`
}
