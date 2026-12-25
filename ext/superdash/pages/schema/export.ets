<link rel="stylesheet" href="<%= asset('/schema/schema.css') %>">
<p>The app's collections as JSON, without their records. You can import it in another app. OAuth2 providers are left out.</p>
<form class="export">
<input type="hidden" name="pick" value="1">
<fieldset class="group"><legend>Collections</legend>
<label class="check" hidden><input type="checkbox" data-all> Select all</label>
<div class="picks">
<% for (const c of data.collections) { -%>
<label class="check"><input type="checkbox" name="id" value="<%= c.id %>"<% if (data.picked.includes(c.id)) { %> checked<% } %>> <%= c.name %></label>
<% } -%>
</div></fieldset>
<div class="bar"><button data-show>Show the chosen ones</button> <button type="button" data-copy-from="json">Copy</button> <button class="primary" name="download" value="1">Download as JSON</button></div>
</form>
<pre id="json" tabindex="0" aria-label="Collections as JSON"><%= data.json %></pre>
<script src="<%= asset('/schema/export.js') %>" defer></script>
