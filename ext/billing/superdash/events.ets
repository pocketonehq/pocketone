<% const { count } = require('api'); const { errors, processor } = data -%>
<form class="bar">
<select name="processor" aria-label="Processor"><option value="">Any processor</option><% for (const p of data.options) { %><option value="<%= p.name %>"<% if (p.name === processor) { %> selected<% } %>><%= p.title || p.name %></option><% } %></select>
<label class="check"><input type="checkbox" name="errors"<% if (errors) { %> checked<% } %>> Errors only</label>
<button>Show</button>
</form>
<% if (data.total) { %><p class="muted"><%= count(data.total, 'event') %></p><% } -%>
<%- include('events', { rows: data.rows, none: errors || processor ? 'No events match.' : 'No webhook events yet.' }) %>
<%- include('pager', { page: data.page, last: data.last }) %>
