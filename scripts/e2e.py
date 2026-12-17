#!/usr/bin/env python3
"""WorkScope end-to-end verification (spec §14.3).

Runs the full platform sequence against a live docker compose stack:

  1. administrator creates a data source
  2. connector authenticates (CSV upload → source create validates)
  3. data is synchronised (worker claims the job)
  4. records validated + persisted (sync run COMPLETED, members counted)
  5. analytics calculated (engineering + operations endpoints)
  6. dashboard served (frontend nginx on :3100)
  7. AI answers a question using approved tools
  8. permissions enforced (viewer RBAC + AI domain scoping)
  9. audit logs record relevant actions
  10. metrics endpoints expose Prometheus data

Usage:  python scripts/e2e.py [--api http://localhost:8080] [--frontend http://localhost:3100]

Requires the compose stack running and seeded (`api seed` applied via
scripts/dev or compose exec). Datasets read from docs/datasets/.
"""
import argparse
import json
import os
import subprocess
import sys
import time
import urllib.request
import urllib.error

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
DATASETS = os.path.join(ROOT, "docs", "datasets")

passed, failed = [], []


def check(name, ok, detail=""):
    (passed if ok else failed).append(name)
    print(f"  {'PASS' if ok else 'FAIL'}  {name}{' — ' + detail if detail else ''}")
    return ok


def api(base, method, path, token=None, body=None, raw=False):
    url = base + path
    data = None
    headers = {}
    if body is not None:
        data = json.dumps(body).encode()
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(req, timeout=15) as resp:
            payload = resp.read()
            return resp.status, (payload if raw else json.loads(payload or b"{}"))
    except urllib.error.HTTPError as e:
        payload = e.read()
        try:
            return e.code, (payload if raw else json.loads(payload or b"{}"))
        except json.JSONDecodeError:
            return e.code, payload


def upload(base, token, filepath, profile):
    """multipart/form-data upload without external deps."""
    boundary = "----e2eboundary42"
    fname = os.path.basename(filepath)
    with open(filepath, "rb") as f:
        content = f.read()
    body = (
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="profile"\r\n\r\n{profile}\r\n'
        f"--{boundary}\r\n"
        f'Content-Disposition: form-data; name="file"; filename="{fname}"\r\n'
        f"Content-Type: text/csv\r\n\r\n"
    ).encode() + content + f"\r\n--{boundary}--\r\n".encode()
    req = urllib.request.Request(base + "/api/v1/integrations/uploads", data=body, method="POST")
    req.add_header("Authorization", "Bearer " + token)
    req.add_header("Content-Type", f"multipart/form-data; boundary={boundary}")
    with urllib.request.urlopen(req, timeout=15) as resp:
        return resp.status, json.loads(resp.read())


def wait_sync(base, token, source_id, timeout=300):
    deadline = time.time() + timeout
    while time.time() < deadline:
        code, runs = api(base, "GET", f"/api/v1/integrations/{source_id}/sync-runs", token)
        if code == 200:
            items = runs.get("data") or []
            if items:
                latest = items[0]
                status = latest.get("status", "")
                if status in ("COMPLETED", "PARTIALLY_COMPLETED", "FAILED", "CANCELLED"):
                    return latest
        time.sleep(2)
    return {"status": "TIMEOUT"}


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--api", default="http://localhost:8080")
    ap.add_argument("--frontend", default="http://localhost:3100")
    ap.add_argument("--pg-container", default="workscope-golang-postgres-1")
    args = ap.parse_args()
    B = args.api

    print("== 0. health ==")
    code, health = api(B, "GET", "/healthz")
    check("api healthy", code == 200 and health.get("status") == "ok", str(health))
    check("version stamped", "version" in health, health.get("version", ""))

    print("== 1. authenticate + create sources ==")
    _, body = api(B, "POST", "/api/v1/auth/login", body={
        "organisation": "acme", "email": "admin@acme.test", "password": "workscope-dev"})
    admin = body.get("token", "")
    check("admin login", bool(admin))
    _, body = api(B, "POST", "/api/v1/auth/login", body={
        "organisation": "acme", "email": "viewer@acme.test", "password": "workscope-dev"})
    viewer = body.get("token", "")
    check("viewer login", bool(viewer))

    _, existing = api(B, "GET", "/api/v1/integrations", admin)
    existing_by_name = {s.get("name"): s.get("id")
                        for s in (existing.get("data") or [])}

    sources = {}
    for name, fname, profile in [
        ("e2e-members", "members.csv", "members"),
        ("e2e-ops", "operations.csv", "operational_requests"),
    ]:
        code, up = upload(B, admin, os.path.join(DATASETS, fname), profile)
        path = up.get("path") or up.get("file") or ""
        check(f"upload {fname}", code in (200, 201) and path, str(up))
        if name in existing_by_name:
            check(f"create source {name}", True, "already exists, reusing")
            sources[name] = existing_by_name[name]
            api(B, "POST", f"/api/v1/integrations/{sources[name]}/sync", admin)
            continue
        code, src = api(B, "POST", "/api/v1/integrations", admin, {
            "provider": "csv", "name": name,
            "configuration": {"path": path, "profile": profile}})
        check(f"create source {name}", code == 201, str(src)[:120])
        sources[name] = (src.get("data") or src).get("id", "")

    print("== 2-4. sync + validate + persist ==")
    for name, sid in sources.items():
        run = wait_sync(B, admin, sid)
        check(f"{name} sync completed", run.get("status") == "COMPLETED",
              f"status={run.get('status')} processed={run.get('records_processed')}")

    print("== 5. analytics ==")
    code, ov = api(B, "GET", "/api/v1/operations/overview?range=90d", viewer)
    totals = (ov.get("data") or {}).get("totals") or {}
    check("operations overview has data",
          code == 200 and (totals.get("created_in_range", 0) > 0 or totals.get("open_now", 0) > 0),
          str(totals)[:100])
    code, eng = api(B, "GET", "/api/v1/engineering/overview?range=90d", admin)
    check("engineering overview responds", code == 200, str(eng)[:100])
    code, org = api(B, "GET", "/api/v1/admin/organisation", admin)
    depts = len(org.get("data") or [])
    check("org tree populated", code == 200 and depts >= 8, f"{depts} departments")

    print("== 6. dashboard ==")
    code, page = api(args.frontend, "GET", "/", raw=True)
    check("frontend served", code == 200 and b"<!doctype html" in page.lower() or b"<html" in page.lower())
    code, proxied = api(args.frontend, "GET", "/api/v1/auth/me")
    check("api proxied through frontend", code == 401 and "error" in proxied,
          f"{code} {str(proxied)[:80]}")

    print("== 7. AI analyst ==")
    code, ans = api(B, "POST", "/api/v1/intelligence/query", admin,
                    {"question": "what is our operational backlog looking like?"})
    ans = ans.get("data") or {}
    figs = ans.get("figures", [])
    check("AI answers with figures", code == 200 and len(figs) > 0, str(figs)[:120])
    check("AI evidence present", bool(ans.get("evidence")), "")

    print("== 8. permissions ==")
    code, _ = api(B, "GET", "/api/v1/admin/users", viewer)
    check("viewer denied admin route", code == 403)
    code, ans2 = api(B, "POST", "/api/v1/intelligence/query", viewer,
                     {"question": "how long do pull requests take to merge?"})
    ans2 = ans2.get("data") or {}
    check("viewer AI eng-scoped refused", code == 200 and ans2.get("refused") is True,
          str(ans2.get("answer", ""))[:100])
    code, _ = api(B, "GET", "/api/v1/operations/overview", None)
    check("unauthenticated rejected", code == 401)

    print("== 9. audit trail ==")
    code, logs = api(B, "GET", "/api/v1/admin/audit-logs?action=intelligence.query", admin)
    n = len(logs.get("data", []))
    check("intelligence.query audited", code == 200 and n >= 1, f"{n} rows")
    code, logs = api(B, "GET", "/api/v1/admin/audit-logs?action=integration.created", admin)
    n = len(logs.get("data", []))
    check("integration.created audited", code == 200 and n >= 1, f"{n} rows")

    print("== 10. metrics ==")
    code, text = api(B, "GET", "/metrics", raw=True)
    check("api /metrics exposes workscope_", code == 200 and b"workscope_" in text)
    # Prefer the end-to-end proof: Prometheus scraping the worker target.
    ok = False
    code, targets = api("http://localhost:9090", "GET",
                        "/api/v1/query?query=up%7Bjob%3D%22workscope-ingestion%22%7D")
    if code == 200:
        results = (targets.get("data") or {}).get("result") or []
        ok = any((r.get("value") or [None, "0"])[1] == "1" for r in results)
    if not ok:
        # Fallback: exec into the worker container directly. Docker Desktop's
        # Windows pipe can hang, so also try the WSL integration.
        ingestion = args.pg_container.replace("postgres", "ingestion")
        for cmd in [
            ["docker", "exec", ingestion, "wget", "-qO-", "http://localhost:8090/metrics"],
            ["wsl", "-e", "docker", "exec", ingestion, "wget", "-qO-", "http://localhost:8090/metrics"],
        ]:
            try:
                out = subprocess.run(cmd, capture_output=True, timeout=30)
                if b"workscope_" in out.stdout:
                    ok = True
                    break
            except Exception:
                continue
    check("worker /metrics exposes workscope_", ok)

    print(f"\n{len(passed)} passed, {len(failed)} failed")
    if failed:
        print("FAILED:", ", ".join(failed))
        sys.exit(1)


if __name__ == "__main__":
    main()
