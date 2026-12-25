import settings from 'appsettings'

const showIf = 'smtp.enabled'
export default settings([
  { key: 'meta.senderName', label: 'Sender name', type: 'text', required: true },
  { key: 'meta.senderAddress', label: 'Sender address', type: 'email', required: true },
  { key: 'smtp.enabled', label: 'Send through an SMTP server (recommended)', type: 'bool', help: "Off, mail goes out with the machine's sendmail command, and more of it ends up as spam." },
  { key: 'smtp.host', label: 'Server', type: 'text', placeholder: 'smtp.example.com', required: true, showIf },
  { key: 'smtp.port', label: 'Port', type: 'number', min: 0, required: true, showIf },
  { key: 'smtp.username', label: 'Username', type: 'text', showIf },
  { key: 'smtp.password', label: 'Password', type: 'secret', showIf },
  {
    key: 'smtp.tls', label: 'Always use TLS', type: 'bool', showIf,
    help: 'On, the connection is encrypted from the start, as port 465 expects. Off, it starts plain and switches to TLS (StartTLS) if the server offers it.',
  },
  { key: 'smtp.authMethod', label: 'Sign-in method', type: 'select', options: [{ value: 'PLAIN', label: 'PLAIN (the usual one)' }, { value: 'LOGIN' }], showIf },
  { key: 'smtp.localName', label: 'EHLO/HELO domain', type: 'text', placeholder: 'localhost', help: "The name the app gives itself. Some servers, such as Gmail's SMTP relay, refuse localhost and need a real domain.", showIf },
], { notices: 'mail' })
