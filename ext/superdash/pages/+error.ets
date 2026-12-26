<%
const { status, message } = ctx.error
meta('title', status === 404 ? 'Not found' : 'Something went wrong')
-%>
<%- require('ui').notice('bad', status === 404 ? "There's no such page, or your account can't open it." : status >= 500 ? "This page couldn't be shown. The app's logs (System > Logs) say why." : message) %>
