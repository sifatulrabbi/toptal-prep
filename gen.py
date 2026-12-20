"""Writes the Phase 1 data files. All content is literal so the exercises are stable."""

import json
import os
import sys

root = sys.argv[1]
data = os.path.join(root, "data")
os.makedirs(data, exist_ok=True)
os.makedirs(os.path.join(root, "expected"), exist_ok=True)


def write(name, text):
    with open(os.path.join(data, name), "w", encoding="utf-8", newline="") as f:
        f.write(text)


write(
    "words.txt",
    """The quick brown fox jumps over the lazy dog. The dog barks; the fox runs!
A fox is quick, and a dog is lazy - or so the story goes.
Quick thinking beats lazy thinking, the Fox said.
"Is the dog asleep?" asked the fox. The dog was not.
""",
)

write(
    "numbers.txt",
    "42\n 17\n-7\n\n100\nabc\n12.5\n0\n+8\n  -15  \n3 4\n999999\n0x1F\n250\n64\n",
)

write(
    "a.txt",
    "ana@example.com\nBo@Example.com\n  carl@example.com\ndina@example.com\nana@example.com\nEVE@EXAMPLE.COM\nfrank@example.com\n",
)
write(
    "b.txt",
    "bo@example.com\neve@example.com \ngina@example.com\nhank@example.com\nCARL@example.com\ngina@example.com\n\nivan@example.com\n",
)

books = [
    (
        1,
        "Rivers of Glass",
        "Mira Okafor",
        2011,
        320,
        4.2,
        ["fiction", "drama"],
        "978-1-4028-0001-1",
    ),
    (
        2,
        "The Quiet Compiler",
        "Dev Anand",
        2018,
        280,
        4.6,
        ["programming", "go"],
        "978-1-4028-0002-8",
    ),
    (
        3,
        "Salt and Circuitry",
        "Mira Okafor",
        2019,
        410,
        3.9,
        ["fiction", "scifi"],
        None,
    ),
    (
        4,
        "Maps of Nowhere",
        "Lena Fischer",
        2016,
        198,
        4.0,
        ["travel"],
        "978-1-4028-0004-2",
    ),
    (
        5,
        "Concurrency by Hand",
        "Dev Anand",
        2021,
        350,
        4.8,
        ["programming", "go", "concurrency"],
        "978-1-4028-0005-9",
    ),
    (6, "A Field Guide to Errors", "Dev Anand", 2015, 240, 4.1, ["programming"], None),
    (
        7,
        "Winter Ledger",
        "Tomas Reyes",
        2009,
        290,
        3.5,
        ["fiction"],
        "978-1-4028-0007-3",
    ),
    (
        8,
        "The Second Draft",
        "Lena Fischer",
        2020,
        222,
        4.4,
        ["writing", "essays"],
        "978-1-4028-0008-0",
    ),
    (
        9,
        "Glasshouse Rules",
        "Mira Okafor",
        2016,
        305,
        4.5,
        ["fiction", "drama"],
        "978-1-4028-0009-7",
    ),
    (10, "Small Batches", "Priya Nair", 2022, 180, 4.3, ["cooking"], None),
    (
        11,
        "Indexes and Other Lies",
        "Tomas Reyes",
        2017,
        330,
        4.0,
        ["programming", "databases"],
        "978-1-4028-0011-0",
    ),
    (
        12,
        "Night Trains",
        "Lena Fischer",
        1998,
        260,
        3.8,
        ["travel", "essays"],
        "978-1-4028-0012-7",
    ),
]
out = []
for bid, title, author, year, pages, rating, tags, isbn in books:
    b = {
        "id": bid,
        "title": title,
        "author": author,
        "year": year,
        "pages": pages,
        "rating": rating,
        "tags": tags,
    }
    if isbn:
        b["isbn"] = isbn
    out.append(b)
write("books.json", json.dumps(out, indent=2) + "\n")

profiles = """[
  {"name": "Ana Lima", "email": "ana@example.com", "age": 31, "address": {"city": "Lisbon", "country": "PT"}, "newsletter": true},
  {"name": "Bo Chen", "age": null, "address": {"city": "Taipei", "country": "TW"}, "newsletter": false},
  {"name": "Carl Otto", "email": "carl@example.com", "address": {"country": "DE"}},
  {"name": "Dina Rao", "email": "", "age": 45, "newsletter": true},
  {"name": "Eve Stone", "email": "eve@example.com", "age": 0, "address": {"city": "Leeds", "country": "GB"}, "newsletter": false},
  {"name": "Farid Aziz", "email": null, "age": 27, "address": null}
]
"""
write("profiles.json", profiles)

events = [
    {"name": "Standup", "start": "2026-03-14 09:30", "duration": "15m"},
    {"name": "Design review", "start": "2026-03-14 11:00", "duration": "1h30m"},
    {"name": "Deploy window", "start": "2026-03-14 23:15", "duration": "2h"},
    {"name": "Retro", "start": "2026-03-16 16:00", "duration": "45m"},
    {"name": "Planning", "start": "2026-03-17 10:00", "duration": "2h15m"},
]
write("events.json", json.dumps(events, indent=2) + "\n")

write(
    "log.jsonl",
    """{"ts":"2026-12-01T08:00:01Z","level":"info","msg":"server started"}
{"ts":"2026-12-01T08:00:05Z","level":"info","msg":"connected to db"}
{"ts":"2026-12-01T08:02:11Z","level":"warn","msg":"slow query","ms":812}
{"ts":"2026-12-01T08:03:40Z","level":"error","msg":"payment gateway timeout"}

{"ts":"2026-12-01T08:04:02Z","level":"info","msg":"retry scheduled"}
{"ts":"2026-12-01T08:04:09Z","level":"info","msg":"retry ok"
{"ts":"2026-12-01T08:10:00Z","level":"debug","msg":"cache warm"}
{"ts":"2026-12-01T08:15:27Z","level":"warn","msg":"disk at 81%"}
not json at all
{"ts":"2026-12-01T08:20:00Z","level":"ERROR","msg":"upstream 502"}
{"ts":"2026-12-01T08:21:13Z","level":"info","msg":"user login","user":42}
{"ts":"2026-12-01T08:25:00Z","level":"info","msg":"user logout","user":42}
{"ts":"2026-12-01T08:30:45Z","level":"error","msg":"nil pointer in handler"}
{"ts":"2026-12-01T08:31:00Z","msg":"missing level"}
{"ts":"2026-12-01T08:40:00Z","level":"warn","msg":"disk at 85%"}
{"ts":"2026-12-01T08:45:10Z","level":"info","msg":"backup done"}
""",
)

write(
    "products.csv",
    """name,sku,stock,price,category
"Hammer, 16 oz",TL-100,25,12.99,tools
Screwdriver set,TL-101,8,24.50,tools
Tape measure,TL-102,40,7.25,tools
Work gloves,SF-200,abc,9.99,safety
Safety goggles,SF-201,3,14.00,safety
Ear plugs (50),SF-202,120,0.35,safety
LED bulb,EL-300,60,3.49,electrical
Extension cord,EL-301,12,N/A,electrical
"Wire, 14 AWG (50 ft)",EL-302,5,31.75,electrical
Paint brush,PT-400,0,4.80,paint
Roller kit,PT-401,-4,15.20,paint
Drop cloth,PT-402,9
Masking tape,PT-403,75,2.10,paint
Utility knife,TL-103,7,6.60,tools
""",
)

write(
    "timestamps.txt",
    """2026-12-01T09:15:00+06:00
2026-12-01T23:50:00-05:00
2026-12-02T00:10:00Z
2026-12-02T03:30:00+06:00
2026-12-02T18:45:00+01:00
2026-12-03T05:59:59+06:00
2026-12-03T06:00:00+06:00
2026-12-03T12:00:00Z
2026-12-04T22:30:00-08:00
2026-12-05T01:00:00+09:00
2026-12-06T10:10:10Z
2026-12-06T23:59:59+00:00
2026-12-07T00:00:00+06:00
2026-11-30T20:00:00-06:00
2026-12-08T08:08:08+05:30
""",
)
print("phase 1 data written to", data)

# self-check: every file must match the checksum the expected outputs were built from
import hashlib

CHECKSUMS = {
    "a.txt": "f721a38e735afd31",
    "b.txt": "cac48b025645a13f",
    "books.json": "a8959a318dc027f3",
    "events.json": "b5aadb89de5b2061",
    "log.jsonl": "782e7d0f45dc9457",
    "numbers.txt": "e665a61682bcd616",
    "products.csv": "10bbf0d939bfe2a3",
    "profiles.json": "44fab5175491ac31",
    "timestamps.txt": "2c750e9b4440d8a5",
    "words.txt": "f7a87a6f6708ec0c",
}
for name, want in CHECKSUMS.items():
    got = hashlib.sha256(open(os.path.join(data, name), "rb").read()).hexdigest()[:16]
    print("OK      " if got == want else "MISMATCH", name)
