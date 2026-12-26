// What /_/kit shows. Each example is the code a page writes: an expression with ui, or HTML where the kit is plain HTML.
export type Example = { name: string; about: string; code?: string; html?: string; wide?: boolean }
export type Group = { title: string; about?: string; examples: Example[] }

export const groups: Group[] = [
  {
    title: 'Buttons',
    examples: [
      { name: 'ui.button', about: 'A button. primary is the one thing the page is for, and there is one at most; danger is in red on the page that asks first. With href it is a link.',
        code: `ui.buttons(
  ui.button({ label: 'Save', primary: true }),
  ui.button({ label: 'Duplicate', icon: 'copy-plus', href: '#' }),
  ui.button({ label: 'Delete', icon: 'trash-2', danger: true }),
  ui.button({ label: 'Not now', disabled: true }),
)` },
      { name: 'Small and icon-only', about: 'small fits a table row. Without a label the button is its icon, and title names it.',
        code: `ui.buttons(
  ui.button({ label: 'Test', icon: 'plug-zap', small: true }),
  ui.button({ icon: 'pencil', title: 'Edit' }),
  ui.button({ icon: 'trash-2', title: 'Remove', small: true }),
)` },
      { name: 'ui.menu', about: 'The less usual things to do, behind one button. It opens without scripts.',
        code: `ui.buttons(
  ui.menu({ label: 'More', icon: 'ellipsis' },
    ui.button({ label: 'Duplicate', icon: 'copy-plus', href: '#' }),
    ui.button({ label: 'Download as JSON', icon: 'download', href: '#' }),
    ui.button({ label: 'Delete', icon: 'trash-2', href: '#' })),
  ui.menu({ title: 'Row actions' }, ui.button({ label: 'Rename', href: '#' })),
)` },
      { name: 'data-panel', about: 'On a link or a button with href: its page opens in a panel over this one, so a list stays where it is. wide is for more than a form, small for a question. When that page goes back to the list, the panel closes and the list has the news.',
        code: `ui.buttons(
  ui.button({ label: 'In a panel', href: '/_/kit/icons', 'data-panel': true }),
  ui.button({ label: 'Wide', href: '/_/kit/icons', 'data-panel': 'wide' }),
  ui.button({ label: 'Small', href: '/_/kit/icons', 'data-panel': 'small' }),
)` },
      { name: 'ui.confirm', about: "What a page that asks first ends with: a form with the button that does it and a way back. It posts to the page's own address.",
        code: `ui.confirm({ label: 'Delete 3 records', danger: true, cancel: '#', fields: { was: 'abc' } })` },
    ],
  },
  {
    title: 'Where you are',
    about: "The layout draws a page's heading from its title (meta('title')), the links in data.parents and what the page puts in the 'actions' slot. A sidebar item's tabs come from +superdash.ts.",
    examples: [
      { name: 'ui.header', about: 'The same heading, for a page that needs a second one.',
        code: `ui.header({ title: 'Books', level: 2, parents: [{ label: 'Collections', href: '#' }, { label: 'categories', href: '#' }] },
  ui.button({ label: 'New record', icon: 'plus', primary: true, href: '#' }))`, wide: true },
      { name: 'ui.lead', about: 'What a page is for, under its title. Most pages need none.',
        code: `ui.lead('Addresses that get no campaigns.')`, wide: true },
      { name: 'ui.tabs', about: 'Pages side by side. A page sets data.tabs for tabs of its own. A page never shows two rows of them.',
        code: `ui.tabs('Collection', [
  { label: 'Data', href: '#', current: true },
  { label: 'Schema', href: '#' },
  { label: 'Rules', href: '#' },
])`, wide: true },
      { name: 'ui.views', about: "One joined control that switches between ways to look at a page. The layout draws data.tabs like this when one of them is the area's own tab.",
        code: `ui.views('Suppressions', [
  { label: 'All mail', icon: 'mail', href: '#', current: true },
  { label: 'By topic', icon: 'tag', href: '#' },
])`, wide: true },
      { name: 'ui.heading', about: 'A heading inside a page, with its buttons on the right.',
        code: `ui.heading('Indexes', ui.button({ label: 'Add index', icon: 'plus', href: '#' }))`, wide: true },
    ],
  },
  {
    title: 'Inputs',
    about: 'Each input comes with its label, help and error. name is also its id. Without a label it is the input alone, for a toolbar.',
    examples: [
      { name: 'ui.input', about: 'A line of text; type makes it a number, date, email, url or color.',
        code: `[
  ui.input({ label: 'Name', name: 'name', value: 'Books', required: true, help: "It's in the address of its API." }),
  ui.input({ label: 'Price', name: 'price', type: 'number', value: 12.5, min: 0, step: 'any' }),
  ui.input({ label: 'Due', name: 'due', type: 'datetime-local', value: '2027-02-06T09:00' }),
  ui.input({ label: 'Email', name: 'email', type: 'email', value: 'nope', error: 'Must be a valid email address.' }),
  ui.input({ label: 'Locked', name: 'locked', value: 'Set once', disabled: true }),
]` },
      { name: 'ui.textarea', about: 'Several lines. code colors it: sql, filter, json or html (add include(\'code\') to the page).',
        code: `[
  ui.textarea({ label: 'Notes', name: 'notes', rows: 3, value: 'Two\\nlines' }),
  ui.textarea({ label: 'Query', name: 'query', code: 'sql', rows: 3, value: 'SELECT id, title FROM posts' }),
]` },
      { name: 'ui.select', about: 'One of a list.',
        code: `ui.select({ label: 'Type', name: 'type', value: 'auth', options: [
  { value: 'base', label: 'Base' }, { value: 'auth', label: 'Auth' }, { value: 'view', label: 'View' },
] })` },
      { name: 'ui.checkbox, ui.toggle', about: 'A box to tick, and a switch for a setting that is on or off. Both are sent like a checkbox.',
        code: `[
  ui.checkbox({ label: 'Unique: no two records can have the same', name: 'unique', checked: true }),
  ui.toggle({ label: 'Send a welcome email', name: 'welcome', checked: true, help: 'To every new account.' }),
  ui.toggle({ label: 'Off, and locked', name: 'off', disabled: true }),
]` },
      { name: 'ui.radios', about: 'One of a few, all shown. many: true makes them checkboxes, and value a list.',
        code: `[
  ui.radios({ label: 'Who can do it', name: 'who', value: 'anyone', options: [
    { value: 'superusers', label: 'Superusers only' }, { value: 'anyone', label: 'Anyone, signed in or not' },
  ] }),
  ui.radios({ label: 'Fields', name: 'field', many: true, value: ['title'], options: ['title', 'slug', 'created'], help: 'In this order.' }),
]` },
      { name: 'ui.file', about: 'A file to upload. The form needs enctype="multipart/form-data".',
        code: `ui.file({ label: 'Backup, a .zip file', name: 'file', accept: '.zip' })` },
      { name: 'ui.secret', about: 'A password, key or token. The saved one is never sent to the page: saved says there is one, and an empty input keeps it.',
        code: `[
  ui.secret({ label: 'API key', name: 'key', saved: true }),
  ui.secret({ label: 'Client secret', name: 'secret' }),
]` },
      { name: 'ui.field', about: 'The label, help and error around a control of your own.',
        code: `ui.field({ label: 'Redirect URL', id: 'redirect', help: 'Register it with the provider.' },
  ui.copy('https://example.com/api/oauth2-redirect'))` },
      { name: 'ui.search', about: 'A search box that opens the same page with ?q=. clear is the address without the search.',
        code: `ui.toolbar(ui.search({ value: 'title ~ "pocket"', label: 'Search posts', clear: '#' }))`, wide: true },
      { name: 'With filters', about: 'Inputs after the options are beside the box, and choosing one searches. ui.filters keeps several, or ones to type in, behind a button; on is how many are in use.',
        code: `ui.search({ label: 'Search the logs' },
  ui.select({ name: 'level', 'aria-label': 'Level', options: ['Every level', 'Error', 'Warning'] }),
  ui.filters({ on: 1 },
    ui.input({ label: 'From (UTC)', name: 'from', type: 'datetime-local' }),
    ui.checkbox({ label: 'Requests by superusers', name: 'superusers', checked: true })),
)`, wide: true },
      { name: 'Form sections', about: 'A <fieldset> with a <legend> is a section of a form. Disabled, it locks everything in it.',
        html: `<fieldset><legend>Sender</legend>
<%- ui.input({ label: 'Name', name: 'senderName', value: 'Acme' }) %>
<%- ui.input({ label: 'Address', name: 'senderAddress', type: 'email', value: 'hello@example.com' }) %>
</fieldset>` },
    ],
  },
  {
    title: 'Tables and lists',
    examples: [
      { name: 'ui.table', about: 'Columns and rows. A column with href sorts, numeric is for numbers, end is for a row\'s own buttons. select adds the boxes to tick, sent under its name with each row\'s id.',
        code: `[
  ui.toolbar(ui.search({ label: 'Search products' }), ui.spacer, ui.button({ label: 'New record', icon: 'plus', primary: true, href: '#' })),
  ui.table({
    select: { name: 'id', all: 'Select every record on this page' },
    columns: [
      { label: 'Name', href: '?sort=-name', sort: 'ascending' },
      { label: 'Price', href: '?sort=price', numeric: true },
      'State',
      { label: 'Actions', end: true, unseen: true },
    ],
    rows: [
      { id: 'a1', cells: [ui.link('Kettle', '#'), '39.00', ui.badge('In stock', 'ok'), ui.button({ icon: 'trash-2', title: 'Delete Kettle', small: true, href: '#' })] },
      { id: 'b2', cells: [ui.link('Teapot', '#'), '24.50', ui.badge('Low', 'warn'), ui.button({ icon: 'trash-2', title: 'Delete Teapot', small: true, href: '#' })] },
      { id: 'c3', cells: [ui.link('Mug', '#'), '8.00', ui.badge('Sold out', 'bad'), ui.button({ icon: 'trash-2', title: 'Delete Mug', small: true, href: '#' })] },
    ],
  }),
]`, wide: true },
      { name: 'ui.selected', about: 'What can be done with the ticked rows, in the same form as the table. It is there once one is ticked.',
        html: `<form>
<%- ui.table({ select: { name: 'id', all: 'Select all' }, columns: ['Name'], rows: [{ id: 'a1', cells: ['Kettle'] }, { id: 'b2', cells: ['Teapot'] }] }) %>
<%- ui.selected(ui.button({ label: 'Delete', type: 'button' })) %>
</form>`, wide: true },
      { name: 'An empty table', about: 'empty is said in place of a table with no rows: a sentence, or a ui.empty.',
        code: `ui.table({ columns: ['Name'], rows: [], empty: 'No indexes.' })`, wide: true },
      { name: 'ui.empty', about: "What's there when a list has nothing in it, with the way to add the first.",
        code: `ui.empty({ title: 'No providers yet.', text: 'Add one to call its models.', icon: 'plug' },
  ui.button({ label: 'Add provider', icon: 'plus', href: '#' }))`, wide: true },
      { name: 'ui.list', about: 'Names and their values. A pair without a value is left out.',
        code: `ui.list([['Model', ui.mono('fake/chat-1')], ['Input tokens', '1,200'], ['Cost', '$0.0020'], ['Job', '']])` },
      { name: "include('pager')", about: 'Links to the other pages of a list. It keeps the rest of the address.',
        html: `<%- include('pager', { page: 2, last: 9 }) %>`, wide: true },
    ],
  },
  {
    title: 'What a page says',
    examples: [
      { name: 'ui.badge', about: 'A word or two about a state.',
        code: `ui.buttons(ui.badge('base'), ui.badge('Active', 'ok'), ui.badge('Past due', 'bad'), ui.badge('Trial', 'warn'), ui.badge('Draft', 'info'))` },
      { name: 'ui.notice', about: "A box that says something. In a template the same boxes are <div role=\"alert\">, <div role=\"status\"> and <div role=\"note\">. include('problem') shows data.problem.",
        code: `[
  ui.notice('bad', "It couldn't be saved: the name is taken."),
  ui.notice('ok', 'Saved.'),
  ui.notice('warn', 'OAuth2 is on without a provider.'),
  ui.notice('info', 'Only the host can change these.'),
]`, wide: true },
      { name: 'ui.stats', about: 'A few numbers with their names.',
        code: `ui.stats(ui.stat('Spent', '$12.40', 'this month'), ui.stat('Calls', '1,204'), ui.stat('Refused', '3'))`, wide: true },
      { name: 'ui.chart', about: 'A bar chart. A point with href is a link.',
        code: `ui.chart({ title: 'Calls by day', points: [3, 8, 5, 13, 21, 9, 12].map((value, i) => ({ label: 'Dec ' + (i + 1), value })) })`, wide: true },
      { name: 'ui.card', about: 'A box around things that belong together. In a template it is <article>.',
        code: `ui.card('Stripe', 'Connected since Dec 2.', ui.buttons(ui.button({ label: 'Settings', icon: 'settings', href: '#' })))` },
      { name: 'ui.cards', about: 'Cards side by side, as many as fit.',
        code: `ui.cards(ui.card('Mail', '3 campaigns this week'), ui.card('Backups', 'The last one was today.'))`, wide: true },
      { name: 'ui.details', about: 'Something that opens when its line is clicked. In a template it is <details><summary>.',
        code: `ui.details('What a rule can use', 'A rule is a filter, such as ', ui.mono('owner = @request.auth.id'), '.')` },
      { name: 'ui.copy', about: 'A value with a button that copies it.',
        code: `ui.copy('tns0kbif4m3gpr9')` },
      { name: 'ui.code', about: 'Text as it is written, with a button that copies it. lang colors it (add include(\'code\') to the page).',
        code: `ui.code('{\\n  "id": "tns0kbif4m3gpr9",\\n  "name": "Books"\\n}', { lang: 'json' })`, wide: true },
      { name: 'ui.icon', about: 'Any Lucide icon by name, in the color of the text around it. With a label it is read out. Search them at /_/kit/icons.',
        code: `ui.buttons(ui.icon('database'), ui.icon('mail'), ui.icon('shield-check'), ui.icon('triangle-alert', 'Warning'), ui.muted(ui.icon('clock'), ' 2 minutes ago'))` },
      { name: 'ui.link, ui.muted, ui.mono', about: 'For a function\'s content, where a template would write <a>, <small> and <code>.',
        code: `ui.buttons(ui.link('categories', '#'), ui.muted('3 records'), ui.mono('idx_name'))` },
    ],
  },
]
