<% const { campaignHref } = require('../../_private/mail') -%>
<%- include('campaign') %>
<% if (data.message) { -%>
<p>The message as the first recipient would get it.</p>
<%- include('message', { message: data.message, href: campaignHref(data.c.id, 'message') }) %>
<% } -%>
<h2>Send a test</h2>
<form method="post" class="settings">
<label for="to">Test address</label>
<input id="to" name="to" value="<%= data.to %>" placeholder="<%= data.mine %>" aria-describedby="to-help">
<p class="muted help" id="to-help">Empty sends it to you. Separate several with commas.</p>
<div class="bar"><button>Send test</button></div>
</form>
