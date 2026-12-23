package litestream

import (
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	_ "modernc.org/sqlite"
)

// DBConnect is core.DefaultDBConnect plus `_txlock=immediate`: every transaction starts with BEGIN IMMEDIATE, so it
// takes data.db's write lock before its first read. Pass it as the app's DBConnect (ext/standard does) whenever Litestream
// may be on.
//
// Litestream writes to data.db (its `_litestream_seq` table) on its own connection. PocketBase's transactions start
// deferred: a transaction that reads first holds a read snapshot, and when Litestream commits before the
// transaction's first write, that write fails with SQLITE_BUSY_SNAPSHOT ("database is locked (517)"). SQLite's busy
// timeout can't help a stale snapshot, so PocketBase's lock retry sleeps ~7.4 s and the request fails. BEGIN
// IMMEDIATE waits for the write lock (busy_timeout) instead, and the snapshot it then reads can't go stale.
//
// Core runs transactions only on the single-connection write pools (RunInTransaction, AuxRunInTransaction); reads
// outside a transaction run in autocommit on the read pools, which this setting doesn't change.
func DBConnect(dbPath string) (*dbx.DB, error) {
	return dbx.Open("sqlite", dbPath+DSNParams)
}

// BusyTimeout is how long Litestream's connection waits for data.db's write lock: PocketBase's own busy_timeout.
const BusyTimeout = 10 * time.Second

// DSNParams is the query string DBConnect opens data.db with: core.DefaultDBConnect's pragmas (busy_timeout first)
// and `_txlock=immediate`. A host with its own driver (Pocker's SQL guard) appends the same.
const DSNParams = "?_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)&_pragma=journal_size_limit(200000000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=temp_store(MEMORY)&_pragma=cache_size(-32000)&_defensive=1&_txlock=immediate"
