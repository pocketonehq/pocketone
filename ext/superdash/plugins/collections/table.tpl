<p class="muted">{{.Count}}</p>
{{if .Rows}}<div class="scroll"><table>
<thead><tr>{{range .Columns}}<th scope="col">{{.}}</th>{{end}}</tr></thead>
<tbody>
{{range .Rows}}<tr>{{range .}}<td>{{.}}</td>{{end}}</tr>
{{end}}</tbody></table></div>{{end}}
<p><strong>Working with records isn't built yet.</strong> This page will have:</p>
<ul><li>Search, filter and sort, and every page of records</li>
{{if not .View}}<li>Add, edit, duplicate and delete records, with their files</li>
{{end}}{{if .Auth}}<li>Sign in as one of these accounts</li>
{{end}}</ul>
<p>For now, use <a href="/_classic/#/collections?collection={{.Name}}">the page in PocketBase's dashboard</a>.</p>
