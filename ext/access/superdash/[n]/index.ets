<% slot('actions', () => { %><%- require('ui').menu({ label: 'More', icon: 'ellipsis' }, require('ui').button({ label: 'Remove', icon: 'trash-2', danger: true, href: `/_/access/${ctx.params.n}/remove` })) %><% }) -%>
<%- include('permission', { button: 'Save' }) %>
