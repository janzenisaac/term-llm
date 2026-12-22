"""Exercise the dot store under a temporary home, without a provider."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile

script = Path(__file__).with_name("store.py")
note = dict(promise="Signed-in change", preserve="Guest unaffected", source="demo",
            evidence="old revision only", next="Test new revision")

with tempfile.TemporaryDirectory() as home:
    def call(action, fail=False, **fields):
        response = subprocess.run([sys.executable, str(script)], env={"HOME": home},
                                  input=json.dumps(dict(action=action, **fields)),
                                  capture_output=True, text=True)
        if fail:
            assert response.returncode != 0, action
            return
        assert response.returncode == 0, response.stderr
        return json.loads(response.stdout)

    assert not call("list")
    call("create", fail=True, **dict(note, source=""))
    first = call("create", **note)
    assert call("list") == [{"id": 1, "promise": note["promise"], "state": "in_progress"}]
    assert call("get", id=1) == first
    call("update", id=1, version=1, **dict(note, evidence="new revision"))
    call("update", id=1, version=1, fail=True, **note)
    assert call("get", id=1)["evidence"] == "new revision"
    call("close", id=1, version=2)
    assert not call("list")
    call("update", id=1, version=3, fail=True, **note)
    assert call("reopen", id=1, version=3)["closed"] == 0
    assert len(call("list")) == 1
    assert (Path(home) / ".local/share/term-llm/dot-example/notes.sqlite3").stat().st_mode & 0o077 == 0
    print("PASS: private note, persistence, conflict, archive and reopen")

    assert call("get", id=1)["state"] == "paused"
    call("complete", id=1, version=4, fail=True, **note)
    assert call("resume", id=1, version=4)["state"] == "in_progress"
    assert call("blocked", id=1, version=5, **note)["state"] == "blocked"
    call("resume", id=1, version=6)
    call("pause", id=1, version=7)
    call("update", id=1, version=7, fail=True, **note)
    call("resume", id=1, version=8)
    assert call("complete", id=1, version=9, **note)["state"] == "complete"
    call("resume", id=1, version=10, fail=True)
    print("PASS: pause, conflict, blocker and completion")
