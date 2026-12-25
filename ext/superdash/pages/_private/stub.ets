<%# A page that isn't built yet. about: what it's for; has: what it will hold; now: optional, the PocketBase page that does it for now. %>
<p><%= about %></p>
<p><strong>This page isn't built yet.</strong> It will have:</p>
<ul>
<% for (const line of has) { -%>
<li><%= line %></li>
<% } -%>
</ul>
<% if (locals.now) { -%>
<p>For now, use <a href="<%= locals.now %>">the page in PocketBase's dashboard</a>.</p>
<% } -%>
