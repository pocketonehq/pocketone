{{template "top" .}}
<h1>{{.Title}}</h1>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{else}}{{.Body}}{{end}}
{{template "bottom" .}}
