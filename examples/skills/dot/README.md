# Carry a task into a new chat with /dot

This example pairs a [skill](https://term-llm.com/guides/skills/) with a
Python script tool. Each task gets a number and a short note with the
outcome, constraints, source, evidence and next step. A new chat can read
one note without loading the old conversation.

## Try it

Use Python 3 with the standard library sqlite3 module and a model that
supports tool calls. Review the script before installing it as a user
skill. From the repository root on the machine running term-llm, run

```sh
(
  set -eu
  python3 examples/skills/dot/test_store.py
  skills="${XDG_CONFIG_HOME:-$HOME/.config}/term-llm/skills"
  mkdir -p "$skills"
  mkdir "$skills/dot"
  cp examples/skills/dot/SKILL.md examples/skills/dot/store.py "$skills/dot/"
  chmod 700 "$skills/dot/store.py"
  term-llm skills validate "$skills/dot"
)
```

The second mkdir stops if dot already exists. Use a session with local
tools enabled so term-llm can register the skill tool. For example,
from a project with a README, launch either terminal chat or Web.

```sh
term-llm chat --tools read_file
term-llm serve web --tools read_file --approval prompt
```

Send this request in a fresh chat.

```text
/dot Find an unclear step in the README. Ask me who the audience is before editing.
```

After the agent asks, start a new chat in the same project. Send these
one at a time, substituting the ID from the list.

```text
/dot list
/dot status 1
/dot resume 1 The audience is first-time contributors. Suggest a rewrite here without editing files.
```

Status reads the saved checkpoint. Resume asks the model to verify the
current checkout and continue. The model decides when to call the tool.
If two chats try to change the same version, the second write fails.
Keep a single writer for project changes.

## Using a native goal

The skill saves notes. It does not start a background job or set a goal.
For automatic continuation, set a [session goal](../../../docs-site/content/guides/usage.md#persistent-goals)
in terminal chat first, then invoke the skill in the same session.

```text
/goal set Identify the first missing prerequisite in the README and suggest a correction. Do not edit files.
/dot Work on the current goal and save your evidence.
```

Use the normal stop control for a running response and `/goal pause` to
pause a native goal. `/dot pause 1` only records the note's state.
`/dot close 1` hides a note from the list and `/dot reopen 1` restores it.

## Storage

The script stores plain text in
`~/.local/share/term-llm/dot-example/notes.sqlite3`. All projects using
the same home directory share the list. Retrieved notes can be sent to
the model, so keep secrets out. Closing a note retains its contents.
To uninstall, remove the installed skill directory. The database stays
in place until you remove it separately.
