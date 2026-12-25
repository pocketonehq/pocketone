// Colors for code: <textarea data-code="sql|filter|json|html"> and <pre data-code="...">. A page adds this with
// include('code'), after its other scripts.

/** Code as [kind, text] pairs that add up to it. The kinds are the classes in code.css; '' has no color. What isn't closed
 * yet goes on to the end, so no text takes more than one pass. */
function codeParts(text, lang) {
  const words = (s) => new Set(s.split(' '))
  const sql = words('ABORT ACTION ADD ALL ALTER ANALYZE AND AS ASC ATTACH AUTOINCREMENT BEFORE BEGIN BETWEEN BY CASCADE CASE CAST CHECK COLLATE COLUMN COMMIT CONFLICT CONSTRAINT CREATE CROSS CURRENT CURRENT_DATE CURRENT_TIME CURRENT_TIMESTAMP DATABASE DEFAULT DEFERRABLE DEFERRED DELETE DESC DETACH DISTINCT DO DROP EACH ELSE END ESCAPE EXCEPT EXCLUDE EXCLUSIVE EXISTS EXPLAIN FAIL FILTER FIRST FOLLOWING FOR FOREIGN FROM FULL GLOB GROUP GROUPS HAVING IF IGNORE IMMEDIATE IN INDEX INDEXED INITIALLY INNER INSERT INSTEAD INTERSECT INTO IS ISNULL JOIN KEY LAST LEFT LIKE LIMIT MATCH MATERIALIZED NATURAL NO NOCASE NOT NOTHING NOTNULL NULL NULLS OF OFFSET ON OR ORDER OUTER OVER PARTITION PLAN PRAGMA PRECEDING PRIMARY QUERY RAISE RANGE RECURSIVE REFERENCES REGEXP REINDEX RELEASE RENAME REPLACE RESTRICT RETURNING RIGHT ROLLBACK ROW ROWS SAVEPOINT SELECT SET TABLE TEMP TEMPORARY THEN TO TRANSACTION TRIGGER TRUE FALSE UNBOUNDED UNION UNIQUE UPDATE USING VACUUM VALUES VIEW VIRTUAL WHEN WHERE WINDOW WITH WITHOUT INTEGER INT REAL TEXT BLOB NUMERIC DECIMAL BOOL BOOLEAN')
  const literal = words('true false null')

  // Each language: what to look for, and the kind of what was found. A kind that's a list is parts of its own.
  const placeholder = /\{[A-Z_]+(?::[\w*]+)?\}/g
  const languages = {
    // a comment, a string, a quoted name, a number, a word
    sql: [/(--.*|\/\*[\s\S]*?(?:\*\/|$))|('[^']*(?:'|$))|"[^"]*(?:"|$)|`[^`]*(?:`|$)|\[[^\]]*(?:\]|$)|(\b\d[\w.]*)|([a-z_]\w*)/gi,
      ([, comment, string, number, word]) => comment ? 'comment' : string ? 'string' : number ? 'number' : word && sql.has(word.toUpperCase()) ? 'keyword' : ''],
    // a comment, a string, a macro such as @request.auth.id, a number, a function or a word, and what joins and compares
    filter: [/(\/\/.*)|("(?:\\[\s\S]|[^"\\])*(?:"|\\?$)|'(?:\\[\s\S]|[^'\\])*(?:'|\\?$))|(@[\w.:]+)|(\b\d[\w.]*)|([a-z_][\w.:]*)(\(?)|(&&|\|\||\??(?:!?[=~]|[<>]=?))/gi,
      ([, comment, string, macro, number, word, call, sign]) => comment ? 'comment' : string ? 'string' : macro ? 'name' : number ? 'number' : sign || literal.has(word) ? 'keyword' : call ? [['keyword', word], ['', call]] : ''],
    // a key, a string, a number, a word
    json: [/("(?:\\.|[^"\\\n])*")(?=\s*:)|("(?:\\.|[^"\\\n])*"?)|(-?\b\d[\w.+-]*)|([a-z]+)/g,
      ([, key, string, number, word]) => key ? 'name' : string ? 'string' : number ? 'number' : literal.has(word) ? 'keyword' : ''],
    // a comment, a tag, a character by its name, a placeholder
    html: [/(<!--[\s\S]*?(?:-->|$))|(<[/!]?[a-z](?:"[^"]*(?:"|$)|'[^']*(?:'|$)|[^"'>])*>?)|(&#?\w+;)|(\{[A-Z_]+(?::[\w*]+)?\})/gi,
      ([, comment, tag, character]) => comment ? 'comment' : tag ? split(tag, ...languages.tag) : character ? 'number' : 'keyword'],
    // the tag's name, its end, a value
    tag: [/(^<[/!]?[^\s>/]+|\/?>$)|"[^"]*(?:"|$)|'[^']*(?:'|$)/g,
      ([all, name]) => name ? 'name' : split(all, placeholder, () => 'keyword', 'string')],
  }
  function split(text, look, kind, rest = '') {
    const out = []
    let at = 0
    for (const m of text.matchAll(look)) {
      const found = kind(m)
      if (!found) continue
      if (m.index > at) out.push([rest, text.slice(at, m.index)])
      if (typeof found === 'string') out.push([found, m[0]])
      else out.push(...found)
      at = m.index + m[0].length
    }
    if (at < text.length) out.push([rest, text.slice(at)])
    return out
  }
  return split(text, ...languages[lang])
}

if (globalThis.document) {
  const most = 50_000 // characters. Longer code has no colors, so that typing in it stays quick
  const draw = ([kind, text]) => {
    if (!kind) return new Text(text)
    const span = document.createElement('span')
    span.className = kind
    span.textContent = text
    return span
  }

  // The textarea stays the input. Its own text is see-through, and the same text in colors lies over it, where it can't be
  // clicked, selected or read out.
  function color(area) {
    const place = document.createElement('div'), layer = document.createElement('div'), end = new Text('\n') // a last empty line has a height too
    let shown = [] // the parts in the layer, each with its node
    place.className = 'code-place'
    place.ariaHidden = 'true'
    layer.className = 'code-layer'
    layer.append(end)
    place.append(layer)
    area.before(place)

    const scroll = () => { layer.scrollTop = area.scrollTop }
    function fit() {
      place.hidden = !shown.length || !area.getClientRects().length
      if (place.hidden) return
      const box = area.getBoundingClientRect(), from = place.getBoundingClientRect(), { font, padding } = getComputedStyle(area)
      Object.assign(layer.style, {
        font, padding,
        left: box.left - from.left + area.clientLeft + 'px',
        top: box.top - from.top + area.clientTop + 'px',
        width: box.width - (area.offsetWidth - area.clientWidth) + 'px', // without the borders and the scrollbar, so lines break in the same places
        height: area.clientHeight + 'px',
      })
      scroll()
    }
    function paint() {
      const text = area.value, parts = text.length > most ? [] : codeParts(text, area.dataset.code)
      const same = (a, b) => a[0] === b[0] && a[1] === b[1]
      let start = 0, tail = 0 // only what changed is drawn again
      while (start < shown.length && start < parts.length && same(shown[start], parts[start])) start++
      while (tail < shown.length - start && tail < parts.length - start && same(shown.at(-1 - tail), parts.at(-1 - tail))) tail++
      const fresh = parts.slice(start, parts.length - tail).map((p) => [...p, draw(p)])
      for (const [, , node] of shown.splice(start, shown.length - start - tail, ...fresh)) node.remove()
      const after = shown[start + fresh.length]?.[2] ?? end, added = document.createDocumentFragment()
      for (const [, , node] of fresh) added.append(node)
      after.before(added)
      area.classList.toggle('colored', shown.length > 0)
      fit()
    }
    area.addEventListener('input', paint)
    area.addEventListener('change', paint)
    area.addEventListener('scroll', scroll)
    addEventListener('pageshow', paint) // the browser fills a form in again when going back
    new ResizeObserver(fit).observe(area) // also when it's shown or hidden
    paint()
  }

  for (const el of document.querySelectorAll('[data-code]')) {
    if (el.matches('textarea')) color(el)
    else if (el.textContent.length <= most) el.replaceChildren(...codeParts(el.textContent, el.dataset.code).map(draw))
  }
}
