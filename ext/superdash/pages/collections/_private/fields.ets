<%# The inputs of a record's form. c, fields, raw: the values, errors; for a saved record also rec and prints (form.ts). %>
<%
const R = require('./records'), ui = require('ui')
// what each was shown with, before the first of them, so that they're spaced alike
if (locals.rec) for (const f of fields) { -%>
<input type="hidden" name="field.<%= f.name %>.print" value="<%= prints[f.name] %>">
<% }
for (const f of fields) {
  const v = raw[f.name]
  const name = 'field.' + f.name
  const error = errors[f.name]
  const madeUp = !locals.rec && (f.name === 'id' || !!f.autogeneratePattern)
  const required = f.required && !madeUp
  const described = [f.help && name + '-help', error && name + '-error'].filter(Boolean).join(' ')
  const group = ['relation', 'geoPoint', 'file'].includes(f.type) || (f.type === 'select' && R.many(f))
  const title = f.name + (f.type === 'date' ? ' (UTC)' : '') + (f.hidden && f.type !== 'password' ? ' (hidden)' : '')
  const o = { label: title, name, help: f.help, error }
-%>
<% if (group) { -%>
<fieldset class="group"<% if (described) { %> aria-describedby="<%= described %>"<% } %>><legend><%= title %><% if (required) { %> *<% } %></legend>
<% if (f.type === 'select') { -%>
<% for (const x of [...v.filter((x) => f.values.includes(x)), ...f.values.filter((x) => !v.includes(x))]) { -%>
<%- ui.checkbox({ label: x, name, id: name + '.' + x, value: x, checked: v.includes(x) }) %>
<% } -%>
<% } else if (f.type === 'relation') {
  const to = R.collections(ctx).find((x) => x.id === f.collectionId)
  const rows = v.length ? R.api(ctx, to).getFullList({ filter: v.map((id) => ctx.pb().filter('id={:id}', { id })).join('||') }) : []
  rows.sort((a, b) => v.indexOf(a.id) - v.indexOf(b.id))
  const type = R.many(f) ? 'checkbox' : 'radio'
-%>
<div class="options" data-chosen="<%= name %>"<% if (type === 'checkbox') { %> data-sort="record"<% } %>>
<% if (type === 'radio' && !required) { %><label class="check"><input type="radio" name="<%= name %>" value=""<% if (!v.length) { %> checked<% } %>> <span>None</span></label><% } -%>
<%- include('options', { to, rows, name, type, chosen: v }) %>
</div>
<div class="picker" hidden>
<%- ui.input({ type: 'search', 'data-pick': R.href(to, 'pick'), 'data-name': name, 'data-type': type, placeholder: `${type === 'radio' ? 'Choose from' : 'Add from'} ${to.name}`, 'aria-label': `Search ${to.name} to choose from`, autocomplete: 'off' }) %>
<div class="found" data-found aria-live="polite" hidden></div>
</div>
<% } else if (f.type === 'file') {
  const saved = locals.rec ? R.files(ctx, c, f, rec) : []
-%>
<% for (const file of saved) { %><input type="hidden" name="<%= name %>.shown" value="<%= file.name %>"><% } -%>
<div<% if (saved.length > 1) { %> data-sort="file"<% } %>>
<% for (const file of saved) { -%>
<label class="check"><input type="checkbox" name="<%= name %>.keep" value="<%= file.name %>"<% if (v.keep.includes(file.name)) { %> checked<% } %>> <a class="file" href="<%= file.url %>" target="_blank" rel="noopener"><% if (file.thumb) { %><img src="<%= file.thumb %>" alt=""><% } %><%= file.name %></a></label>
<% } -%>
</div>
<% if (saved.length) { %><p class="help">Untick a file to remove it when you save.<% if (!R.many(f)) { %> A new one takes its place.<% } %></p><% } -%>
<%- ui.file({ name, 'data-files': true, multiple: R.many(f), accept: f.mimeTypes?.length ? f.mimeTypes.join(',') : undefined, 'aria-label': 'Add ' + f.name, 'aria-describedby': described || undefined, 'aria-invalid': error ? 'true' : undefined }) %>
<% } else if (f.type === 'geoPoint') { -%>
<div class="pair">
<%- ui.input({ label: 'Longitude', type: 'number', step: 'any', min: -180, max: 180, name: name + '.lon', value: v.lon }) %>
<%- ui.input({ label: 'Latitude', type: 'number', step: 'any', min: -90, max: 90, name: name + '.lat', value: v.lat }) %>
</div>
<p class="help"><button type="button" class="small" data-pin-map aria-expanded="false" hidden>Show the map</button> <a data-map href="<%= R.mapHref(v) %>" target="_blank" rel="noopener noreferrer">Show it on OpenStreetMap</a></p>
<% if (f === fields.find((x) => x.type === 'geoPoint')) { // once for all of them
  ctx.req.event.get('superdash').allowMap()
  const leaflet = (file) => asset('/collections/leaflet-1.9.4/' + file) -%>
<link rel="stylesheet" href="<%= asset('/collections/map.css') %>">
<script src="<%= asset('/collections/map.js') %>" defer data-js="<%= leaflet('leaflet.js') %>" data-css="<%= leaflet('leaflet.css') %>" data-icon="<%= leaflet('images/marker-icon.png') %>" data-icon2x="<%= leaflet('images/marker-icon-2x.png') %>" data-shadow="<%= leaflet('images/marker-shadow.png') %>"></script>
<% } -%>
<% } -%>
<% if (f.help) { %><p class="help" id="<%= name %>-help"><%= f.help %></p><% } -%>
<% if (error) { %><p class="wrong" id="<%= name %>-error"><%= error %></p><% } -%>
</fieldset>
<% } else if (f.type === 'bool') { const F = require('./form'), asks = locals.rec && F.byHand(c, f), was = asks && prints[f.name] === F.print(f, true) -%>
<% if (asks) { %><div data-by-hand="<%= was ? 'on' : 'off' %>"><% } -%>
<%- ui.toggle({ ...o, label: title + (required ? ' *' : ''), checked: !!v }) %>
<% if (asks) { %><div class="sure"><%- ui.checkbox({ label: was ? 'Yes, mark this account as not verified by hand' : 'Yes, mark this account as verified by hand, without the email', name: F.sure, checked: !!raw[F.sure] }) %></div></div><% } -%>
<% } else if (f.type === 'number') { -%>
<%- ui.input({ ...o, label: title + (required ? ' *' : ''), type: 'number', step: 'any', value: v }) %>
<% } else if (f.type === 'email' || f.type === 'url') { -%>
<%- ui.input({ ...o, type: f.type, required, value: v, autocomplete: 'off' }) %>
<% } else if (f.type === 'date') { -%>
<%- ui.input({ ...o, type: 'datetime-local', step: 'any', required, value: v }) %>
<% } else if (f.type === 'password') { -%>
<%- ui.input({ ...o, type: 'password', required: required && !locals.rec, autocomplete: 'new-password', placeholder: locals.rec ? 'Leave empty to keep the one it has' : undefined }) %>
<% if (c.auth && f.name === 'password') { -%>
<%- ui.input({ label: 'password again', type: 'password', name: 'passwordConfirm', autocomplete: 'new-password' }) %>
<%- ui.buttons(ui.button({ label: 'Make one up', type: 'button', 'data-make-password': true, hidden: true })) %>
<% } -%>
<% } else if (f.type === 'select') { -%>
<%- ui.select({ ...o, required, value: v[0] ?? '', options: ['', ...f.values] }) %>
<% } else if (f.type === 'text' && f.name === 'id') { -%>
<%- ui.input({ ...o, value: v, placeholder: 'Made for you', autocomplete: 'off' }) %>
<% } else { const code = f.type === 'json' || f.type === 'editor' -%>
<%- ui.textarea({ ...o, required, rows: code ? 5 : 1, value: v, code: code && (f.type === 'json' ? 'json' : 'html'), placeholder: madeUp ? 'Made for you when empty' : undefined,
  ...(f.type === 'json' ? { 'data-json': true } : f.type === 'editor' ? { 'data-html': f.convertURLs ? 'own' : 'full', 'data-css': asset('/collections/editor.css') } : {}) }) %>
<% } -%>
<% } -%>
<% if (fields.some((f) => f.type === 'editor')) { %><%- ui.icons('bold', 'italic', 'list', 'list-ordered', 'link', 'image', 'code-xml') %><% } -%>
