<%# The address a test goes to, and its button: to, mine. %>
<% const ui = require('ui') -%>
<div class="inline">
<%- ui.input({ label: 'Send a test to', name: 'to', value: to, placeholder: mine }) %>
<%- ui.button({ label: 'Send test', icon: 'send', name: 'action', value: 'test' }) %>
</div>
<p class="help">Leave it empty to send it to yourself. Separate several addresses with commas.</p>
