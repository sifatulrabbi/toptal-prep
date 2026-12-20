"""Generates the Phase 2 datasets. Seeded, so the files are reproducible."""

import csv
import json
import os
import random
import sys
from datetime import datetime, timedelta, timezone

root = sys.argv[1] if len(sys.argv) > 1 else "."

FIRST = [
    "Ayesha",
    "Rahim",
    "Karim",
    "Sadia",
    "Tania",
    "Imran",
    "Nabila",
    "Farhan",
    "Lena",
    "Tomas",
    "Mira",
    "Dev",
    "Priya",
    "Jonas",
    "Elif",
    "Marta",
    "Omar",
    "Hana",
    "Luis",
    "Chen",
    "Sofia",
    "Arif",
    "Nadia",
    "Pavel",
    "Ines",
    "Yusuf",
    "Kofi",
    "Greta",
    "Rafiq",
    "Shirin",
]
LAST = [
    "Rahman",
    "Islam",
    "Akter",
    "Hossain",
    "Fischer",
    "Reyes",
    "Okafor",
    "Anand",
    "Nair",
    "Berg",
    "Kaya",
    "Silva",
    "Haddad",
    "Sato",
    "Lopez",
    "Wei",
    "Costa",
    "Khan",
    "Novak",
    "Mensah",
    "Lund",
    "Chowdhury",
]


def mkdir(name):
    d = os.path.join(root, name)
    os.makedirs(os.path.join(d, "expected"), exist_ok=True)
    return d


def offset_str(dt_utc, hours):
    tz = timezone(timedelta(hours=hours))
    local = dt_utc.astimezone(tz)
    s = local.strftime("%Y-%m-%dT%H:%M:%S")
    if hours == 0:
        return s + "Z"
    sign = "+" if hours > 0 else "-"
    return f"{s}{sign}{abs(hours):02d}:00"


# ---------------------------------------------------------------- problem 1
def problem1():
    rng = random.Random(101)
    d = mkdir("p1-orders")
    countries = ["BD", "DE", "US", "GB", "JP", "BR", "NL", "CA"]
    customers = []
    for i in range(1, 121):
        customers.append(
            {
                "id": f"C-{i:03d}",
                "name": f"{rng.choice(FIRST)} {rng.choice(LAST)}",
                "country": rng.choice(countries),
            }
        )
    catalog_names = [
        "Desk lamp",
        "USB-C cable",
        "Notebook A5",
        "Gel pen set",
        "Monitor stand",
        "Laptop sleeve",
        "Wireless mouse",
        "Keyboard",
        "Webcam",
        "Headset",
        "Power strip",
        "Desk mat",
        "Cable clips",
        "Phone stand",
        "Sticky notes",
        "Whiteboard markers",
        "Backpack",
        "Water bottle",
        "Mug",
        "Screen cleaner",
        "HDMI cable",
        "Ethernet cable",
        "Footrest",
        "Document tray",
        "Stapler",
    ]
    catalog = [
        {"sku": f"SKU-{100 + i}", "name": n, "price": rng.randrange(299, 12999)}
        for i, n in enumerate(catalog_names)
    ]
    start = datetime(2026, 7, 1, tzinfo=timezone.utc)
    span = int((datetime(2026, 12, 1, tzinfo=timezone.utc) - start).total_seconds())
    offsets = [6, 1, -5, 0, 9]
    statuses = (
        ["completed"] * 70 + ["cancelled"] * 12 + ["refunded"] * 8 + ["pending"] * 10
    )
    orders = []
    boundary = [
        datetime(2026, 8, 1, 2, 30, tzinfo=timezone.utc) - timedelta(hours=6),
        datetime(2026, 9, 1, 0, 10, tzinfo=timezone.utc) - timedelta(hours=1),
        datetime(2026, 10, 31, 22, 0, tzinfo=timezone.utc) + timedelta(hours=5),
        datetime(2026, 11, 1, 3, 0, tzinfo=timezone.utc) - timedelta(hours=9),
        datetime(2026, 9, 30, 23, 59, 59, tzinfo=timezone.utc),
    ]
    for i in range(1, 321):
        when = start + timedelta(seconds=rng.randrange(span))
        off = rng.choice(offsets)
        if i <= len(boundary):
            when = boundary[i - 1]
            off = [6, 1, -5, 9, 0][i - 1]
        cust = rng.choice(customers)
        items = []
        for prod in rng.sample(catalog, rng.randint(1, 4)):
            items.append(
                {
                    "sku": prod["sku"],
                    "name": prod["name"],
                    "qty": rng.randint(1, 5),
                    "unit_price_cents": prod["price"],
                }
            )
        status = rng.choice(statuses)
        if i <= len(boundary):
            status = "completed"
        orders.append(
            {
                "id": f"ORD-{i:05d}",
                "customer": dict(cust),
                "status": status,
                "created_at": offset_str(when, off),
                "items": items,
                "shipping_cents": rng.choice([0, 0, 499, 799, 1299]),
                "coupon": rng.choice([None, None, None, "WELCOME10", "FREESHIP"]),
            }
        )
    # a few customers who order again within days
    for k in range(8):
        base = orders[40 + k * 17]
        base["status"] = "completed"
        again = json.loads(json.dumps(base))
        again["id"] = f"ORD-{321 + k:05d}"
        t = datetime.fromisoformat(
            base["created_at"].replace("Z", "+00:00")
        ) + timedelta(hours=rng.randint(5, 150))
        again["created_at"] = offset_str(
            t.astimezone(timezone.utc), rng.choice(offsets)
        )
        orders.append(again)
    # dirty statuses
    for idx, variant in zip(
        rng.sample(range(len(orders)), 10),
        [
            "Completed",
            "COMPLETED",
            " completed",
            "completed ",
            "Cancelled",
            "REFUNDED",
            "Completed",
            " pending ",
            "COMPLETED",
            "Refunded",
        ],
    ):
        orders[idx]["status"] = variant
    # empty item lists
    for idx in rng.sample(range(len(orders)), 5):
        orders[idx]["items"] = []
    rng.shuffle(orders)
    # exact duplicates
    for idx in rng.sample(range(len(orders)), 6):
        orders.insert(rng.randrange(len(orders)), json.loads(json.dumps(orders[idx])))
    with open(os.path.join(d, "orders.json"), "w") as f:
        json.dump(orders, f, indent=2)
        f.write("\n")


# ---------------------------------------------------------------- problem 2
def problem2():
    rng = random.Random(202)
    d = mkdir("p2-reconciliation")
    companies = [
        "Acme Ltd",
        "Borealis GmbH",
        "Cedar & Co",
        "Delta Foods",
        "Evergreen LLC",
        "Fjord AS",
        "Gamma Labs",
        "Harbor Inc",
        "Indigo SA",
        "Juniper Ltd",
        "Kestrel BV",
        "Lumen Co",
        "Meridian Ltd",
        "Nimbus GmbH",
        "Orchid Ltd",
        "Pioneer Inc",
        "Quartz AG",
        "Riverside Co",
        "Summit LLC",
        "Tidal Ltd",
    ]
    day0 = datetime(2026, 10, 1)
    ledger = []
    for i in range(1, 181):
        ledger.append(
            {
                "entry_id": f"L-{i:04d}",
                "date": day0 + timedelta(days=rng.randrange(56)),
                "reference": f"INV-{1000 + i}",
                "customer": rng.choice(companies),
                "cents": rng.randrange(5000, 950000),
            }
        )
    # two ambiguous situations for amount matching
    amb1 = day0 + timedelta(days=20)
    ledger.append(
        {
            "entry_id": "L-0181",
            "date": amb1 + timedelta(days=1),
            "reference": "INV-1181",
            "customer": "Acme Ltd",
            "cents": 432100,
        }
    )
    ledger.append(
        {
            "entry_id": "L-0182",
            "date": amb1,
            "reference": "INV-1182",
            "customer": "Acme Ltd",
            "cents": 432100,
        }
    )
    amb2 = day0 + timedelta(days=33)
    ledger.append(
        {
            "entry_id": "L-0184",
            "date": amb2,
            "reference": "INV-1184",
            "customer": "Lumen Co",
            "cents": 87650,
        }
    )
    ledger.append(
        {
            "entry_id": "L-0183",
            "date": amb2,
            "reference": "INV-1183",
            "customer": "Lumen Co",
            "cents": 87650,
        }
    )

    idx = list(range(180))
    rng.shuffle(idx)
    kinds = {}
    for n, i in enumerate(idx):
        kinds[i] = (
            "mismatch"
            if n < 14
            else "fuzzy"
            if n < 30
            else "ledger_only"
            if n < 42
            else "exact"
        )

    def fmt_amount(cents, fancy):
        whole, frac = divmod(cents, 100)
        return f"{whole:,}.{frac:02d}" if fancy else f"{whole}.{frac:02d}"

    bank = []

    def add_bank(date, desc, cents=None, raw_amount=None, raw_date=None):
        bank.append(
            {
                "date": raw_date or date.strftime("%d/%m/%Y"),
                "description": desc,
                "amount": raw_amount
                if raw_amount is not None
                else fmt_amount(cents, rng.random() < 0.4),
            }
        )

    def ref_desc(e):
        ref = e["reference"]
        return rng.choice(
            [
                f"TRANSFER {ref} {e['customer'].upper()}",
                f"Payment ref: {ref.lower()}",
                f"{e['customer']} / {ref} / thank you",
                f"{ref} settlement",
            ]
        )

    exact_entries = []
    for i, e in enumerate(ledger[:180]):
        kind = kinds[i]
        if kind == "exact":
            add_bank(
                e["date"] + timedelta(days=rng.randint(0, 3)), ref_desc(e), e["cents"]
            )
            exact_entries.append(e)
        elif kind == "mismatch":
            delta = rng.choice([-250, -250, -1500, 1000, -9])
            add_bank(
                e["date"] + timedelta(days=rng.randint(0, 3)),
                ref_desc(e),
                e["cents"] + delta,
            )
        elif kind == "fuzzy":
            desc = rng.choice(
                [
                    f"CARD PAYMENT {rng.randrange(1000, 9999)}",
                    f"{e['customer'].upper()} TRANSFER",
                    "ONLINE BANKING PAYMENT",
                ]
            )
            add_bank(e["date"] + timedelta(days=rng.randint(-2, 2)), desc, e["cents"])
    add_bank(amb1 + timedelta(days=1), "ACME LTD TRANSFER", 432100)
    add_bank(amb2 + timedelta(days=1), "LUMEN CO TRANSFER", 87650)
    for _ in range(10):
        add_bank(
            day0 + timedelta(days=rng.randrange(58)),
            rng.choice(
                ["ATM DEPOSIT", "INTEREST", "CARD PAYMENT 0000", "REFUND REVERSAL"]
            ),
            rng.randrange(1000, 400000),
        )
    add_bank(day0 + timedelta(days=12), "TRANSFER INV-9901 UNKNOWN PAYER", 150000)
    add_bank(day0 + timedelta(days=40), "Payment ref: inv-9902", 99900)
    for e in rng.sample(exact_entries, 4):
        add_bank(
            e["date"] + timedelta(days=4),
            f"TRANSFER {e['reference']} {e['customer'].upper()} (RESENT)",
            e["cents"],
        )
    add_bank(day0 + timedelta(days=8), "CARD PAYMENT 4410", raw_amount="12,5O.00")
    add_bank(day0, "ONLINE BANKING PAYMENT", 64000, raw_date="31/02/2026")
    add_bank(day0 + timedelta(days=30), "ATM DEPOSIT", raw_amount="")
    rng.shuffle(bank)

    ledger_rows = [
        [
            e["entry_id"],
            e["date"].strftime("%Y-%m-%d"),
            e["reference"],
            e["customer"],
            fmt_amount(e["cents"], False),
        ]
        for e in sorted(ledger, key=lambda e: e["entry_id"])
    ]
    ledger_rows.insert(57, ["L-0900", "2026-10-19", "INV-1900", "Delta Foods", ""])
    ledger_rows.insert(131, ["L-0901", "2026-13-05", "INV-1901", "Fjord AS", "410.00"])
    with open(os.path.join(d, "ledger.csv"), "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["entry_id", "date", "reference", "customer", "amount"])
        w.writerows(ledger_rows)
    with open(os.path.join(d, "bank.csv"), "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["txn_id", "posted_at", "description", "amount"])
        for n, b in enumerate(bank):
            w.writerow([f"B-{90001 + n}", b["date"], b["description"], b["amount"]])


# ---------------------------------------------------------------- problem 3
def problem3():
    rng = random.Random(303)
    d = mkdir("p3-access-log")
    day = datetime(2026, 11, 20, tzinfo=timezone.utc)
    routes = [
        ("GET", lambda: f"/api/users/{rng.randrange(1, 5000)}", 30, 40, 0.004),
        ("GET", lambda: f"/api/users/{rng.randrange(1, 5000)}/orders", 14, 120, 0.02),
        ("GET", lambda: f"/api/orders/{rng.randrange(10000, 99999)}", 16, 70, 0.01),
        ("GET", lambda: "/api/products", 18, 55, 0.003),
        ("GET", lambda: f"/api/products/{rng.randrange(1, 400)}", 20, 35, 0.003),
        (
            "GET",
            lambda: (
                f"/api/search?q={rng.choice(['lamp', 'cable', 'desk', 'mug'])}&page={rng.randint(1, 5)}"
            ),
            12,
            260,
            0.06,
        ),
        ("POST", lambda: "/api/orders", 6, 180, 0.04),
    ]
    weights = [r[2] for r in routes]
    reqs = []

    def add(ts, ip, method, path, status, dur, user):
        reqs.append(
            {
                "ts": ts.strftime("%Y-%m-%dT%H:%M:%SZ"),
                "ip": ip,
                "method": method,
                "path": path,
                "status": status,
                "duration_ms": dur,
                "user_id": user,
            }
        )

    def normal_request(ts, ip, user):
        method, pathfn, _, base, err = rng.choices(routes, weights)[0]
        status = 200 if method == "GET" else 201
        r = rng.random()
        if r < err:
            status = rng.choice([500, 502, 503])
        elif r < err + 0.03:
            status = rng.choice([400, 404])
        dur = max(2, int(rng.lognormvariate(0, 0.6) * base))
        if status >= 500:
            dur *= 4
        add(ts, ip, method, pathfn(), status, dur, user)

    for u in range(1, 61):
        user = f"u_{u:02d}"
        ip = f"10.0.{u // 10}.{u}"
        for _ in range(rng.randint(1, 4)):
            t = (
                day
                + timedelta(hours=8)
                + timedelta(seconds=rng.randrange(int(11.5 * 3600)))
            )
            for k in range(rng.randint(3, 25)):
                normal_request(t, ip, user)
                gap = rng.randint(5, 480)
                if rng.random() < 0.04:
                    gap = rng.choice([1795, 1800, 1801, 1810])
                t += timedelta(seconds=gap)
    for _ in range(600):
        t = day + timedelta(hours=8) + timedelta(seconds=rng.randrange(12 * 3600))
        ip = f"172.16.{rng.randrange(8)}.{rng.randrange(1, 40)}"
        if rng.random() < 0.3:
            add(t, ip, "GET", "/health", 200, rng.randint(1, 4), None)
        else:
            normal_request(t, ip, None)

    def burst(ip, start, count, seconds):
        for k in range(count):
            t = start + timedelta(seconds=int(k * seconds / count))
            add(
                t,
                ip,
                "POST",
                "/api/login",
                rng.choice([401, 401, 401, 429]),
                rng.randint(20, 90),
                None,
            )

    burst("203.0.113.7", day + timedelta(hours=13, minutes=10), 90, 40)
    burst("198.51.100.23", day + timedelta(hours=16, minutes=42), 58, 55)
    burst("203.0.113.99", day + timedelta(hours=11, minutes=5), 48, 58)
    # 51 requests where no 60-second window holds more than 50
    slow = day + timedelta(hours=18, minutes=20)
    for k in range(50):
        add(
            slow + timedelta(seconds=k),
            "192.0.2.44",
            "POST",
            "/api/login",
            401,
            rng.randint(20, 90),
            None,
        )
    add(slow + timedelta(seconds=60), "192.0.2.44", "POST", "/api/login", 401, 33, None)

    reqs.sort(key=lambda r: r["ts"])
    # logs from several servers are interleaved, so order is only roughly chronological
    for i in range(0, len(reqs) - 6, 3):
        j = i + rng.randint(1, 5)
        if rng.random() < 0.35:
            reqs[i], reqs[j] = reqs[j], reqs[i]
    lines = [json.dumps(r, separators=(",", ":")) for r in reqs]
    for pos, bad in zip(
        sorted(rng.sample(range(len(lines)), 6)),
        [
            '{"ts":"2026-11-20T09:14:02Z","ip":"10.0.1.12","method":"GET","path":"/api/products"',
            "",
            "-- log rotated --",
            '{"ts":"not a time","ip":"10.0.2.20","method":"GET","path":"/health","status":200,"duration_ms":2,"user_id":null}',
            '{"ts":"2026-11-20T15:01:44Z","ip":"10.0.3.31","method":"GET","path":"/api/orders/55120","status":"200","duration_ms":61,"user_id":"u_31"}',
            "{}",
        ],
    ):
        lines.insert(pos, bad)
    with open(os.path.join(d, "requests.jsonl"), "w") as f:
        f.write("\n".join(lines) + "\n")


# ---------------------------------------------------------------- problem 4
def problem4():
    rng = random.Random(404)
    d = mkdir("p4-org-tree")
    depts = ["Engineering", "Sales", "Design", "Operations", "Finance"]
    emps = [
        {
            "id": 1,
            "name": "Shirin Akter",
            "manager": None,
            "dept": "Executive",
            "salary": 400000,
            "depth": 0,
        }
    ]
    for i, dept in enumerate(depts):
        emps.append(
            {
                "id": 2 + i,
                "name": f"{FIRST[i * 3]} {LAST[i * 2]}",
                "manager": 1,
                "dept": dept,
                "salary": rng.randrange(220, 261) * 1000,
                "depth": 1,
            }
        )
    dept_weights = [45, 22, 12, 15, 10]
    used = {e["name"] for e in emps}
    for eid in range(7, 111):
        dept = rng.choices(depts, dept_weights)[0]
        pool = [e for e in emps if e["dept"] == dept and e["depth"] < 6]
        mgr = rng.choices(pool, [1.0 / (1 + e["depth"]) ** 0.6 for e in pool])[0]
        name = f"{rng.choice(FIRST)} {rng.choice(LAST)}"
        while name in used:
            name = f"{rng.choice(FIRST)} {rng.choice(LAST)}"
        used.add(name)
        emps.append(
            {
                "id": eid,
                "name": name,
                "manager": mgr["id"],
                "dept": dept,
                "salary": rng.randrange(120, 321) * 500,
                "depth": mgr["depth"] + 1,
            }
        )
    # two pairs of people who share a name under the same manager
    sib = {}
    for e in emps:
        sib.setdefault(e["manager"], []).append(e)
    pairs = [v for k, v in sib.items() if k and len(v) >= 3][:2]
    for group in pairs:
        group[2]["name"] = group[0]["name"]
    extra = [
        (201, "Omar Haddad", 999, "Sales", 91000),
        (202, "Ines Costa", 201, "Sales", 64000),
        (203, "Kofi Mensah", 201, "Sales", 66500),
        (204, "Greta Lund", 998, "Design", 72000),
        (301, "Pavel Novak", 303, "Operations", 88000),
        (302, "Hana Sato", 301, "Operations", 79000),
        (303, "Luis Lopez", 302, "Operations", 81500),
        (304, "Elif Kaya", 302, "Operations", 60000),
    ]
    rows = [
        [
            e["id"],
            e["name"],
            e["manager"] or "",
            e["dept"],
            e["salary"],
            (datetime(2015, 1, 1) + timedelta(days=rng.randrange(4200))).strftime(
                "%Y-%m-%d"
            ),
        ]
        for e in emps
    ]
    for eid, name, mgr, dept, sal in extra:
        rows.append(
            [
                eid,
                name,
                mgr,
                dept,
                sal,
                (datetime(2019, 1, 1) + timedelta(days=rng.randrange(2500))).strftime(
                    "%Y-%m-%d"
                ),
            ]
        )
    rng.shuffle(rows)
    with open(os.path.join(d, "employees.csv"), "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["id", "name", "manager_id", "department", "salary", "hired"])
        w.writerows(rows)


# ---------------------------------------------------------------- problem 5
def problem5():
    rng = random.Random(505)
    d = mkdir("p5-inventory-api")
    cats = {
        "tools": (
            "TL",
            [
                "Claw hammer",
                "Screwdriver set",
                "Tape measure",
                "Utility knife",
                "Spirit level",
                "Hand saw",
                "Pliers",
                "Socket set",
            ],
        ),
        "electrical": (
            "EL",
            [
                "LED bulb",
                "Extension cord",
                "Wire reel",
                "Wall socket",
                "Cable ties",
                "Junction box",
                "Voltage tester",
            ],
        ),
        "paint": (
            "PT",
            [
                "Paint brush",
                "Roller kit",
                "Drop cloth",
                "Masking tape",
                "Primer 1L",
                "Sandpaper pack",
                "Paint tray",
            ],
        ),
        "safety": (
            "SF",
            [
                "Work gloves",
                "Safety goggles",
                "Ear plugs",
                "Dust mask",
                "Hard hat",
                "Knee pads",
                "Hi-vis vest",
            ],
        ),
        "garden": (
            "GD",
            [
                "Hand trowel",
                "Pruning shears",
                "Garden hose",
                "Watering can",
                "Rake",
                "Plant ties",
                "Seed tray",
            ],
        ),
    }
    products = []
    for cat, (prefix, names) in cats.items():
        for i, n in enumerate(names):
            products.append(
                {
                    "sku": f"{prefix}-{101 + i}",
                    "name": n,
                    "category": cat,
                    "price_cents": rng.randrange(149, 8999),
                    "active": True,
                }
            )
    for p in rng.sample(products, 5):
        p["active"] = False
    # equal prices so that tie-breaking by sku matters
    products[7]["price_cents"] = products[5]["price_cents"]
    with open(os.path.join(d, "products.json"), "w") as f:
        json.dump(products, f, indent=2)
        f.write("\n")
    rows = []
    start = datetime(2026, 11, 1, tzinfo=timezone.utc)
    targets = {
        products[2]["sku"]: 0,
        products[9]["sku"]: 3,
        products[17]["sku"]: 5,
        products[24]["sku"]: 2,
        products[30]["sku"]: 9,
    }
    for p in products:
        stock = rng.randint(20, 200)
        t = start + timedelta(minutes=rng.randrange(600))
        rows.append([p["sku"], "in", stock, t, "initial stock"])
        for _ in range(rng.randint(5, 14)):
            t += timedelta(minutes=rng.randrange(60, 4000))
            kind = rng.choices(["in", "out", "adjust"], [3, 6, 1])[0]
            if kind == "in":
                q = rng.randint(5, 60)
                stock += q
                rows.append(
                    [
                        p["sku"],
                        "in",
                        q,
                        t,
                        rng.choice(
                            ["supplier delivery", "restock", "return, undamaged"]
                        ),
                    ]
                )
            elif kind == "out":
                q = rng.randint(1, max(1, min(40, stock)))
                if q > stock:
                    continue
                stock -= q
                rows.append(
                    [
                        p["sku"],
                        "out",
                        q,
                        t,
                        rng.choice(["web order", "store sale", "bulk order, invoiced"]),
                    ]
                )
            else:
                q = rng.choice([-3, -2, -1, 1, 2])
                if stock + q < 0:
                    continue
                stock += q
                rows.append([p["sku"], "adjust", q, t, "stock count correction"])
        if p["sku"] in targets and stock > targets[p["sku"]]:
            t += timedelta(minutes=500)
            rows.append([p["sku"], "out", stock - targets[p["sku"]], t, "clearance"])
    for r in rng.sample(rows, 12):
        r[1] = rng.choice([r[1].upper(), r[1].capitalize()])
    t = start + timedelta(days=9)
    rows += [
        ["ZZ-999", "in", 10, t, "unknown product"],
        ["TL-999", "out", 2, t, "unknown product"],
        ["XX-001", "in", 5, t, "typo in sku"],
        ["EL-999", "adjust", 1, t, ""],
        ["GD-000", "in", 7, t, ""],
        ["TL-101", "in", "ten", t, "bad quantity"],
        ["PT-102", "out", "", t, "missing quantity"],
        ["SF-103", "in", "-", t, "bad quantity"],
        ["GD-104", "transfer", 4, t, "moved to store 2"],
        ["EL-102", "transfer", 6, t, "moved to store 2"],
        ["TL-103", "in", -5, t, "negative in"],
        ["PT-105", "out", -1, t, "negative out"],
        ["SF-101", "adjust", 0, t, "zero adjust"],
    ]
    rng.shuffle(rows)
    with open(os.path.join(d, "movements.csv"), "w", newline="") as f:
        w = csv.writer(f)
        w.writerow(["sku", "type", "qty", "at", "note"])
        for sku, kind, q, t, note in rows:
            w.writerow([sku, kind, q, t.strftime("%Y-%m-%dT%H:%M:%SZ"), note])


problem1()
problem2()
problem3()
problem4()
problem5()
print("phase 2 data written")

# self-check: every file must match the checksum the expected outputs were built from
import hashlib

CHECKSUMS = {
    "p1-orders/orders.json": "84eaaacedd411835",
    "p2-reconciliation/bank.csv": "7d46d35dbd77a847",
    "p2-reconciliation/ledger.csv": "11f3f0ce0966788a",
    "p3-access-log/requests.jsonl": "2f1b9d13b35a65e3",
    "p4-org-tree/employees.csv": "0c7ad48786c07789",
    "p5-inventory-api/movements.csv": "6fee854c3b786233",
    "p5-inventory-api/products.json": "79c697c4a470d099",
}
for name, want in CHECKSUMS.items():
    got = hashlib.sha256(open(os.path.join(root, name), "rb").read()).hexdigest()[:16]
    print("OK      " if got == want else "MISMATCH", name)
