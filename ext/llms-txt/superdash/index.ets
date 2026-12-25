<% const ui = require('ui') -%>
<%- include('settings') %>
<h2>The file as it's served</h2>
<% if (data.file.text) { -%>
<%- ui.code(data.file.text) %>
<% if (data.file.cut) { %><p><small>This is the start of it. <a href="/llms.txt">Open /llms.txt</a> for the rest.</small></p><% } -%>
<% } else { -%>
<%- ui.notice('warn', `/llms.txt answers ${data.file.status} now.`) %>
<% } -%>
