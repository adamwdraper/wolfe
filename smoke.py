"""Exercise a handoff between two independent stdio processes in a disposable vault."""
import json
import subprocess
import sys
import tempfile
from contextlib import contextmanager
from pathlib import Path


@contextmanager
def client(directory):
    with subprocess.Popen([sys.argv[1], "-vault", f"Home={directory}"],
                          stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True) as proc:
        sequence = 0

        def request(method, params, notify=False):
            nonlocal sequence
            message = dict(jsonrpc="2.0", method=method, params=params)
            if not notify:
                sequence += 1
                message["id"] = sequence
            proc.stdin.write(json.dumps(message) + "\n")
            proc.stdin.flush()
            if not notify:
                response = json.loads(proc.stdout.readline())
                assert response.get("id") == sequence and "result" in response, response
                return response["result"]

        def call(name, error=None, **args):
            result = request("tools/call", dict(name=name, arguments=args))
            if error:
                assert result["isError"] and json.loads(result["content"][0]["text"])["code"] == error, result
                return
            assert not result.get("isError"), result
            return result["structuredContent"]

        try:
            request("initialize", dict(protocolVersion="2025-11-25", capabilities={},
                                       clientInfo=dict(name="smoke", version="1")))
            request("notifications/initialized", {}, True)
            tools = request("tools/list", {})["tools"]
            assert len(tools) >= 6
            yield call
        finally:
            proc.stdin.close()


with tempfile.TemporaryDirectory() as tmp, client(tmp) as a, client(tmp) as b:
    a("set_folder_context", vault="Home", folder="Trips/Vacation",
      body="Home before Sunday afternoon.", revision=None)
    created = a("create_task", folder="Trips/Vacation/Flights",
                title="Book flights", due="2027-04-02")["task"]
    assert a("create_task", title="Compare flights")["outcome"] == "similar"
    match, = b("list_tasks", topic="vacation")["items"]
    assert created == match
    target = match["target"]
    opened = b("get_task", target=target)
    assert "Sunday" in opened["context"][0]["text"]
    updated = b("update_task", target=target, revision=match["revision"],
                status="in-progress", append="Flight A lands at noon.", due=None,
                progress="Check bag fees.")["task"]
    assert updated["due"] is None
    a("update_task", error="conflict", target=target, revision=created["revision"], status="done")
    resumed = a("get_task", target=target)
    assert "noon" in resumed["body"] and "bag fees" in resumed["activity"][-1]
    done = a("update_task", target=target, revision=updated["revision"], status="done")["task"]
    assert not b("list_tasks")["items"]
    assert "completedDate:" in (Path(tmp) / target["path"]).read_text()
    archived = b("update_task", target=target, revision=done["revision"], archived=True)["task"]
    assert not a("list_tasks", status="all")["items"]
    restored = a("update_task", target=target, revision=archived["revision"], archived=False)["task"]
    assert restored["status"] == "done" and not restored["archived"]
    print("Two-client MCP handoff passed.")
