import { mkdirSync } from "node:fs";
import { resolve } from "node:path";
import type { DatabaseSync } from "node:sqlite";

let database: DatabaseSync | undefined;

function db() {
  if (!database) {
    const dir = resolve(process.env.BFF_DATA_DIR || ".data");
    const inMemory = process.env.NODE_ENV === "test";
    if (!inMemory) mkdirSync(dir, { recursive: true, mode: 0o700 });
    const { DatabaseSync } = process.getBuiltinModule(
      "node:sqlite",
    ) as typeof import("node:sqlite");
    database = new DatabaseSync(
      inMemory ? ":memory:" : resolve(dir, "web.sqlite"),
    );
    database.exec(`PRAGMA busy_timeout=5000;
      PRAGMA journal_mode=WAL;
      CREATE TABLE IF NOT EXISTS web_index (
        kind TEXT NOT NULL, id TEXT NOT NULL, data TEXT NOT NULL, expires INTEGER,
        PRIMARY KEY(kind,id)
      )`);
  }
  return database;
}

export function put(
  kind: string,
  key: string,
  value: unknown,
  expires?: number,
) {
  if (expires)
    db().prepare("DELETE FROM web_index WHERE expires <= ?").run(Date.now());
  db()
    .prepare("INSERT OR REPLACE INTO web_index VALUES(?,?,?,?)")
    .run(kind, key, JSON.stringify(value), expires ?? null);
}
export function lookup<T>(kind: string, key: string) {
  const row = db()
    .prepare(
      "SELECT data FROM web_index WHERE kind=? AND id=? AND (expires IS NULL OR expires>?)",
    )
    .get(kind, key, Date.now());
  return row ? (JSON.parse(String(row.data)) as T) : undefined;
}
export function entries<T>(kind: string) {
  return db()
    .prepare("SELECT data FROM web_index WHERE kind=? ORDER BY rowid DESC")
    .all(kind)
    .map((row) => JSON.parse(String(row.data)) as T);
}
export function remove(kind: string, key: string) {
  db().prepare("DELETE FROM web_index WHERE kind=? AND id=?").run(kind, key);
}
