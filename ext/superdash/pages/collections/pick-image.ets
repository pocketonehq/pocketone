<% const { all, c, q, pictures, page, last } = data, ui = require('ui') -%>
<% if (!c) { -%>
<p>No collection has a file field that isn't protected, so there are no pictures to choose from.</p>
<% } else { -%>
<form class="bar" role="search">
<%- ui.select({ name: 'from', 'aria-label': 'Collection', value: c.id, options: all.map((x) => ({ value: x.id, label: x.name })) }) %>
<%- ui.input({ type: 'search', name: 'q', value: q, placeholder: 'Search ' + c.name, 'aria-label': 'Search ' + c.name }) %><%- ui.button({ label: 'Search', icon: 'search' }) %>
<%- ui.button({ label: 'New record', icon: 'plus', href: require('./_private/records').href(c, 'new'), target: '_blank' }) %>
<% if (last > 1) { -%>
<span class="pager"><% if (page > 1) { %><%- ui.button({ label: 'Previous', name: 'page', value: page - 1 }) %><% } %> <small>Page <%= page %> of <%= last %></small> <% if (page < last) { %><%- ui.button({ label: 'Next', name: 'page', value: page + 1 }) %><% } %></span>
<% } -%>
</form>
<% if (data.problem) { %><p class="wrong" role="alert">That search isn't a filter PocketBase understands.</p>
<% } else if (!pictures.length) { %><%- ui.empty({ title: 'No pictures here.', icon: 'image-off' }) %><% } -%>
<ul>
<% for (const p of pictures) { -%>
<li><button type="button" data-image="<%= p.url %>" title="<%= p.name %>"><img src="<%= p.thumb || p.url %>" alt="<%= p.name %>" loading="lazy"></button>
<% for (const size of p.sizes) { %><button type="button" data-image="<%= p.url %>?thumb=<%= encodeURIComponent(size) %>" aria-label="<%= p.name %> at <%= size %>"><%= size %></button> <% } %></li>
<% } -%>
</ul>
<% } -%>
