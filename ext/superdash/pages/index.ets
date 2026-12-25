<% const d = require('./_private/superdash').dashboard(ctx) -%>
<h1>Dashboard</h1>
<p>You're signed in as <%= d.account %>.</p>
<% if (!d.sidebar.length) { -%>
<p class="muted">There's nothing here for your account yet.</p>
<% } -%>
