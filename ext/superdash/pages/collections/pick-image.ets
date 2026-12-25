<% const { all, c, q, pictures, page, last } = data -%>
<% if (!c) { -%>
<p>No collection has a file field that isn't protected, so there are no pictures to choose from.</p>
<% } else { -%>
<form class="bar" role="search">
<select name="from" aria-label="Collection"><% for (const x of all) { %><option value="<%= x.id %>"<% if (x === c) { %> selected<% } %>><%= x.name %></option><% } %></select>
<input type="search" name="q" value="<%= q %>" placeholder="Search <%= c.name %>" aria-label="Search <%= c.name %>"><button>Search</button>
<a class="button" href="<%= require('./_private/records').href(c, 'new') %>" target="_blank">New record</a>
<% if (last > 1) { -%>
<span class="pager"><% if (page > 1) { %><button name="page" value="<%= page - 1 %>">Previous</button><% } %> <span class="muted">Page <%= page %> of <%= last %></span> <% if (page < last) { %><button name="page" value="<%= page + 1 %>">Next</button><% } %></span>
<% } -%>
</form>
<% if (data.problem) { %><p class="wrong" role="alert">That search isn't a filter PocketBase understands.</p>
<% } else if (!pictures.length) { %><p class="muted">No pictures here.</p><% } -%>
<ul>
<% for (const p of pictures) { -%>
<li><button type="button" data-image="<%= p.url %>" title="<%= p.name %>"><img src="<%= p.thumb || p.url %>" alt="<%= p.name %>" loading="lazy"></button>
<% for (const size of p.sizes) { %><button type="button" data-image="<%= p.url %>?thumb=<%= encodeURIComponent(size) %>" aria-label="<%= p.name %> at <%= size %>"><%= size %></button> <% } %></li>
<% } -%>
</ul>
<% } -%>
