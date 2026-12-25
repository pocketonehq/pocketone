<%# The inputs of a record's form. c, fields, raw: the values, errors; for a saved record also rec and prints (form.ts). %>
<%
const R = require('./records')
for (const f of fields) {
  const v = raw[f.name]
  const name = 'field.' + f.name
  const error = errors[f.name]
  const madeUp = !locals.rec && (f.name === 'id' || !!f.autogeneratePattern)
  const required = f.required && !madeUp
  const described = [f.help && name + '-help', error && name + '-error'].filter(Boolean).join(' ')
  const attrs = `id="${name}" name="${name}"` + (described ? ` aria-describedby="${described}"` : '') + (error ? ' aria-invalid="true"' : '')
  const must = required ? ' required' : ''
  const group = ['relation', 'geoPoint', 'file'].includes(f.type) || (f.type === 'select' && R.many(f))
  const title = f.name + (required ? ' *' : '') + (f.type === 'date' ? ' (UTC)' : '') + (f.hidden && f.type !== 'password' ? ' (hidden)' : '')
-%>
<% if (locals.rec) { %><input type="hidden" name="<%= name %>.print" value="<%= prints[f.name] %>"><% } -%>
<% if (group) { %><fieldset class="group"<% if (described) { %> aria-describedby="<%= described %>"<% } %>><legend><%= title %></legend>
<% } else if (f.type !== 'bool') { %><label for="<%= name %>"><%= title %></label>
<% } -%>
<% if (f.type === 'bool') { const F = require('./form'), asks = locals.rec && F.byHand(c, f), was = asks && prints[f.name] === F.print(f, true) -%>
<% if (asks) { %><div data-by-hand="<%= was ? 'on' : 'off' %>"><% } -%>
<label class="check"><input type="checkbox" <%- attrs %><% if (v) { %> checked<% } %>> <%= title %></label>
<% if (asks) { %><label class="check sure"><input type="checkbox" name="<%= F.sure %>"<% if (raw[F.sure]) { %> checked<% } %>> <%= was ? 'Yes, mark this account as not verified by hand' : 'Yes, mark this account as verified by hand, without the email' %></label></div><% } -%>
<% } else if (f.type === 'number') { -%>
<input type="number" step="any" <%- attrs %> value="<%= v %>">
<% } else if (f.type === 'email' || f.type === 'url') { -%>
<input type="<%= f.type %>" <%- attrs + must %> value="<%= v %>" autocomplete="off">
<% } else if (f.type === 'date') { -%>
<input type="datetime-local" step="any" <%- attrs + must %> value="<%= v %>">
<% } else if (f.type === 'password') { -%>
<input type="password" <%- attrs + (locals.rec ? '' : must) %> autocomplete="new-password"<% if (locals.rec) { %> placeholder="Leave empty to keep the one it has"<% } %>>
<% if (c.auth && f.name === 'password') { -%>
<label for="passwordConfirm">password again</label>
<input type="password" id="passwordConfirm" name="passwordConfirm" autocomplete="new-password">
<div class="bar"><button type="button" data-make-password hidden>Make one up</button></div>
<% } -%>
<% } else if (f.type === 'select' && !R.many(f)) { -%>
<select <%- attrs + must %>><option value=""></option>
<% for (const o of f.values) { %><option value="<%= o %>"<% if (v.includes(o)) { %> selected<% } %>><%= o %></option><% } %>
</select>
<% } else if (f.type === 'select') { -%>
<% for (const o of [...v.filter((x) => f.values.includes(x)), ...f.values.filter((x) => !v.includes(x))]) { -%>
<label class="check"><input type="checkbox" name="<%= name %>" value="<%= o %>"<% if (v.includes(o)) { %> checked<% } %>> <%= o %></label>
<% } -%>
<% } else if (f.type === 'relation') {
  const to = R.collections(ctx).find((x) => x.id === f.collectionId)
  const rows = v.length ? R.api(ctx, to).getFullList({ filter: v.map((id) => ctx.pb().filter('id={:id}', { id })).join('||') }) : []
  rows.sort((a, b) => v.indexOf(a.id) - v.indexOf(b.id))
  const type = R.many(f) ? 'checkbox' : 'radio'
-%>
<div class="options" data-chosen="<%= name %>"<% if (type === 'checkbox') { %> data-sort="record"<% } %>>
<% if (type === 'radio') { %><label class="check"><input type="radio" name="<%= name %>" value=""<% if (!v.length) { %> checked<% } %>> None</label><% } -%>
<%- include('options', { to, rows, name, type, chosen: v }) %>
</div>
<input type="search" data-pick="<%= R.href(to, 'pick') %>" data-name="<%= name %>" data-type="<%= type %>" placeholder="Search <%= to.name %>" aria-label="Search <%= to.name %> to choose from" autocomplete="off">
<% if (!to.view) { %><p class="muted help">Not there yet? <a href="<%= R.href(to, 'new') %>" target="_blank">Add one to <%= to.name %></a>, then search for it.</p><% } -%>
<div class="options" data-found aria-live="polite"></div>
<% } else if (f.type === 'file') {
  const saved = locals.rec ? R.files(ctx, c, f, rec) : []
-%>
<% for (const file of saved) { %><input type="hidden" name="<%= name %>.shown" value="<%= file.name %>"><% } -%>
<div<% if (saved.length > 1) { %> data-sort="file"<% } %>>
<% for (const file of saved) { -%>
<label class="check"><input type="checkbox" name="<%= name %>.keep" value="<%= file.name %>"<% if (v.keep.includes(file.name)) { %> checked<% } %>> <a class="file" href="<%= file.url %>" target="_blank" rel="noopener"><% if (file.thumb) { %><img src="<%= file.thumb %>" alt=""><% } %><%= file.name %></a></label>
<% } -%>
</div>
<% if (saved.length) { %><p class="muted help">Untick a file to remove it when you save.<% if (!R.many(f)) { %> A new one takes its place.<% } %></p><% } -%>
<input type="file" data-files <%- attrs %><% if (R.many(f)) { %> multiple<% } %><% if (f.mimeTypes?.length) { %> accept="<%= f.mimeTypes.join(',') %>"<% } %> aria-label="Add <%= f.name %>">
<% } else if (f.type === 'geoPoint') { -%>
<div class="pair">
<label>Longitude <input type="number" step="any" min="-180" max="180" name="<%= name %>.lon" value="<%= v.lon %>"></label>
<label>Latitude <input type="number" step="any" min="-90" max="90" name="<%= name %>.lat" value="<%= v.lat %>"></label>
</div>
<p class="help"><button type="button" data-pin-map aria-expanded="false" hidden>Show the map</button> <a data-map href="<%= R.mapHref(v) %>" target="_blank" rel="noopener noreferrer">Show it on OpenStreetMap</a></p>
<% if (f === fields.find((x) => x.type === 'geoPoint')) { // once for all of them
  ctx.req.event.get('superdash').allowMap()
  const leaflet = (file) => asset('/collections/leaflet-1.9.4/' + file) -%>
<link rel="stylesheet" href="<%= asset('/collections/map.css') %>">
<script src="<%= asset('/collections/map.js') %>" defer data-js="<%= leaflet('leaflet.js') %>" data-css="<%= leaflet('leaflet.css') %>" data-icon="<%= leaflet('images/marker-icon.png') %>" data-icon2x="<%= leaflet('images/marker-icon-2x.png') %>" data-shadow="<%= leaflet('images/marker-shadow.png') %>"></script>
<% } -%>
<% } else if (f.type === 'text' && f.name === 'id') { -%>
<input <%- attrs %> value="<%= v %>" placeholder="Made for you" autocomplete="off">
<% } else { const code = f.type === 'json' || f.type === 'editor' -%>
<textarea <%- attrs + must %> rows="<%= code ? 5 : 1 %>"<% if (code) { %> class="code" spellcheck="false" <%- f.type === 'json' ? 'data-json data-code="json"' : `data-code="html" data-html="${f.convertURLs ? 'own' : 'full'}" data-css="${asset('/collections/editor.css')}"` %><% } %><% if (madeUp) { %> placeholder="Made for you when empty"<% } %>>
<%= v %></textarea>
<% } -%>
<% if (f.help) { %><p class="muted help" id="<%= name %>-help"><%= f.help %></p><% } -%>
<% if (error) { %><p class="wrong" id="<%= name %>-error"><%= error %></p><% } -%>
<% if (group) { %></fieldset>
<% } } -%>
