<% if (data.problem) { %><p class="err" role="alert"><%= data.problem %></p><% } -%>
<% if (data.token) { -%>
<p>This token signs in as <strong><%= data.name %></strong> for <%= data.minutes %> minutes. It isn't shown again.</p>
<textarea class="code" rows="4" readonly aria-label="Token"><%= data.token %></textarea>
<p><button type="button" data-copy="<%= data.token %>">Copy</button></p>
<p>With the JavaScript SDK:</p>
<pre>pb.authStore.save(token, null)</pre>
<% } else { -%>
<p>Makes a token that signs in to the app's API as <strong><%= data.name %></strong>, without their password. It can't be renewed. "Sign out everywhere" ends it early.</p>
<form method="post" class="settings">
<label for="minutes">Minutes it lasts</label>
<input type="number" min="0.1" step="any" id="minutes" name="minutes" value="<%= data.minutes %>" required>
<button class="primary">Make token</button>
</form>
<% } -%>
