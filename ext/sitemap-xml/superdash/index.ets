<% const ui = require('ui') -%>
<%- include('settings') %>
<h2>The file as it's served</h2>
<% if (data.file.text) { -%>
<%- ui.code(data.file.text) %>
<% if (data.file.cut) { %><p><small>This is the start of it. <a href="/sitemap.xml">Open /sitemap.xml</a> for the rest.</small></p><% } -%>
<% } else if (data.file.status === 404) { -%>
<div role="note">There's no /sitemap.xml now: it has no page to list. That's also so while the app is in dev mode or robots.txt keeps it out of search.</div>
<% } else { -%>
<%- ui.notice('warn', `/sitemap.xml answers ${data.file.status} now.`) %>
<% } -%>
