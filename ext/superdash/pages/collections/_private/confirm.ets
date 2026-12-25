<%# The button that saves what the page asks about, outside its form (form is its id). It sends the print of what was asked. -%>
<%# Enter in an input presses the form's first button, which has to be one that asks -%>
<button class="unseen" form="<%= form %>" tabindex="-1" aria-hidden="true">Save</button>
<%- require('ui').buttons(require('ui').button({ label: button, primary: true, form, name: 'confirm', value })) %>
