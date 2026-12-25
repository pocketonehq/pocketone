<p>Delete all logs (<%= require('api').num(data.total) %>)? This can't be undone.</p>
<%- require('ui').confirm({ label: 'Delete all logs', icon: 'trash-2', danger: true, cancel: '/_/logs/settings' }) %>
