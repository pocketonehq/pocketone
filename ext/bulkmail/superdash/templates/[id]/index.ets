<%- include('template') %>
<p>Code sends it, usually from a hook in <code>pb_hooks</code>:</p>
<pre>$bulkmail.send(<%= JSON.stringify(data.t.name) %>, {
  to: e.record,           // or "ann@example.com", or { collection: "users", filter: "team = {:t}", params: { t } }
  key: e.record.id,       // once for each key and address
  vars: { name: "..." },  // {{name}} in the subject and body
  hold: "10m",            // optional: time to cancel a mistake
})</pre>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<div class="bar"><button class="primary">Save</button></div>
</form>
