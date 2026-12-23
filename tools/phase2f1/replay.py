#!/usr/bin/env python3
"""Phase 2-F.1 baseline vs Decode/Encode regression replay.

Inputs are the external Phase 2-E corpus and the pinned descriptor. This tool
never vendors or commits the raw samples. It compares only the public Decode /
Encode operations; historical Parse/Validate metrics are no longer applicable.
Per-row JSONL and CSV evidence is written only to --out.
"""
import argparse
import collections
import csv
import hashlib
import json
import os
import subprocess as sp
import sys
import tempfile
import zipfile
from pathlib import Path

HERE = Path(__file__).resolve().parent
CONTEXTS_SHA = "0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95"
SAMPLES_SHA = "4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb"
DESCRIPTOR_SHA = "0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6"


def read_csv(path):
    with path.open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def build_cases(samples, rows):
    cases = []
    for index, row in enumerate(rows):
        sample = samples[int(row["id"]) - 1]
        cases.append({
            "row": index,
            "id": int(row["id"]),
            "sha256": sample["plain_sha256"],
            "message": sample["inventory_name"],
            "mode": "candidate" if json.loads(row["context"]) else "empty",
            "hex": sample["plain_hex"],
            "context": json.loads(row["context"]),
        })
    return cases


def run_revision(label, repo, ref, driver, descriptor, cases):
    if ref == "WORKTREE":
        work = Path(repo)
        cleanup = None
    else:
        cleanup = tempfile.TemporaryDirectory()
        work = Path(cleanup.name)
        archive = work / "src.zip"
        sp.run(["git", "-C", str(repo), "archive", "--format=zip", "-o", str(archive), ref], check=True)
        with zipfile.ZipFile(archive) as z:
            z.extractall(work)
    payload = json.dumps([{"row": c["row"], "hex": c["hex"], "context": c["context"]} for c in cases]).encode()
    env = dict(os.environ, GOWORK="off")
    output = sp.check_output(["go", "run", str(driver), str(descriptor)], input=payload, cwd=work, env=env)
    results = [json.loads(line) for line in output.splitlines()]
    if len(results) != len(cases):
        raise SystemExit(f"{label}: expected {len(cases)} results, got {len(results)}")
    if cleanup is not None:
        cleanup.cleanup()
    return results


def summarize_empty(cases, results, key_fn, rows):
    raw = collections.Counter()
    unique = collections.Counter()
    seen = set()
    for row, case, result in zip(rows, cases, results):
        if json.loads(row["context"]):
            continue
        label = key_fn(result)
        raw[label] += 1
        if case["sha256"] not in seen:
            unique[label] += 1
        seen.add(case["sha256"])
    return dict(raw), dict(unique)


def error_key(result, field):
    e = result.get(field)
    if not e:
        return ""
    return e.get("code", "")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--samples", required=True)
    ap.add_argument("--contexts", required=True)
    ap.add_argument("--descriptor", required=True)
    ap.add_argument("--baseline-repo", required=True)
    ap.add_argument("--baseline-ref", default="850655f74e7f0edb3954b1d563154743d258d57c")
    ap.add_argument("--new-repo", required=True)
    ap.add_argument("--new-ref", default="HEAD")
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    outdir = Path(args.out)
    outdir.mkdir(parents=True, exist_ok=True)
    samples_path = Path(args.samples)
    contexts_path = Path(args.contexts)
    descriptor = Path(args.descriptor)
    for path, expected, name in (
        (samples_path, SAMPLES_SHA, "samples.csv"),
        (contexts_path, CONTEXTS_SHA, "contexts.csv"),
        (descriptor, DESCRIPTOR_SHA, "descriptor"),
    ):
        if sha(path) != expected:
            raise SystemExit(f"unexpected {name} SHA-256")
    samples = read_csv(samples_path)
    rows = read_csv(contexts_path)
    if len(samples) != 408 or len(rows) != 848:
        raise SystemExit("unexpected corpus size")
    cases = build_cases(samples, rows)

    baseline = run_revision("baseline", args.baseline_repo, args.baseline_ref,
                            HERE / "baseline" / "main.go", descriptor, cases)
    new = run_revision("new", args.new_repo, args.new_ref,
                       HERE / "new" / "main.go", descriptor, cases)

    for name, results in (("baseline", baseline), ("new", new)):
        with (outdir / f"{name}.jsonl").open("w", encoding="utf-8") as f:
            for result in results:
                f.write(json.dumps(result, ensure_ascii=False) + "\n")

    mismatches = []
    for case, base, cur in zip(cases, baseline, new):
        for field in ("status", "decode_error", "encode_error", "encode_hex"):
            if base.get(field) != cur.get(field):
                mismatches.append((case["row"], case["id"], field, base.get(field), cur.get(field)))

    with (outdir / "comparison.csv").open("w", encoding="utf-8-sig", newline="") as f:
        w = csv.writer(f)
        w.writerow(["row", "id", "sha256", "message", "mode", "context",
                    "baseline_status", "baseline_decode_code", "baseline_encode_code", "baseline_encode_hex",
                    "new_status", "new_decode_code", "new_encode_code", "new_encode_hex"])
        for case, base, cur in zip(cases, baseline, new):
            w.writerow([
                case["row"], case["id"], case["sha256"], case["message"], case["mode"],
                json.dumps(case["context"], ensure_ascii=False),
                base.get("status"), error_key(base, "decode_error"), error_key(base, "encode_error"),
                base.get("encode_hex", ""),
                cur.get("status"), error_key(cur, "decode_error"), error_key(cur, "encode_error"),
                cur.get("encode_hex", ""),
            ])

    def strict_label(r):
        return r["status"]

    baseline_raw, baseline_unique = summarize_empty(cases, baseline, strict_label, rows)
    new_raw, new_unique = summarize_empty(cases, new, strict_label, rows)
    summary = {
        "cases": len(cases),
        "empty_rows": len([r for r in rows if not json.loads(r["context"])]),
        "baseline_empty_strict_raw": baseline_raw,
        "baseline_empty_strict_unique": baseline_unique,
        "new_empty_strict_raw": new_raw,
        "new_empty_strict_unique": new_unique,
        "strict_field_mismatches": len(mismatches),
    }
    (outdir / "summary.json").write_text(json.dumps(summary, indent=2, ensure_ascii=False), encoding="utf-8")

    print(json.dumps(summary, indent=2, ensure_ascii=False))
    if mismatches:
        print("STRICT MISMATCHES (first 20):")
        for m in mismatches[:20]:
            print(m)
    return 0 if not mismatches else 1


if __name__ == "__main__":
    sys.exit(main())
