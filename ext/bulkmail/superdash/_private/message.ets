<%# A rendered message: message (to, from, subject, text), href, the address of its HTML, and a note above it. %>
<% const ui = require('ui') -%>
<%- ui.list([['Subject', ui.html('<strong>' + ui.escape(message.subject) + '</strong>')], ['From', message.from], ['To', message.to]]) %>
<iframe class="message" title="The message" sandbox="allow-popups allow-popups-to-escape-sandbox" src="<%= href %>"></iframe>
<%- ui.toolbar(ui.muted(note), ui.spacer, ui.link('Open it in a new tab', href, { target: '_blank', rel: 'noopener' })) %>
<%- ui.details('Text version', ui.html('<pre>' + ui.escape(message.text) + '</pre>')) %>
