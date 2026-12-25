<%# A rendered message: message (to, from, subject, text), and href, the page that shows its HTML ('' when a button opens it). %>
<div class="scroll"><table><tbody>
<tr><th scope="row">Subject</th><td><%= message.subject %></td></tr>
<tr><th scope="row">To</th><td><%= message.to %></td></tr>
<tr><th scope="row">From</th><td><%= message.from %></td></tr>
</tbody></table></div>
<% if (href) { %><p><a class="button" href="<%= href %>" target="_blank" rel="noopener">Open the message in a new tab</a></p><% } -%>
<details><summary>Text version</summary><pre><%= message.text %></pre></details>
