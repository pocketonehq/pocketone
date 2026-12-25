import settings from 'appsettings'
import { print } from 'api'
import { read, type Input } from 'inputs'

const colors = ['#1055c9', '#a3142a', '#096d5c', '#e6620a', '#007d9c', '#3f3da9']
const fields: Input[] = [
  { key: 'meta.appName', label: 'Name', type: 'text', required: true, help: 'Shown in this dashboard and in the emails the app sends.' },
  { key: 'meta.appURL', label: 'URL', type: 'text', required: true, help: 'Where people open the app, such as https://example.com. Links in its emails start with it.' },
  { key: 'meta.accentColor', label: 'Accent color', type: 'color', options: colors.map((value) => ({ value })), help: "The color of the dashboard's buttons. Their text is white, so pick a dark one." },
  {
    key: 'meta.hideControls', label: 'Hide collection controls', type: 'bool',
    help: "Guards a live app against accidental changes in PocketBase's dashboard at /_classic/: the buttons that add and change collections are hidden, and a record has to be unlocked before it's saved. The pages here stay as they are.",
  },
]

/** White text is readable on it: PocketBase's dashboard has the same limit. */
const dark = (color: string) => {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(color.slice(i, i + 2), 16))
  return (r * 299 + g * 587 + b * 114) / 1000 < 128
}

const page = settings(fields, { notices: 'application' })
export default {
  load(ctx) {
    const data: any = page.load!(ctx)
    data.values['meta.accentColor'] ||= colors[0] // what the dashboard uses without one; an empty color input would be black
    return { ...data, was: print(data.values) }
  },
  post(ctx) {
    const { values } = read(ctx, fields, ctx.data.values), color = values['meta.accentColor']
    if (color !== ctx.data.values['meta.accentColor'] && !dark(color)) {
      ctx.res.status(400)
      return { values, problem: "This wasn't saved. Check the fields below.", errors: { 'meta.accentColor': 'White text is hard to read on this color. Pick a darker one.' } }
    }
    return page.post!(ctx)
  },
} satisfies pages.Handlers
