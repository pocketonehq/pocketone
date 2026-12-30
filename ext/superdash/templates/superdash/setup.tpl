{{template "head" .}}
<h1>Set up {{.AppName}}</h1>
<p class="muted">Create the first superuser, who can see and change everything in the app.</p>
{{if .Error}}<p class="err" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="/_/login/pbinstall">
<input type="hidden" name="token" value="{{.Token}}">
<label for="email">Email</label>
<input id="email" name="email" type="email" value="{{.Identity}}" autocomplete="username" required autofocus{{if .Errors.email}} aria-invalid="true" aria-describedby="email-error"{{end}}>
{{with .Errors.email}}<p class="wrong" id="email-error">{{.}}</p>{{end}}
{{template "new-password" .}}
<p class="help">Use at least 10 characters.</p>
<button class="primary">Create superuser and sign in</button>
</form>
<details>
<summary>Start from a backup instead</summary>
<p>Everything in the app is replaced with what's in the backup. What's in the file isn't checked. Upload only backups from a source you trust.</p>
<form method="post" action="/_/login/pbinstall/backup" enctype="multipart/form-data" data-upload="/_/login/pbinstall/parts">
<input type="hidden" name="token" value="{{.Token}}">
<label for="file">Backup, a .zip file</label>
<input id="file" name="file" type="file" accept="application/zip,.zip" required>
<label class="check"><input type="checkbox" required> I trust this file</label>
<div data-progress hidden><progress aria-label="Uploaded"></progress> <span></span></div>
<button>Upload and restore</button>
</form>
</details>
<script src="/_/upload.js" defer></script>
{{template "foot" .}}
