<%# The button that saves what the page asks about, outside its form (form is its id). It sends the print of what was asked. -%>
<%# Enter in an input presses the form's first button, which has to be one that asks -%>
<button class="unseen" form="<%= form %>" tabindex="-1" aria-hidden="true">Save</button>
<div class="bar"><button class="primary" form="<%= form %>" name="confirm" value="<%= value %>"><%= button %></button></div>
