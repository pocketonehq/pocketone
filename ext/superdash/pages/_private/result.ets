<%# How a button that keeps you on the page went: data.result, { ok, message }. A button with data-stay fills it in without a reload. %>
<div data-result role="status"><% if (data.result) { %><p class="<%= data.result.ok ? 'done' : 'err' %>"><%= data.result.message || (data.result.ok ? 'It works.' : "It doesn't work.") %></p><% } %></div>
