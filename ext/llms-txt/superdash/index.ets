<% const ui = require('ui'), { text, cut, status } = data.file -%>
<%- include('settings', { view: !!text }) %>
<% if (text) { -%>
<details><summary>The file as it's served</summary>
<%- ui.code(text) %>
<% if (cut) { %><p><small>This is the start of it. <a href="/llms.txt" target="_blank">Open /llms.txt</a> for the rest.</small></p><% } -%>
</details>
<% } else { -%>
<%- ui.notice('warn', `/llms.txt answers ${status} now.`) %>
<% } -%>
