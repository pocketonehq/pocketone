{{template "top" .}}
{{with .Item}}<h1>{{.Label}}</h1>
<nav class="tabs" aria-label="{{.Label}}"><ul>
{{range .Tabs}}<li><a href="{{.Path}}"{{with .Current}} aria-current="{{.}}"{{end}}>{{.Label}}</a></li>
{{end}}</ul></nav>
{{if or $.Error (not $.OnTab)}}<h2>{{template "crumbs" $}}</h2>{{end}}
{{else}}<h1>{{template "crumbs" .}}</h1>
{{end}}{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{else}}{{.Body}}{{end}}
{{template "bottom" .}}
