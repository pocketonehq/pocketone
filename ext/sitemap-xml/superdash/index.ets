<%- include('settings') %>
<h2>The file as it's served</h2>
<% if (data.file.text) { -%>
<pre><%= data.file.text %></pre>
<% if (data.file.cut) { %><p class="muted">This is the start of it. <a href="/sitemap.xml">Open /sitemap.xml</a> for the rest.</p><% } -%>
<% } else if (data.file.status === 404) { -%>
<p class="muted">There's no /sitemap.xml now: it has no page to list. That's also so while the app is in dev mode or robots.txt keeps it out of search.</p>
<% } else { -%>
<p class="muted">/sitemap.xml answers <%= data.file.status %> now.</p>
<% } -%>
