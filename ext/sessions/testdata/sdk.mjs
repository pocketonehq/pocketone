import assert from 'node:assert/strict'
import PocketBase from 'pocketbase'

const url = process.argv[2]
const first = new PocketBase(url)
const next = new PocketBase(url)
const login = pb => pb.collection('users').authWithPassword('member@example.test', 'fixture-password')
const sid = token => JSON.parse(Buffer.from(token.split('.')[1], 'base64url')).sid

try {
    const a = await login(first)
    await first.realtime.subscribe('test', () => {})
    const refreshed = await first.collection('users').authRefresh()
    if (process.argv[3] === 'native') {
        assert.equal(sid(a.token), undefined)
        await login(next)
        await first.collection('users').authRefresh()
    } else {
        assert.match(sid(a.token), /^[a-z0-9]{32}$/)
        assert.equal(sid(refreshed.token), sid(a.token))
        const event = Promise.withResolvers()
        await first.collection('users').subscribe(a.record.id, e => event.resolve(e))
        await first.collection('users').update(a.record.id, { name: 'delivery' })
        const delivered = await event.promise
        assert.equal(delivered.action, 'update')
        assert.equal(delivered.record.id, a.record.id)
        assert.equal(delivered.record.name, 'delivery')
        const b = await login(next)
        assert.notEqual(sid(b.token), sid(a.token))
        await assert.rejects(first.collection('users').authRefresh(), e => e.status === 401)
        const list = await next.send('/api/_c/sessions/v1/list', { method: 'GET' })
        assert.equal(list.items.length, 1)
        assert.equal(list.items[0].id, sid(b.token))
        await next.send('/api/_c/sessions/v1/logout', { method: 'POST', body: {} })
    }
} catch (err) {
    console.error(err.name, err.status ?? err.code, err.message)
    process.exitCode = 1
} finally {
    first.realtime.disconnect()
    next.realtime.disconnect()
}
