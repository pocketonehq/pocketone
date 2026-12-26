<%# The inputs of what mail is about: fields, values, errors. %>
<% const only = (...keys) => ({ fields: fields.filter((f) => keys.includes(f.key)), values, errors }) -%>
<div class="topic">
<%- include('inputs', only('topic')) %>
<p class="help for-topic">Readers can unsubscribe from one topic and keep the others.</p>
<p class="help for-notice">Only for changes to someone's account or subscription, such as a billing change. It has no unsubscribe link, and reaches people who unsubscribed too. Offers and announcements need a topic.</p>
<div class="for-new"><%- include('inputs', only('new_topic')) %></div>
</div>
