<%
const ui = require('ui'), { inS3 } = data
const inputs = (fields) => include('inputs', { fields, values: data.values, errors: data.errors })
-%>
<link rel="stylesheet" href="<%= asset('/storage/storage.css') %>">
<%- ui.lead(`Uploaded files are kept ${inS3 ? 'in S3 storage' : "on the app's disk"}. The disk is faster and easier to back up; S3-compatible storage is for when the disk is too small.`) %>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- inputs(data.fields.slice(0, 1)) %>
<div role="note" class="warn moving to-<%= inS3 ? 'disk' : 's3' %>">The files the app has already don't move. Copy them from <% if (inS3) { %><strong>S3 storage</strong> to <strong>the app's disk</strong><% } else { %><strong>the app's disk</strong> to <strong>S3 storage</strong><% } %> yourself, with a tool such as <a href="https://github.com/rclone/rclone" target="_blank" rel="noopener noreferrer">rclone</a> or <a href="https://github.com/peak/s5cmd" target="_blank" rel="noopener noreferrer">s5cmd</a>.</div>
<%- inputs(data.fields.slice(1)) %>
<%- include('result') %>
<%- ui.buttons(
  ui.button({ label: 'Save', primary: true }),
  inS3 ? ui.button({ label: 'Test the connection', icon: 'plug-zap', name: 'action', value: 'test', 'data-stay': true, 'data-show-if': 's3.enabled' }) : '') %>
</form>
<% if (!data.problem) { %><script src="<%= asset('/storage/test.js') %>" defer></script><% } -%>
