{{template "head" .}}
<main class="card signin">
<h1>{{.AppName}}</h1>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{else}}<p class="done" role="status">{{.Notice}}</p>{{end}}
{{if .Resend}}<form method="post" action="/_/login/confirm-verification">
<input type="hidden" name="token" value="{{.Token}}"><input type="hidden" name="resend" value="1">
<button>Email me a new link</button>
</form>{{end}}
{{if .Forgot}}<p class="links"><a href="/_/login/forgot">Ask for a new link</a></p>{{end}}
{{if .SignIn}}<p class="links"><a href="/_/">Sign in to the dashboard</a></p>{{end}}
</main>
{{template "foot" .}}
