// The calls for a collection's records.
import type { About, Call } from './calls'
import code from './code'
import { answer, dartBody, invalid, jsBody, notFound, nothing, record, refusal, superusersOnly, type Collection } from './example'
import * as params from './params'
import { curl, dart, js } from './sdk'

const rest = 'https://pocketone.dev/docs/rest'
const path = (name: string) => `/api/collections/${name}/records`
const superuser = (rule: string | null) => (rule === null ? "a superuser's token" : undefined)
const forbidden = (rule: string | null) => (rule === null ? [superusersOnly] : [])

const who = (rule: string | null, does = '') => [
  rule === null ? { text: does + 'Superusers only.' }
    : rule === '' ? { text: does + 'Anyone, signed in or not.' }
    : { text: does + 'Superusers, and anyone else when this is true:', rule },
]

export const list = ({ c, name, url }: About): Call => ({
  about: <p>Gets a page of {name} records, which can be searched and sorted.</p>,
  who: who(c.listRule),
  code: [
    js(url, `// a page of records
const resultList = await pb.collection('${name}').getList(1, 50, {
  filter: 'someField1 != someField2',
});

// every record
const records = await pb.collection('${name}').getFullList({
  sort: '-someField',
});

// only the first record that matches the filter
const record = await pb.collection('${name}').getFirstListItem(
  'someField="test"',
  { expand: 'relField1,relField2.subRelField' },
);`),
    dart(url, `// a page of records
final resultList = await pb.collection('${name}').getList(
  page: 1,
  perPage: 50,
  filter: 'someField1 != someField2',
);

// every record
final records = await pb.collection('${name}').getFullList(
  sort: '-someField',
);

// only the first record that matches the filter
final record = await pb.collection('${name}').getFirstListItem(
  'someField="test"',
  expand: 'relField1,relField2.subRelField',
);`),
    curl('GET', `${url}${path(name)}?perPage=50`, { token: true }),
  ],
  endpoints: [{
    method: 'GET', path: path(name), needs: superuser(c.listRule), params: [params.ofList(c.type === 'view')],
    answers: [
      answer(200, { page: 1, perPage: 30, totalPages: 1, totalItems: 2, items: [record(c), record(c)] }),
      refusal(400, 'Something went wrong while processing your request.'), ...forbidden(c.listRule),
    ],
  }],
})

export const view = ({ c, name, url }: About): Call => ({
  about: <p>Gets one {name} record.</p>,
  who: who(c.viewRule),
  code: [
    js(url, `const record = await pb.collection('${name}').getOne('RECORD_ID', {
  expand: 'relField1,relField2.subRelField',
});`),
    dart(url, `final record = await pb.collection('${name}').getOne('RECORD_ID',
  expand: 'relField1,relField2.subRelField',
);`),
    curl('GET', `${url}${path(name)}/RECORD_ID`, { token: true }),
  ],
  endpoints: [{
    method: 'GET', path: path(name) + '/:id', needs: superuser(c.viewRule), params: [params.id('get'), params.ofRecord],
    answers: [answer(200, record(c)), ...forbidden(c.viewRule), notFound],
  }],
})

const sending = <p>Send the body as <code>application/json</code> or <code>multipart/form-data</code>. Files need <code>multipart/form-data</code>. <a href={rest + '/files'} target="_blank" rel="noopener">Files docs</a></p>
/** The field an example says is missing. */
const missing = (c: Collection) => c.fields.find((f) => !f.hidden && !f.primaryKey && f.type !== 'autodate')?.name ?? 'someField'
const fieldDocs = <p class="muted help"><a href="https://pocketone.dev/docs/collections#field-types" target="_blank" rel="noopener">Field types docs</a></p>

export const create = ({ c, name, url }: About): Call => {
  const verify = (email: string) => (c.type === 'auth' ? `

// (optional) send an email to verify the address
await pb.collection('${name}').requestVerification(${email});` : '')
  return {
    about: <><p>Creates a {name} record.</p>{sending}</>,
    who: who(c.createRule),
    code: [
      js(url, `const body = ${jsBody(c)};

const record = await pb.collection('${name}').create(body);${verify('record.email')}`),
      dart(url, `final body = <String, dynamic>${dartBody(c)};

final record = await pb.collection('${name}').create(body: body, files: []);${verify("record.get<String>('email')")}`),
      curl('POST', url + path(name), { token: true, body: '{ ... }' }) + (c.type === 'auth' ? `

# (optional) send an email to verify the address
${curl('POST', `${url}/api/collections/${name}/request-verification`, { body: '{ "email":"test@example.com" }' })}` : ''),
    ],
    endpoints: [{
      method: 'POST', path: path(name), needs: superuser(c.createRule), params: [params.record(c, false), params.ofRecord], more: fieldDocs,
      answers: [answer(200, record(c)), invalid('Failed to create record.', c.type === 'auth' ? 'email' : missing(c)), ...forbidden(c.createRule)],
    }],
  }
}

export const update = ({ c, name, url }: About): Call => ({
  about: <><p>Changes a {name} record. Fields that aren't sent stay as they are.</p>{sending}
    {c.type === 'auth' && <p>A new password ends every token the account has. To keep someone signed in, sign them in again after the update.</p>}</>,
  who: who(c.updateRule),
  code: [
    js(url, `const body = ${jsBody(c, true)};

const record = await pb.collection('${name}').update('RECORD_ID', body);`),
    dart(url, `final body = <String, dynamic>${dartBody(c, true)};

final record = await pb.collection('${name}').update(
  'RECORD_ID',
  body: body,
  files: [],
);`),
    curl('PATCH', `${url}${path(name)}/RECORD_ID`, { token: true, body: '{ ... }' }),
  ],
  endpoints: [{
    method: 'PATCH', path: path(name) + '/:id', needs: superuser(c.updateRule), params: [params.id('change'), params.record(c, true), params.ofRecord], more: fieldDocs,
    answers: [answer(200, record(c)), invalid('Failed to update record.', missing(c)), ...forbidden(c.updateRule), notFound],
  }],
})

export const remove = ({ c, name, url }: About): Call => {
  const sdk = `await pb.collection('${name}').delete('RECORD_ID');`
  return {
    about: <p>Deletes one {name} record.</p>,
    who: who(c.deleteRule),
    code: [js(url, sdk), dart(url, sdk), curl('DELETE', `${url}${path(name)}/RECORD_ID`, { token: true })],
    endpoints: [{
      method: 'DELETE', path: path(name) + '/:id', needs: superuser(c.deleteRule), params: [params.id('delete')],
      answers: [nothing, refusal(400, 'Failed to delete record. Make sure that the record is not part of a required relation reference.'), ...forbidden(c.deleteRule), notFound],
    }],
  }
}

export const realtime = ({ c, name, url }: About): Call => {
  const sdk = (handler: string, print: string, options: string) => {
    const subscribe = (topic: string) => `pb.collection('${name}').subscribe('${topic}', ${handler} {
  ${print}(e.action);
  ${print}(e.record);
}, ${options});`
    return `// (optional) sign in
await pb.collection('users').authWithPassword('test@example.com', '123456');

// changes in any ${name} record
${subscribe('*')}

// changes in one record
${subscribe('RECORD_ID')}

...

// end the subscriptions to 'RECORD_ID'
pb.collection('${name}').unsubscribe('RECORD_ID');

// end the subscriptions to '*'
pb.collection('${name}').unsubscribe('*');

// end every subscription to the collection
pb.collection('${name}').unsubscribe();`
  }
  const options = 'other options, such as filter, expand and headers'
  return {
    about: <><p>Sends your app an event when a record is created, updated or deleted, as Server-Sent Events (SSE).</p>
      <p>Subscribe to one record or to the whole collection. <a href={rest + '/realtime'} target="_blank" rel="noopener">Realtime docs</a></p></>,
    who: [...who(c.viewRule, 'Events of one record, by the View rule: '), ...who(c.listRule, 'Events of the whole collection, by the List and search rule: ')],
    code: [
      js(url, sdk('function (e)', 'console.log', `{ /* ${options} */ }`)),
      dart(url, sdk('(e)', 'print', `/* ${options} */`)),
      `# open an SSE connection and listen
# (the first message is always PB_CONNECT, with the connection's "clientId")
curl -N '${url}/api/realtime'

# in another terminal, subscribe with that "clientId"
${curl('POST', `${url}/api/realtime`, { token: true, body: `{ "clientId": "YOUR_CLIENT_ID", "subscriptions": ["${name}/*"] }` })}

# now create, update or delete a ${name} record: the first terminal shows
# the event, when the rule lets the token's account have it`,
    ],
    endpoints: [{
      method: 'GET, POST', path: '/api/realtime',
      more: <><h3>What an event has</h3>{code({ text: answer(200, { action: 'create', record: record(c) }).text.replace('"create",', '"create", // or update, or delete') })}</>,
    }],
  }
}

export const batch = ({ ctx, c, name, url }: About): Call => {
  const sdk = (body: string) => `batch.collection('${name}').create(${body}{ ... });
batch.collection('${name}').update('RECORD_ID', ${body}{ ... });
batch.collection('${name}').delete('RECORD_ID');
batch.collection('${name}').upsert(${body}{ ... });`
  const records = path(name), on = ctx.app.settings().batch.enabled
  return {
    about: <><p>Creates, updates, upserts and deletes several records in one request and one transaction: when one fails, none is saved.</p>
      <p>Batch requests are {on ? 'on' : <strong>off</strong>} for this app. <a href="/_/application/requests">Request settings</a></p>
      <p>Other writes wait while a batch runs. Keep the limits on its time and size small, and avoid large uploads and hooks that call slow services.</p></>,
    who: [{ text: "Anyone. Each request in it follows its own collection's rules, and all of them run as the same account." }],
    code: [
      js(url, `const batch = pb.createBatch();

${sdk('')}

const result = await batch.send();`),
      dart(url, `final batch = pb.createBatch();

${sdk('body: ')}

final result = await batch.send();`),
      curl('POST', `${url}/api/batch`, { token: true, body: '{ "requests": [...] }' }),
    ],
    endpoints: [{
      method: 'POST', path: '/api/batch', params: [params.body(params.need('requests', <>
        <p>The requests to run. The SDKs make this list for you. Each one has:</p>
        <ul>
          <li><code>method</code>: <code>POST</code>, <code>PATCH</code>, <code>PUT</code> or <code>DELETE</code></li>
          <li><code>url</code>, which can have query parameters</li>
          <li><code>headers</code>: not <code>Authorization</code>, which is the batch's for all of them</li>
          <li><code>body</code></li>
        </ul>
      </>, 'Array'))],
      more: <>
        <h3>The requests a batch can have</h3>
        <ul>
          <li>Create: <code>POST {records}</code></li>
          <li>Update: <code>PATCH {records}/:id</code></li>
          <li>Upsert: <code>PUT {records}</code>, with an <code>id</code> in the body</li>
          <li>Delete: <code>DELETE {records}/:id</code></li>
        </ul>
        <h3>With files</h3>
        <p>Send the batch as <code>multipart/form-data</code>, with the requests as JSON in <code>@jsonPayload</code> and each file in <code>requests.N.fileField</code> or <code>requests[N].fileField</code>. The SDKs do this for you. By hand, in JavaScript:</p>
        {code({ text: `const batchBody = new FormData();

batchBody.append("@jsonPayload", JSON.stringify({
  requests: [
    // create
    {
      url: "${records}?expand=someRelField",
      method: "POST",
      body: { someField: "test1" }
    },
    // update
    {
      url: "${records}/RECORD_ID",
      method: "PATCH",
      body: { someField: "test2" }
    }
  ]
}))

// a file for the first request
batchBody.append("requests.0.someFileField", new File(...))

// a file for the second request
batchBody.append("requests.1.someFileField", new File(...))` })}
      </>,
      answers: [
        answer(200, [{ status: 200, body: record(c) }, { status: 200, body: record(c) }]),
        refusal(400, 'Batch transaction failed.', { requests: { 1: { code: 'batch_request_failed', message: 'Batch request failed.', response: {
          status: 400, message: 'Failed to create record.', data: { id: { code: 'validation_min_text_constraint', message: 'Must be at least 3 character(s).', params: { min: 3 } } } } } } }),
        refusal(403, 'Batch requests are not allowed.'),
      ],
    }],
  }
}
