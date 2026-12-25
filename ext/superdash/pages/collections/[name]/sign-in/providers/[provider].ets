<% const { href } = require('../../../_private/records'); const { c, name, isNew, values, errors } = data, ui = require('ui') -%>
<%- include('problem') %>
<% if (data.move) { const { from, to, linked, filter, secret, confirm } = data.move -%>
<div role="alert">
<p>Change the server from <strong><%= from %></strong> to <strong><%= to %></strong>? Nothing is saved yet.</p>
<p><%= linked === 1 ? '1 account is' : `${linked} accounts are` %> linked by an id from <%= from %>. If <%= to %> isn't the same provider, <a href="<%= href({ name: '_externalAuths' }) %>?q=<%= encodeURIComponent(filter) %>">delete those links</a>, or people may sign in to someone else's account.</p>
<% if (secret) { %><p>Type the client secret again below. It isn't sent back to this page.</p><% } -%>
<%- include('confirm', { form: 'edit', value: confirm, button: 'Save and change the server' }) %>
</div>
<% } -%>
<p>Register this redirect URL with the provider: <%- ui.copy(ctx.app.settings().meta.appURL.replace(/\/$/, '') + '/api/oauth2-redirect') %></p>
<form method="post" class="settings" id="edit" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values, errors }) %>
<%- ui.buttons(ui.button({ label: isNew ? 'Add provider' : 'Save', primary: true }), isNew ? '' : ui.button({ label: 'Remove provider', icon: 'trash-2', href: href(c, 'sign-in', 'providers', name, 'delete') })) %>
</form>
