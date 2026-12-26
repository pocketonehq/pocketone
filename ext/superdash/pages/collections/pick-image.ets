<% const { all, c, q, pictures, page, last } = data, ui = require('ui') -%>
<% if (!c) { -%>
<p>No collection has a file field that isn't protected, so there are no pictures to choose from.</p>
<% } else { -%>
<%- ui.search({ value: q, label: 'Search ' + c.name },
  ui.select({ name: 'from', 'aria-label': 'Collection', value: c.id, options: all.map((x) => ({ value: x.id, label: x.name })) }),
  last > 1 ? ui.html(`<span class="pager">${page > 1 ? ui.button({ label: 'Previous', name: 'page', value: page - 1 }) : ''} <small>Page ${page} of ${last}</small> ${page < last ? ui.button({ label: 'Next', name: 'page', value: page + 1 }) : ''}</span>`) : '') %>
<% if (data.problem) { %><p class="wrong" role="alert">That search isn't a filter PocketBase understands.</p>
<% } else if (!pictures.length) { %><%- ui.empty({ title: 'No pictures here.', icon: 'image-off' }) %><% } -%>
<ul>
<% for (const p of pictures) { -%>
<li><button type="button" data-image="<%= p.url %>" title="<%= p.name %>"><img src="<%= p.thumb || p.url %>" alt="<%= p.name %>" loading="lazy"></button>
<% for (const size of p.sizes) { %><button type="button" data-image="<%= p.url %>?thumb=<%= encodeURIComponent(size) %>" aria-label="<%= p.name %> at <%= size %>"><%= size %></button> <% } %></li>
<% } -%>
</ul>
<p class="help">Not there yet? <a href="<%= require('./_private/records').href(c, 'new') %>" target="_blank">Add a record to <%= c.name %></a> with the picture, then search for it.</p>
<% } -%>
