<%
const { status, message } = ctx.error
meta('title', status === 404 ? 'Not found' : 'Something went wrong')
-%>
<p class="err" role="alert"><%= status === 404 ? "There's no such page, or your account can't open it." : status >= 500 ? "This page couldn't be shown. The app's log says why." : message %></p>
