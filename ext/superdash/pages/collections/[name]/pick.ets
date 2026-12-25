<%- include('options', { ...data, chosen: [] }) %>
<% if (!data.rows.length) { %><p class="help">Nothing found.</p><% } else if (data.more > 0) { %><p class="help">And <%= data.more %> more: search for the one you want.</p><% } %>
