<%# Which buckets to search: buckets, and picked, the names ticked. %>
<%- require('ui').radios({ label: 'Buckets to search. Tick none for all of them.', name: 'bucket', many: true, value: picked, options: buckets.map((b) => ({ value: b.name, label: b.title || b.name })) }) %>
