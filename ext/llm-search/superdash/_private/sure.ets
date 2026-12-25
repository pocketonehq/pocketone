<%# data.question, asked before a source is replaced. Sending the form again with the same name is the answer. %>
<% if (data.question) { %><p class="err" role="alert"><%= data.question %></p><input type="hidden" name="sure" value="<%= name %>"><% } -%>
