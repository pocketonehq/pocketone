<link rel="stylesheet" href="<%= asset('/collections/sign-in.css') %>">
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<input type="hidden" name="was" value="<%= data.was %>">
<%- include('inputs', { fields: data.fields, values: data.values, errors: data.errors }) %>
<p class="muted help">These are filled in, in the subject and the message. {RECORD:*} is any field of the account, such as {RECORD:email}.</p>
<div class="placeholders"><% for (const p of data.placeholders) { %><span><code><%= p %></code> <button type="button" data-copy="<%= p %>" aria-label="Copy <%= p %>">Copy</button></span><% } %></div>
<div class="bar"><button class="primary">Save</button></div>
</form>
<h2>Send a test</h2>
<form method="post" class="settings">
<label for="to">To</label>
<input type="email" id="to" name="to" value="<%= data.to %>" required>
<p class="muted help">It sends the email as it's saved, with made-up values.</p>
<%- include('result') %>
<div class="bar"><button name="action" value="test" data-stay>Send test email</button></div>
</form>
<%- include('code') %>
