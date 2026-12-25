<%# Which buckets to search: buckets, and picked, the names ticked. %>
<fieldset class="group"><legend>Buckets to search. Tick none for all of them.</legend>
<div class="choices">
<% for (const b of buckets) { -%>
<label class="check"><input type="checkbox" name="bucket" value="<%= b.name %>"<% if (picked.includes(b.name)) { %> checked<% } %>> <%= b.title || b.name %></label>
<% } -%>
</div></fieldset>
