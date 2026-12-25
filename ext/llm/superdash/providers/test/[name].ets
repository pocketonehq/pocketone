<%- include('result') %>
<%- require('ui').confirm({ label: 'Test' + (data.result ? ' again' : ''), icon: 'plug-zap', cancel: '/_/llm/providers', cancelLabel: 'Back to providers' }) %>
