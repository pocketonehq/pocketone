<%- include('settings') %>
<h2>The file as it's served</h2>
<% if (data.file.text) { -%>
<pre><%= data.file.text %></pre>
<% if (data.file.cut) { %><p class="muted">This is the start of it. <a href="/llms.txt">Open /llms.txt</a> for the rest.</p><% } -%>
<% } else { -%>
<p class="muted">/llms.txt answers <%= data.file.status %> now.</p>
<% } -%>
