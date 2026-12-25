<%
const ui = require('ui')
const part = (...keys) => include('inputs', { fields: data.fields.filter((f) => keys.includes(f.key)), values: data.values, errors: data.errors })
-%>
<p>Uploaded files are kept <% if (data.inS3) { %>in S3 storage<% } else { %>on the app's disk<% } %>. The disk is faster, and easier to manage and back up. S3-compatible storage is for when the disk is too small.</p>
<div role="note" class="warn">Changing this doesn't move the files the app has already. Copy them from <% if (data.inS3) { %><strong>S3 storage</strong> to <strong>the app's disk</strong><% } else { %><strong>the app's disk</strong> to <strong>S3 storage</strong><% } %> yourself, with a tool such as <a href="https://github.com/rclone/rclone" target="_blank" rel="noopener noreferrer">rclone</a> or <a href="https://github.com/peak/s5cmd" target="_blank" rel="noopener noreferrer">s5cmd</a>.</div>
<%- include('problem') %>
<form method="post" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<fieldset><legend>S3 storage</legend>
<%- part(...data.fields.map((f) => f.key)) %>
</fieldset>
<%- include('result') %>
<%- ui.buttons(
  ui.button({ label: 'Save', primary: true }),
  data.inS3 ? ui.button({ label: 'Test the connection', icon: 'plug-zap', name: 'action', value: 'test', 'data-stay': true, 'data-show-if': 's3.enabled' }) : '') %>
</form>
<% if (!data.problem) { %><script src="<%= asset('/storage/test.js') %>" defer></script><% } -%>
