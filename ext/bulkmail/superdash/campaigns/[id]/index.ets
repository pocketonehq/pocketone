<% const { fields, values, errors } = data, ui = require('ui'), { campaignHref } = require('../../_private/mail'), inputs = (...keys) => include('inputs', { fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<%- include('campaign') %>
<form method="post" data-unsaved class="write">
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset<% if (data.locked) { %> disabled<% } %>>
<%- inputs('subject', 'html') %>
<details>
<summary>What you can put in the message</summary>
<%- ui.list([
  [ui.mono('{{record.name}}'), "The reader's own name. Any field of their record works."],
  [ui.mono('{{if record.name}}…{{else}}…{{end}}'), 'One text or another.'],
  [ui.mono('{{promo}}'), 'A variable of this campaign, set below.'],
  [ui.mono('{{campaign.name}}') , "The campaign's name."],
  [ui.mono('{{topic}}'), 'The topic.'],
  [ui.mono('{{unsubscribe_url}}'), 'The link to unsubscribe from the topic. The footer has it already.'],
  [ui.mono('{{settings_url}}'), "The page where readers choose their topics. It's in the footer too."],
]) %>
</details>
<details<% if (errors.variables) { %> open<% } %>>
<summary>Variables<% if (values.rows.length) { %> <span class="muted"><%= values.rows.map((r) => r.name).join(', ') %></span><% } %></summary>
<div id="variables">
<% if (errors.variables) { %><p class="wrong"><%= errors.variables %></p><% } -%>
<p class="muted">Values every reader gets alike. An SQL one is a read-only query, such as <code>SELECT COUNT(*) AS value FROM users</code>, that runs once when sending starts. To remove one, clear its name and value.</p>
<% for (const [i, v] of [...values.rows, { name: '', type: 'text', value: '' }].entries()) { -%>
<fieldset class="variable"><legend class="unseen"><%= v.name || 'New variable' %></legend>
<div class="variable-head">
<%- ui.input({ label: 'Name', name: 'var_name', id: 'var-name-' + i, value: v.name, placeholder: 'promo', autocomplete: 'off', spellcheck: 'false' }) %>
<%- ui.select({ label: 'Type', name: 'var_type', id: 'var-type-' + i, value: v.type, options: [{ value: 'text', label: 'Text' }, { value: 'number', label: 'Number' }, { value: 'sql', label: 'SQL' }, { value: 'json', label: 'JSON' }] }) %>
</div>
<%- ui.textarea({ label: 'Value', name: 'var_value', id: 'var-value-' + i, value: v.value, rows: 1, spellcheck: 'false' }) %>
</fieldset>
<% } -%>
<%- ui.button({ label: 'Another variable', icon: 'plus', small: true, type: 'button', 'data-more': '.variable', hidden: true }) %>
</div>
</details>
<fieldset><legend>Name and topic</legend>
<%- inputs('name') %>
<%- include('topic', { fields, values, errors }) %>
</fieldset>
<%- ui.buttons(
  data.draft ? ui.button({ label: 'Next: audience', primary: true, name: 'action', value: 'next' }) : '',
  ui.button({ label: 'Save', primary: !data.draft }),
  ui.button({ label: 'Save and preview', icon: 'eye', name: 'action', value: 'preview', 'data-then': true })) %>
</fieldset>
</form>
<a hidden data-panel="wide" data-open="preview" href="<%= campaignHref(data.c.id, 'preview') %>">Preview</a>
<%- include('code') %>
