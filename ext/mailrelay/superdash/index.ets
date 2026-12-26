<% const { active, send, address, perMinute, daily, sentToday } = data.relay, ui = require('ui') -%>
<% if (active) { -%>
<p>SMTP is off, so the host sends this app's mail as <strong><%= address %></strong>. To send it yourself, turn on SMTP in <a href="/_/mail/">Sender and server</a>.</p>
<% } else if (!send) { -%>
<p>The host doesn't send mail for this app.
<% if (ctx.app.settings().smtp.enabled) { %>It goes through the app's own SMTP server.<% } else { %><strong>Its mail isn't sent.</strong> Turn on SMTP in <a href="/_/mail/">Sender and server</a> to send it.<% } %></p>
<% } else { -%>
<p>This app's mail goes through its own SMTP server. With SMTP off in <a href="/_/mail/">Sender and server</a>, the host sends it as <strong><%= address %></strong>.</p>
<% } -%>
<% if (send) { -%>
<%- ui.stats(ui.stat('Sent by the host today', `${sentToday} of ${daily}`), ui.stat('Messages a minute', `up to ${perMinute}`)) %>
<%- ui.details('How the limits work', ui.html("<p>A message counts once, whatever its number of recipients. The day starts at midnight UTC. Past a limit, mail is refused. Only the host can change the limits.</p>")) %>
<% } -%>
