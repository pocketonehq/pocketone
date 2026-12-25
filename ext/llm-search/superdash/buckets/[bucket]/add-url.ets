<% const kinds = [['', 'Ask its server', 'It\'s a repository when the server says so, and a web page otherwise.'], ['git', 'Git repository', "Its default branch's text files and recent commits (no binaries, lockfiles, node_modules or vendor)."], ['page', 'Web page', "One document: the page's text (HTML as Markdown)."]] -%>
<%- include('problem') %>
<form method="post" class="settings" data-unsaved>
<label for="url">Address</label>
<input id="url" name="url" type="url" required value="<%= data.url %>" placeholder="https://pocketone.dev/llms.txt or https://github.com/owner/repo" data-detect="/_/llm-search/detect">
<fieldset class="group"><legend>Read it as</legend>
<p class="muted help" data-detected role="status"></p>
<% for (const [value, label, help] of kinds) { -%>
<label class="check"><input type="radio" name="kind" value="<%= value %>"<% if (data.kind === value) { %> checked<% } %>> <%= label %></label><p class="muted help"><%= help %></p>
<% } -%>
</fieldset>
<label for="every">Read it again</label>
<select id="every" name="every">
<% for (const [value, label] of [['', 'Only when I refresh it'], ['hour', 'Every hour'], ['day', 'Every day'], ['week', 'Every week']]) { %><option value="<%= value %>"<% if (data.every === value) { %> selected<% } %>><%= label %></option><% } %>
</select>
<%- include('sure', { name: data.url }) %>
<button class="primary"><%= data.question ? 'Replace' : 'Add' %></button>
</form>
<script src="<%= asset('/llm-search/add.js') %>" defer></script>
