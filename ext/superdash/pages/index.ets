<% const ui = require('ui'), { todo, cards, items } = data -%>
<% meta('title', 'Welcome to ' + ctx.app.settings().meta.appName) -%>
<link rel="stylesheet" href="<%= asset('/home.css') %>">
<div class="home">
<% if (todo.length) { -%>
<section class="todo" aria-labelledby="todo">
<h2 id="todo">To do</h2>
<ul>
<% for (const t of todo) { %><li><%- ui.buttons(ui.icon('circle'), t.href ? ui.link(t.title, t.href) : t.title, ui.muted(t.content)) %></li>
<% } -%>
</ul>
</section>
<% } -%>
<% if (cards.length) { -%>
<div class="cards">
<% for (const c of cards) { -%>
<div<% if (c.wide) { %> class="wide"<% } %>><%- ui.card(c.href ? ui.link(c.title, c.href) : c.title, c.content) %></div>
<% } -%>
</div>
<% } else if (items.length) { -%>
<div class="cards">
<% for (const i of items) { -%>
<article>
<h2><%- i.icon %> <a href="<%= i.tabs[0].href %>"><%= i.label %></a></h2>
<% if (i.tabs.length > 1) { -%>
<ul>
<% for (const t of i.tabs) { %><li><a href="<%= t.href %>"><%= t.label %></a></li>
<% } -%>
</ul>
<% } -%>
</article>
<% } -%>
</div>
<% } else if (!todo.length) { -%>
<%- ui.empty({ title: "There's nothing here for your account yet.", icon: 'inbox' }) %>
<% } -%>
</div>
