<% const { count } = require('api'), ui = require('ui'); const { grants } = require('billing'); const { sku, having } = data -%>
<%- include('problem') %>
<p>Delete the SKU <strong><%= sku.key %></strong>? It can't be bought any more, and this can't be undone.</p>
<% if (having) { -%>
<%- ui.notice('warn', `${count(having, "item that hasn't ended has", "items that haven't ended have")} this SKU.${grants(sku.grants) ? ` Whoever has one stops getting what it grants (${grants(sku.grants)} for each unit).` : ''} Subscriptions aren't cancelled, so they're still charged.`) %>
<% } -%>
<p>To stop selling it and leave buyers alone, turn off <strong>On sale</strong> instead.<% if (data.prices) { %> Its prices at the processors aren't deleted with it.<% } %></p>
<%- ui.confirm({ label: 'Delete SKU', icon: 'trash-2', danger: true, cancel: data.back }) %>
