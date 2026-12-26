<p>This asks <strong><%= data.provider.name %></strong> whether its saved key works.</p>
<%- include('result') %>
<%- require('ui').confirm({ label: 'Test' + (data.result ? ' again' : ''), icon: 'plug-zap', cancel: '/_/llm/providers', cancelLabel: data.result ? 'Close' : 'Cancel' }) %>
