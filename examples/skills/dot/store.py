#!/usr/bin/env python3
"""Local only. Each call reads or changes a single note, or lists open promises."""
import json
import os
from pathlib import Path
import sqlite3
import sys

FIELDS = ("promise", "preserve", "source", "evidence", "next")


def handle(db, q):
    action = q["action"]
    db.row_factory = sqlite3.Row
    if action == "list":
        rows = db.execute("SELECT id, promise, state FROM notes WHERE closed=0 ORDER BY id DESC")
        return [dict(r) for r in rows]
    fields = action in ("create", "update", "blocked", "complete")
    if fields:
        values = tuple(q[k].strip() for k in FIELDS)
        if any(not v or len(v) > 1200 for v in values):
            raise ValueError("Each field needs 1 to 1200 characters.")
    if action == "create":
        uid = db.execute("INSERT INTO notes(promise,preserve,source,evidence,next,state) "
                         "VALUES(?,?,?,?,?,'in_progress')", values).lastrowid
    else:
        uid = q["id"]
        if type(uid) is not int or uid < 1:
            raise ValueError("Select a valid dot ID.")
        if action != "get":
            current = db.execute("SELECT * FROM notes WHERE id=?", (uid,)).fetchone()
            if not current or current["version"] != q["version"] or current["closed"] != (action == "reopen"):
                raise ValueError("Missing, changed or inactive dot. Read it again before writing.")
            state = current["state"]
            if state == "complete" and action not in ("close", "reopen"):
                raise ValueError("Already complete.")
            if action in ("blocked", "complete") and state != "in_progress":
                raise ValueError("Resume this dot before recording an outcome.")
            states = {"resume": "in_progress", "pause": "paused", "complete": "complete",
                      "blocked": "blocked", "close": state, "update": state,
                      "reopen": "complete" if state == "complete" else "paused"}
            if action not in states:
                raise ValueError("Unknown dot action.")
            if not fields:
                values = tuple(current[k] for k in FIELDS)
            db.execute("UPDATE notes SET promise=?,preserve=?,source=?,evidence=?,next=?,"
                       "state=?,closed=?,version=version+1 WHERE id=?",
                       (*values, states[action], int(action == "close"), uid))
    row = db.execute("SELECT * FROM notes WHERE id=?", (uid,)).fetchone()
    if not row:
        raise ValueError("Unknown dot ID.")
    return dict(row)


def main():
    os.umask(0o077)
    root = Path.home() / ".local/share/term-llm/dot-example"
    q = json.load(sys.stdin)
    path = root / "notes.sqlite3"
    if q.get("action") in ("list", "get"):
        if not path.exists():
            if q["action"] == "list":
                print("[]")
                return
            raise ValueError("Unknown dot ID.")
        with sqlite3.connect(path.as_uri() + "?mode=ro", uri=True) as db:
            print(json.dumps(handle(db, q), ensure_ascii=False))
        return
    root.mkdir(mode=0o700, parents=True, exist_ok=True)
    with sqlite3.connect(path) as db:
        db.execute("BEGIN IMMEDIATE")
        db.execute("""CREATE TABLE IF NOT EXISTS notes(
            id INTEGER PRIMARY KEY, version INTEGER DEFAULT 1, closed INTEGER DEFAULT 0,
            promise TEXT, preserve TEXT, source TEXT, evidence TEXT, next TEXT, state TEXT NOT NULL)""")
        result = handle(db, q)
    print(json.dumps(result, ensure_ascii=False))


if __name__ == "__main__":
    try:
        main()
    except (KeyError, ValueError, TypeError, AttributeError, sqlite3.Error, OSError) as exc:
        sys.exit(f"Dot operation failed: {exc}")
