<h2>Login</h2>

<% if (data.mfa) { %>
<%- include('mfa.ets') %>
<% } else { %>
<hr />
<%- include('anonymous.ets') %>

<hr />
<%- include('password.ets') %>

<hr />
<%- include('otp.ets') %>

<hr />
<%- include('oauth2.ets') %>

<hr />
<%- include('mfa.ets') %>
<% } %>
