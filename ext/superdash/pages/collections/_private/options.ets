<%# Records to choose for a relation. to: their collection; rows; name, type and chosen: the inputs. %>
<% const R = require('./records') -%>
<% for (const r of rows) { -%>
<label class="check"><input type="<%= type %>" name="<%= name %>" value="<%= r.id %>"<% if (chosen.includes(r.id)) { %> checked<% } %>> <span><%= R.label(to, r) %> <a href="<%= R.recordHref(to, r.id) %>" target="_blank" title="Open it in a new tab"><small><%= r.id %></small></a></span></label>
<% } -%>
