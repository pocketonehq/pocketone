# JavaScript API examples

Examples for the [JavaScript API reference](https://pocketone.dev/docs/reference/javascript). site/sync puts each one
under the reference entry its heading names: a global, function, class or hook on the PocketBase page
(`$security.randomString()`, `routerAdd()`, `onRecordCreate`), or a type on its namespace page (`core.Record`). A
heading that names no entry fails site/sync.

Write each example as code someone would paste into `pb_hooks/main.pb.js`. The examples run in order in one app, so
they use the `posts` collection that `onBootstrap` creates and the `users` collection every app has.

## onBootstrap

```js
onBootstrap((e) => {
  e.next() // the app is ready after this

  try {
    e.app.findCollectionByNameOrId("posts")
  } catch {
    const posts = new Collection({
      type: "base",
      name: "posts",
      listRule: "",
      viewRule: "",
      fields: [
        { name: "title", type: "text", required: true },
        { name: "views", type: "number" },
        { name: "published", type: "bool" },
        { name: "created", type: "autodate", onCreate: true },
        { name: "updated", type: "autodate", onCreate: true, onUpdate: true },
      ],
    })
    e.app.save(posts)
  }
})
```

## onRecordCreate

```js
// runs before every create in the posts collection, from any source (API, hooks, the dashboard)
onRecordCreate((e) => {
  if (!e.record.getString("title")) {
    e.record.set("title", "Untitled")
  }
  e.next()
}, "posts")
```

## onRecordAfterCreateSuccess

```js
// runs after a new post is saved
onRecordAfterCreateSuccess((e) => {
  e.app.logger().info("new post", "id", e.record.id, "title", e.record.getString("title"))
  e.next()
}, "posts")
```

## onRecordCreateRequest

```js
// runs only for create requests through the REST API, before the record is saved
onRecordCreateRequest((e) => {
  if (!e.hasSuperuserAuth()) {
    e.record.set("published", false) // only superusers publish directly
  }
  e.next()
}, "posts")
```

## onMailerSend

```js
onMailerSend((e) => {
  e.message.subject = "[My app] " + e.message.subject
  e.next()
})
```

## migrate()

```js
// pb_migrations/1700000000_add_slug.js
migrate((app) => {
  const posts = app.findCollectionByNameOrId("posts")
  posts.fields.add(new TextField({ name: "slug" }))
  app.save(posts)
}, (app) => {
  const posts = app.findCollectionByNameOrId("posts")
  posts.fields.removeByName("slug")
  app.save(posts)
})
```

## require()

```js
// pb_hooks/utils.js
module.exports = { slugify: (s) => s.toLowerCase().replace(/[^a-z0-9]+/g, "-") }

// pb_hooks/main.pb.js: require inside the handler, which runs in its own runtime
routerAdd("GET", "/api/slug/{text}", (e) => {
  const { slugify } = require(`${__hooks}/utils.js`)
  return e.string(200, slugify(e.request.pathValue("text")))
})
```

## $dbx.hashExp()

```js
// title = 'Hello' AND published = true
const posts = $app.findAllRecords("posts", $dbx.hashExp({ title: "Hello", published: true }))
```

## $dbx.exp()

```js
const popular = $app.findAllRecords("posts", $dbx.exp("views > {:min}", { min: 100 }))
```

## $dbx.and()

```js
const posts = $app.findAllRecords(
  "posts",
  $dbx.and($dbx.hashExp({ published: true }), $dbx.like("title", "news")),
)
```

## $dbx.like()

```js
// title LIKE '%news%'
const news = $app.findAllRecords("posts", $dbx.like("title", "news"))
```

## $dbx.in()

```js
const some = $app.findAllRecords("posts", $dbx.in("id", "a1b2c3", "d4e5f6"))
```

## $mails.sendRecordPasswordReset()

```js
const user = $app.findAuthRecordByEmail("users", "someone@example.com")
$mails.sendRecordPasswordReset($app, user)
```

## $mails.sendRecordVerification()

```js
const user = $app.findAuthRecordByEmail("users", "someone@example.com")
if (!user.verified()) {
  $mails.sendRecordVerification($app, user)
}
```

## $security.randomString()

```js
const code = $security.randomString(12) // like "k3Jx9QmZ0aBc"
```

## $security.hs256()

```js
// sign a webhook body the way the receiver checks it
const signature = $security.hs256(JSON.stringify({ event: "ping" }), $os.getenv("WEBHOOK_SECRET"))
```

## $security.createJWT()

```js
const token = $security.createJWT({ userId: "abc123", role: "viewer" }, $os.getenv("JWT_SECRET"), 3600)
```

## $security.parseJWT()

```js
const token = $security.createJWT({ userId: "abc123" }, $os.getenv("JWT_SECRET"), 3600)

const claims = $security.parseJWT(token, $os.getenv("JWT_SECRET")) // throws when the token is invalid or expired
console.log(claims.userId)
```

## $security.encrypt()

```js
const key = $os.getenv("ENCRYPTION_KEY") // 32 characters
const sealed = $security.encrypt("my secret", key)
const opened = toString($security.decrypt(sealed, key)) // "my secret"
```

## $filesystem.fileFromBytes()

```js
const post = $app.findFirstRecordByFilter("posts", "title != ''")
const file = $filesystem.fileFromBytes(toBytes("hello"), "hello.txt")
console.log(file.name, file.size)
```

## $filepath.join()

```js
const path = $filepath.join(__hooks, "templates", "welcome.html") // pb_hooks/templates/welcome.html
```

## $os.getenv()

```js
const apiKey = $os.getenv("STRIPE_KEY") // "" when it isn't set
```

## $os.readFile()

```js
const source = toString($os.readFile(`${__hooks}/main.pb.js`))
```

## $os.writeFile()

```js
$os.writeFile(`${$os.tempDir()}/report.txt`, "done", 0o644)
```

## $apis.requireAuth()

```js
// only signed-in users of the users collection reach this route
routerAdd("GET", "/api/me", (e) => {
  return e.json(200, { id: e.auth.id, email: e.auth.email() })
}, $apis.requireAuth("users"))
```

## $apis.requireSuperuserAuth()

```js
routerAdd("POST", "/api/admin/reindex", (e) => {
  return e.json(200, { ok: true })
}, $apis.requireSuperuserAuth())
```

## $apis.bodyLimit()

```js
// accept uploads up to 50 MB on this route
routerAdd("POST", "/api/import", (e) => {
  const files = e.findUploadedFiles("file")
  return e.json(200, { received: files.length })
}, $apis.bodyLimit(50 << 20))
```

## $apis.recordAuthResponse()

```js
// sign a user in with your own check, and answer like PocketBase's own auth endpoints
routerAdd("POST", "/api/login-with-code", (e) => {
  const body = e.requestInfo().body
  const user = $app.findAuthRecordByEmail("users", body.email)
  // ...check body.code here...
  return $apis.recordAuthResponse(e, user, "code")
})
```

## NotFoundError

```js
routerAdd("GET", "/api/posts/{id}/title", (e) => {
  const post = e.app.findFirstRecordByFilter("posts", "id = {:id}", { id: e.request.pathValue("id") })
  if (!post.getBool("published")) {
    throw new NotFoundError("No such post.")
  }
  return e.string(200, post.getString("title"))
})
```

## BadRequestError

```js
routerAdd("POST", "/api/posts/{id}/rename", (e) => {
  const body = e.requestInfo().body
  if (!body.title) {
    throw new BadRequestError("A title is required.", { title: "required" })
  }
  return e.noContent(204)
})
```

## ApiError

```js
throw new ApiError(429, "Slow down.")
```

## core.Record

```js
const post = $app.findRecordById("posts", "a1b2c3d4e5f6g7h")

post.getString("title") // field values by type
post.getInt("views")
post.getBool("published")
post.get("created") // any field, as its stored value

post.set("views", post.getInt("views") + 1)
$app.save(post)

const draft = new Record($app.findCollectionByNameOrId("posts"), { title: "Draft" })
$app.save(draft)
console.log(draft.id) // set by save
```

## core.Collection

```js
const posts = $app.findCollectionByNameOrId("posts")
console.log(posts.name, posts.type, posts.fields.length)

posts.listRule = "published = true"
$app.save(posts)
```

## core.RequestEvent

```js
routerAdd("POST", "/api/posts/{id}/views", (e) => {
  const id = e.request.pathValue("id") // from the path
  const info = e.requestInfo() // query, headers, body and the signed-in record
  const by = info.query.by || "1"

  if (!e.auth) {
    throw new UnauthorizedError("Sign in first.")
  }
  return e.json(200, { id, by, user: e.auth.id, ip: e.realIP() })
})
```

## core.RecordEvent

```js
onRecordUpdate((e) => {
  // e.record is the record being saved; e.record.original() is how it was before
  if (e.record.getString("title") !== e.record.original().getString("title")) {
    e.app.logger().info("post renamed", "id", e.record.id)
  }
  e.next()
}, "posts")
```

## core.RequestInfo

```js
routerAdd("GET", "/api/search", (e) => {
  const info = e.requestInfo()
  const q = info.query.q || "" // ?q=...
  const lang = info.headers.accept_language // header names are lower case, with _ for -
  return e.json(200, { q, lang, signedIn: !!info.auth })
})
```

## core.App

```js
// $app in hooks, e.app inside a handler
const posts = $app.findRecordsByFilter("posts", "published = true", "-created", 10, 0)
const count = $app.countRecords("posts", $dbx.hashExp({ published: true }))

$app.runInTransaction((txApp) => {
  // every save and delete in here commits together, or not at all
  const post = txApp.findRecordById("posts", posts[0].id)
  post.set("views", 0)
  txApp.save(post)
})
```

## dbx.SelectQuery

```js
const rows = arrayOf(new DynamicModel({ title: "", views: 0 }))

$app
  .db()
  .select("title", "views")
  .from("posts")
  .where($dbx.exp("views > {:min}", { min: 10 }))
  .orderBy("views DESC")
  .limit(5)
  .all(rows)

for (const row of rows) {
  console.log(row.title, row.views)
}
```

## mailer.Message

```js
const message = new MailerMessage({
  from: { address: $app.settings().meta.senderAddress, name: $app.settings().meta.senderName },
  to: [{ address: "someone@example.com" }],
  subject: "Your report",
  html: "<p>It's ready.</p>",
})
$app.newMailClient().send(message)
```
