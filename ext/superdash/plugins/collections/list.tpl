{{range .}}{{if .Rows}}{{with .Heading}}<h2>{{.}}</h2>{{end}}
<div class="scroll"><table>
<thead><tr><th scope="col">Name</th><th scope="col">Type</th></tr></thead>
<tbody>
{{range .Rows}}<tr><td><a href="/_/collections/{{.Name}}">{{.Name}}</a></td><td>{{.Type}}</td></tr>
{{end}}</tbody></table></div>{{end}}{{end}}
