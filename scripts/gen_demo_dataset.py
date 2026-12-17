#!/usr/bin/env python3
"""Generate the WorkScope demo dataset (spec §19).

Deterministic (seed=42) synthetic CSVs authored with real stories so the demo
has something to find:

  * Support Tier-1 backlog is GROWING — created outpaces resolved for the last
    ~6 weeks, with an elevated reopen rate on "access" requests.
  * IT Operations is healthy — fast, steady resolution.
  * Facilities has a maintenance spike ~3 weeks ago (resolved fine).
  * "legacy-billing" repo has old unclosed issues + slow PR review;
    "checkout-web" is healthy (fixture SQL, not the GitHub connector — that
    needs a live token).

Outputs into docs/datasets/:
  members.csv            250 members, 8 departments, 20 teams (~140 github logins)
  operations.csv         ~900 operational requests over ~120 days
  github-fixture.sql     repositories + issues + PRs fixture (demo-only)
"""
import csv
import random
import os
from datetime import datetime, timedelta, timezone

random.seed(42)
HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.normpath(os.path.join(HERE, "..", "docs", "datasets"))
os.makedirs(OUT, exist_ok=True)

NOW = datetime(2026, 6, 15, 12, 0, 0, tzinfo=timezone.utc)

ORG_TREE = {
    "Engineering": ["Platform", "Web", "API", "Mobile"],
    "Product": ["Product", "Design"],
    "Customer Support": ["Tier-1", "Tier-2", "Escalations"],
    "IT Operations": ["Helpdesk", "Infrastructure"],
    "Facilities": ["Facilities"],
    "Finance": ["Finance"],
    "People": ["People"],
    "Sales": ["Sales-North", "Sales-South"],
}
HEADCOUNT = {
    "Engineering": 80, "Product": 30, "Customer Support": 60,
    "IT Operations": 25, "Facilities": 15, "Finance": 12,
    "People": 12, "Sales": 16,
}
ROLES = ["engineer", "senior", "lead", "manager", "analyst", "specialist"]

FIRST = ["Alex","Sam","Jordan","Riley","Casey","Morgan","Taylor","Jamie","Avery","Quinn",
         "Robin","Dakota","Skyler","Emerson","Finley","Harper","Rowan","Sage","Ellis","Marlow",
         "Priya","Anaya","Rohan","Vikram","Meera","Kiran","Aditi","Nikhil","Sara","Imran",
         "Chen","Wei","Yuki","Akira","Hana","Kenji","Lina","Omar","Zara","Noah",
         "Emma","Liam","Olivia","Ava","Mia","Ethan","Lucas","Sofia","Isla","Freya"]
LAST = ["Sharma","Patel","Khan","Nguyen","Tanaka","Sato","Kim","Park","Ali","Hassan",
        "Okafor","Mensah","Silva","Santos","Costa","Rossi","Bianchi","Muller","Schmidt","Novak",
        "Kovac","Horvat","Smith","Jones","Brown","Taylor","Wilson","Davies","Evans","Thomas",
        "O'Brien","Murphy","Kelly","Ryan","Walsh","Byrne","Connor","Doyle","McCarthy","Lynch"]

def person(i):
    first, last = FIRST[i % len(FIRST)], LAST[(i * 7) % len(LAST)]
    return f"{first}.{last}.{i}@acme.demo", f"{first} {last}", f"{first.lower()}{last.lower()}{i}"

# --- members.csv ----------------------------------------------------------
rows = []
i = 0
for dept, teams in ORG_TREE.items():
    base = HEADCOUNT[dept] // len(teams)
    for t, team in enumerate(teams):
        n = base + (1 if t < HEADCOUNT[dept] % len(teams) else 0)
        for _ in range(n):
            email, name, gh = person(i)
            github = gh if (dept in ("Engineering", "Product") or random.random() < 0.15) else ""
            rows.append({
                "email": email, "name": name, "department": dept, "team": team,
                "role": random.choice(ROLES), "employee_id": f"EMP-{1000+i}",
                "github": github,
            })
            i += 1
with open(os.path.join(OUT, "members.csv"), "w", newline="") as f:
    w = csv.DictWriter(f, fieldnames=["email","name","department","team","role","employee_id","github"])
    w.writeheader()
    w.writerows(rows)
print(f"members.csv: {len(rows)} rows")

# --- operations.csv -------------------------------------------------------
reqs = []
rid = 0
def emit(dept, cat, days_ago, status, prio, resolve_days=None):
    global rid
    rid += 1
    created = NOW - timedelta(days=days_ago, hours=random.randint(0, 20))
    resolved = ""
    if status in ("resolved",) and resolve_days is not None:
        resolved = (created + timedelta(days=resolve_days, hours=random.randint(0, 10))).isoformat()
    reqs.append({
        "request_id": f"REQ-{5000+rid}", "category": cat, "status": status,
        "priority": prio, "department": dept,
        "created_at": created.isoformat(), "resolved_at": resolved,
    })

CATS = {
    "Customer Support": ["access", "billing", "software", "hardware"],
    "IT Operations":    ["access", "hardware", "software", "network"],
    "Facilities":       ["maintenance", "safety", "cleaning"],
    "People":           ["onboarding", "benefits", "policy"],
    "Finance":          ["expenses", "invoices", "payroll"],
}
PRIO = ["low", "medium", "high", "urgent"]

for day in range(120, -1, -1):
    # IT Operations: steady, healthy — ~3/day, resolved in <2d
    for _ in range(random.randint(2, 4)):
        st = "resolved" if random.random() < 0.9 or day > 3 else "open"
        emit("IT Operations", random.choice(CATS["IT Operations"]), day, st,
             random.choice(PRIO), random.uniform(0.1, 2.0) if st == "resolved" else None)

    # Customer Support Tier-1 story: backlog GROWING — creation volume rises
    # over the last 6 weeks while resolution rate stays flat.
    recent_boost = max(0, (42 - day)) / 42.0  # ramps up inside last 42 days
    n = int(random.uniform(3, 5) + recent_boost * random.uniform(3, 6))
    for _ in range(n):
        resolved_prob = max(0.35, 0.85 - recent_boost * 0.5)
        st = "resolved" if random.random() < resolved_prob else random.choice(["open", "in_progress"])
        if day <= 3 and random.random() < 0.5:
            st = random.choice(["open", "in_progress"])
        # "access" reopens are the story's smoking gun
        cat = random.choice(CATS["Customer Support"])
        if cat == "access" and st == "resolved" and random.random() < 0.18:
            st = "reopened"
        emit("Customer Support", cat, day, st, random.choice(PRIO),
             random.uniform(0.5, 6.0) if st == "resolved" else None)

    # Facilities: maintenance spike ~3 weeks ago, otherwise light.
    spike = 8 if 20 <= day <= 24 else random.randint(0, 2)
    for _ in range(spike):
        st = "resolved" if random.random() < 0.9 else "open"
        emit("Facilities", random.choice(CATS["Facilities"]), day, st,
             random.choice(PRIO), random.uniform(1.0, 5.0) if st == "resolved" else None)

    # People + Finance: light, healthy.
    for dept in ("People", "Finance"):
        if random.random() < 0.5:
            st = "resolved" if random.random() < 0.85 else "open"
            emit(dept, random.choice(CATS[dept]), day, st,
                 random.choice(PRIO), random.uniform(0.5, 4.0) if st == "resolved" else None)

reqs.sort(key=lambda r: r["created_at"])
with open(os.path.join(OUT, "operations.csv"), "w", newline="") as f:
    w = csv.DictWriter(f, fieldnames=["request_id","category","status","priority","department","created_at","resolved_at"])
    w.writeheader()
    w.writerows(reqs)
print(f"operations.csv: {len(reqs)} rows")

# --- github-fixture.sql ---------------------------------------------------
# Demo-only fixture for engineering analytics (the real path is the GitHub
# connector, which needs a live token). Stories:
#   legacy-billing — old open issues, slow PR merge times
#   checkout-web   — healthy: quick resolution + fast merges
#   platform-api   — middling
sql = [
"-- Demo fixture: engineering analytics (org slug 'acme'). Demo-only — bypasses",
"-- connector lineage; the production path is the GitHub connector.",
"WITH org AS (SELECT id FROM organisations WHERE slug = 'acme')",
"INSERT INTO repositories (organisation_id, data_source_id, external_id, name, full_name, default_branch)",
"SELECT org.id, NULL, r.ext, r.name, r.full_name, 'main'",
"FROM org, (VALUES",
"    ('legacy-billing', 'legacy-billing', 'acme/legacy-billing'),",
"    ('checkout-web',   'checkout-web',   'acme/checkout-web'),",
"    ('platform-api',   'platform-api',   'acme/platform-api')",
"  ) AS r(ext, name, full_name)",
"WHERE NOT EXISTS (SELECT 1 FROM repositories",
"                  WHERE organisation_id = org.id AND name = r.name);",
"",
"CREATE TEMP TABLE IF NOT EXISTS demo_repos AS",
"SELECT r.id, r.name FROM repositories r",
"JOIN organisations o ON o.id = r.organisation_id AND o.slug = 'acme'",
"WHERE r.name IN ('legacy-billing','checkout-web','platform-api');",
]
issues = []
pid = 0
for repo, spec in {
    "legacy-billing": dict(open_old=18, open_new=6, closed=24, res_days=(20, 60)),
    "checkout-web":   dict(open_old=1,  open_new=9, closed=60, res_days=(1, 5)),
    "platform-api":   dict(open_old=6,  open_new=8, closed=30, res_days=(4, 14)),
}.items():
    for k in range(spec["open_old"]):
        pid += 1
        d = random.randint(45, 110)
        issues.append(f"((SELECT id FROM demo_repos WHERE name='{repo}'), 'ISS-{pid}', 'Stale defect {pid}', 'open', 'bug', now()-interval '{d} days', NULL)")
    for k in range(spec["open_new"]):
        pid += 1
        d = random.randint(1, 12)
        issues.append(f"((SELECT id FROM demo_repos WHERE name='{repo}'), 'ISS-{pid}', 'Recent bug {pid}', 'open', 'bug', now()-interval '{d} days', NULL)")
    for k in range(spec["closed"]):
        pid += 1
        d_open = random.randint(30, 100)
        d_res = random.randint(*spec["res_days"])
        issues.append(f"((SELECT id FROM demo_repos WHERE name='{repo}'), 'ISS-{pid}', 'Resolved issue {pid}', 'closed', 'bug', now()-interval '{d_open} days', now()-interval '{max(1, d_open - d_res)} days')")
sql.append("INSERT INTO issues (repository_id, external_id, title, state, category, created_at, closed_at)")
sql.append("SELECT * FROM (VALUES")
sql.append(",\n".join(issues))
sql.append(") AS v(repository_id, external_id, title, state, category, created_at, closed_at)")
sql.append("ON CONFLICT DO NOTHING;")

prs = []
for repo, spec in {
    "legacy-billing": dict(open=7, merged=20, merge_days=(8, 25)),
    "checkout-web":   dict(open=4, merged=70, merge_days=(0.3, 1.5)),
    "platform-api":   dict(open=5, merged=35, merge_days=(1.5, 6)),
}.items():
    for k in range(spec["open"]):
        pid += 1
        d = random.randint(5, 40)
        prs.append(f"((SELECT id FROM demo_repos WHERE name='{repo}'), 'PR-{pid}', 'open', now()-interval '{d} days', NULL)")
    for k in range(spec["merged"]):
        pid += 1
        d_open = random.randint(20, 90)
        d_merge = random.uniform(*spec["merge_days"])
        prs.append(f"((SELECT id FROM demo_repos WHERE name='{repo}'), 'PR-{pid}', 'merged', now()-interval '{d_open} days', now()-interval '{max(1, int(d_open - d_merge))} days')")
sql.append("INSERT INTO pull_requests (repository_id, external_id, state, created_at, merged_at)")
sql.append("SELECT * FROM (VALUES")
sql.append(",\n".join(prs))
sql.append(") AS v(repository_id, external_id, state, created_at, merged_at)")
sql.append("ON CONFLICT DO NOTHING;")
with open(os.path.join(OUT, "github-fixture.sql"), "w") as f:
    f.write("\n".join(sql) + "\n")
print(f"github-fixture.sql: {len(issues)} issues, {len(prs)} PRs across 3 repos")
