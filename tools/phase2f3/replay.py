"""Run with the two phase2f2 driver executables and external, pinned inputs."""
import csv
import json
import subprocess
import sys
from collections import Counter
from pathlib import Path

if len(sys.argv) != 7:
    sys.exit("replay.py CORPUS OLD_DRIVER NEW_DRIVER OLD_PB NEW_PB OUTPUT_DIR")
corpus, old, new, v5, v7, out = map(Path, sys.argv[1:])
sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "phase2f2"))
import replay as base
from google.protobuf.descriptor_pb2 import FileDescriptorSet
from nascodec.v1 import nas_options_pb2 as contract

out.mkdir(exist_ok=True, parents=True)
samples, contexts = corpus / "samples.csv", corpus / "contexts.csv"
for path, digest in [(samples, base.SAMPLES_SHA), (contexts, base.CONTEXTS_SHA),
                     (v5, "520273add0f33b7f72fa9397eb0d24687445ec4a3711878462935c1e8d29a5f6"),
                     (v7, "a491e4043069496f92829e358a674cd48d487e8b3cf05cec8a3729b58cffed08")]:
    if base.sha(path) != digest:
        sys.exit(f"SHA mismatch: {path}")
cases = base.build_cases(base.read_csv(samples), base.read_csv(contexts))
payload = json.dumps(cases)
relations = {}


def reset(msg, rule=""):
    if msg.DESCRIPTOR.name == "NasConditionBinding":
        relations.setdefault(rule, set()).add(msg.presence_relation)
        msg.presence_relation = 3
    for field, value in msg.ListFields():
        if field.message_type:
            for child in value if field.is_repeated else [value]:
                reset(child, getattr(child, "id", rule))


schema = FileDescriptorSet.FromString(v7.read_bytes())
for file in schema.file:
    if file.options.HasExtension(contract.nas_file):
        reset(file.options.Extensions[contract.nas_file])
exp = out / "experimental.pb"
exp.write_bytes(schema.SerializeToString())
groups = {}
for key, driver, pb in [('A', old, v5), ('B', new, v7), ('C', old, v7),
                        ('D', new, v5), ('E', new, exp)]:
    r = subprocess.run([str(driver.resolve()), str(pb), base.sha(pb)],
                       text=True, input=payload, capture_output=True)
    if key in "CD":
        if not r.returncode or "UNSUPPORTED_REGISTRY_VERSION" not in r.stderr:
            sys.exit(f"{key}: expected Registry rejection")
        continue
    r.check_returncode()
    rows = list(map(json.loads, r.stdout.splitlines()))
    if len(rows) != 848 or any(x['row'] != i for i, x in enumerate(rows)):
        sys.exit(f"{key}: misaligned output")
    groups[key] = rows
    (out / (key + ".jsonl")).write_text(r.stdout, encoding="utf8")

failed = groups['A'] != groups['E']
data = list(zip(cases, groups['A'], groups['B'], strict=True))
raw = [r for r in data if r[0]['mode'] == 'empty']
unique = list({r[0]['sha256']: r for r in raw}.values())
for subset in [raw, unique, data]:
    print(len(subset), Counter(y['status'] for _, x, y in subset),
          Counter((y.get('validate_error') or {}).get('code', 'PASS')
                  for _, x, y in subset if y['parse_ok']))
with (out / "comparison.csv").open("w", newline="", encoding="utf8") as f:
    w = csv.writer(f)
    w.writerow(["row", "id", "sha256", "before", "after", "old_error", "new_error", "relation_ids"])
    for case, x, y in data:
        a, b = base.first_strict_error(x) or {}, base.first_strict_error(y) or {}
        w.writerow([case["row"], case["id"], case["sha256"], x["status"], y["status"],
                    json.dumps(a), json.dumps(b), sorted(relations.get(a.get("rule"), []))])
        if (x['parse_ok'] != y['parse_ok'] or y['status'] == 'DIFF'
                or x['status'] == 'MATCH' and y['status'] != 'MATCH'
                or not y['parse_decode_equivalent']):
            failed = True
if failed:
    sys.exit("Regression detected. Inspect the local comparison.")
