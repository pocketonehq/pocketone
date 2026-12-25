<%# data.question, asked before a source is replaced. Sending the form again with the same name is the answer. %>
<% if (data.question) { %><div role="alert"><%= data.question %></div><input type="hidden" name="sure" value="<%= name %>"><% } -%>
