<% const ui = require('ui'), { text, cut, status } = data.file -%>
<%- include('settings', { view: !!text }) %>
<% if (text) { -%>
<details><summary>The file as it's served</summary>
<%- ui.code(text) %>
<% if (cut) { %><p><small>This is the start of it. <a href="/sitemap.xml" target="_blank">Open /sitemap.xml</a> for the rest.</small></p><% } -%>
</details>
<% } else if (status === 404) { -%>
<p class="muted">There's no /sitemap.xml now: it has no page to list. That's also so while the app is in dev mode or robots.txt keeps it out of search.</p>
<% } else { -%>
<%- ui.notice('warn', `/sitemap.xml answers ${status} now.`) %>
<% } -%>
