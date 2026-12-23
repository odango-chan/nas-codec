#!/usr/bin/env python3
"""Phase 2-F.2 baseline / descriptor / codec regression replay.

Runs the external Phase 2-E corpus against the pre-Phase-2-F.2 code and the
Phase 2-F.2 code, each with its own explicitly supplied descriptor and
expected SHA-256. The default experiment set is:

  A = old code + old descriptor
  B = old code + new descriptor
  C = new code + new descriptor

Nothing from the corpus is vendored here. Per-row evidence is written only to
--out. Every descriptor file is checked against the SHA-256 supplied for that
side before any Go process runs, so a mismatched or skipped compatibility check
cannot be reported as success.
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
TARGET_FIELDS = {
    "identity_digit_1",
    "odd_even_indication",
    "supi_format",
    "suci_spare_bit8",
    "suci_spare_bit4",
    "mauri",
    "mac_spare_bits",
    "no_identity_spare_bits",
    "eui64_spare_bits",
}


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


def run_revision(label, repo, ref, driver, descriptor, descriptor_sha, cases):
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
    output = sp.check_output(
        ["go", "run", str(driver), str(descriptor), descriptor_sha],
        input=payload,
        cwd=work,
        env=env,
    )
    results = [json.loads(line) for line in output.splitlines()]
    if len(results) != len(cases):
        raise SystemExit(f"{label}: expected {len(cases)} results, got {len(results)}")
    if cleanup is not None:
        cleanup.cleanup()
    return results


def error_key(result, field):
    e = result.get(field)
    if not e:
        return ""
    return e.get("code", "")


def first_strict_error(result):
    return result.get("decode_error") or result.get("encode_error")


def target_errors(result):
    out = set()
    for phase in ("decode_error", "encode_error"):
        e = result.get(phase)
        if e and e.get("code") == "MISSING_MANDATORY" and e.get("field") in TARGET_FIELDS:
            out.add((phase, e.get("field", ""), e.get("rule", "")))
    return out


def subset_indices(rows, cases, mode):
    if mode == "all":
        return list(range(len(rows)))
    if mode == "empty":
        return [i for i, row in enumerate(rows) if not json.loads(row["context"])]
    if mode == "empty_unique":
        seen = set()
        out = []
        for i, row in enumerate(rows):
            if json.loads(row["context"]):
                continue
            if cases[i]["sha256"] in seen:
                continue
            seen.add(cases[i]["sha256"])
            out.append(i)
        return out
    raise ValueError(mode)


def summarize_group(cases, results, rows, mode, key_fn):
    counts = collections.Counter()
    for i in subset_indices(rows, cases, mode):
        counts[key_fn(results[i])] += 1
    return dict(counts)


def parse_label(r):
    if not r.get("parse_ok"):
        return "PARSE_FAILED:" + error_key(r, "parse_error")
    return "PARSE_OK"


def validate_label(r):
    if not r.get("parse_ok"):
        return "NOT_REACHED"
    return error_key(r, "validate_error") or "VALIDATE_SUCCESS"


def transition(a_results, b_results, cases, rows, mode):
    idxs = subset_indices(rows, cases, mode)
    counts = collections.Counter()
    code_changes = collections.Counter()
    rule_changes = collections.Counter()
    subsequent = collections.Counter()
    affected_messages = collections.Counter()
    affected_fields = collections.Counter()
    still_target_fields = collections.Counter()
    for i in idxs:
        ra, rb = a_results[i], b_results[i]
        sa, sb = ra["status"], rb["status"]
        if sa != "MATCH" and sb == "MATCH":
            counts["failure_to_success"] += 1
        if sa == "MATCH" and sb != "MATCH":
            counts["success_to_failure"] += 1
        if sa == "ENCODE":
            counts["decode_success_encode_failure_a"] += 1
        if sb == "ENCODE":
            counts["decode_success_encode_failure_b"] += 1
        if sa == "DIFF":
            counts["diff_a"] += 1
        if sb == "DIFF":
            counts["diff_b"] += 1
        ea, eb = first_strict_error(ra), first_strict_error(rb)
        if ea and eb:
            if ea.get("code") != eb.get("code"):
                code_changes[f"{ea.get('code')} -> {eb.get('code')}"] += 1
            if ea.get("rule", "") != eb.get("rule", ""):
                rule_changes[f"{ea.get('rule', '')} -> {eb.get('rule', '')}"] += 1
        ta, tb = target_errors(ra), target_errors(rb)
        if ta:
            counts["rows_with_target_error_a"] += 1
        if tb:
            counts["rows_with_target_error_b"] += 1
        for phase, field, rule in ta - tb:
            counts["target_error_instances_fixed"] += 1
            affected_messages[cases[i]["message"]] += 1
            affected_fields[f"{phase}:{field}"] += 1
        for phase, field, rule in tb:
            still_target_fields[f"{phase}:{field}"] += 1
        if ta and sb != "MATCH":
            counts["rows_with_target_error_still_failing"] += 1
            if eb:
                subsequent[eb.get("code", "")] += 1
            else:
                subsequent["NO_ENGINE_ERROR"] += 1
        if ta and not tb:
            counts["rows_with_target_error_fully_cleared"] += 1
    return {
        "counts": dict(counts),
        "first_error_code_changes": dict(code_changes),
        "first_error_rule_changes": dict(rule_changes),
        "subsequent_first_errors_after_target_fix": dict(subsequent),
        "fixed_target_messages": dict(affected_messages),
        "fixed_target_fields": dict(affected_fields),
        "remaining_target_fields": dict(still_target_fields),
    }


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--samples", required=True)
    ap.add_argument("--contexts", required=True)
    ap.add_argument("--old-descriptor", required=True)
    ap.add_argument("--old-descriptor-sha256", required=True)
    ap.add_argument("--new-descriptor", required=True)
    ap.add_argument("--new-descriptor-sha256", required=True)
    ap.add_argument("--baseline-repo", required=True)
    ap.add_argument("--baseline-ref", required=True)
    ap.add_argument("--new-repo", required=True)
    ap.add_argument("--new-ref", default="HEAD")
    ap.add_argument("--driver", default=str(HERE / "driver" / "main.go"))
    ap.add_argument("--include-new-code-old-descriptor", action="store_true")
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    outdir = Path(args.out)
    outdir.mkdir(parents=True, exist_ok=True)
    samples_path = Path(args.samples)
    contexts_path = Path(args.contexts)
    old_descriptor = Path(args.old_descriptor)
    new_descriptor = Path(args.new_descriptor)
    for path, expected, name in (
        (samples_path, SAMPLES_SHA, "samples.csv"),
        (contexts_path, CONTEXTS_SHA, "contexts.csv"),
        (old_descriptor, args.old_descriptor_sha256, "old descriptor"),
        (new_descriptor, args.new_descriptor_sha256, "new descriptor"),
    ):
        if sha(path) != expected:
            raise SystemExit(f"unexpected {name} SHA-256")
    samples = read_csv(samples_path)
    rows = read_csv(contexts_path)
    if len(samples) != 408 or len(rows) != 848:
        raise SystemExit("unexpected corpus size")
    cases = build_cases(samples, rows)

    groups = {
        "a": (args.baseline_repo, args.baseline_ref, old_descriptor, args.old_descriptor_sha256),
        "b": (args.baseline_repo, args.baseline_ref, new_descriptor, args.new_descriptor_sha256),
        "c": (args.new_repo, args.new_ref, new_descriptor, args.new_descriptor_sha256),
    }
    if args.include_new_code_old_descriptor:
        groups["d"] = (args.new_repo, args.new_ref, old_descriptor, args.old_descriptor_sha256)

    results = {}
    for label, (repo, ref, descriptor, descriptor_sha) in groups.items():
        results[label] = run_revision(label, repo, ref, args.driver, descriptor, descriptor_sha, cases)
        with (outdir / f"{label}.jsonl").open("w", encoding="utf-8") as f:
            for result in results[label]:
                f.write(json.dumps(result, ensure_ascii=False) + "\n")

    summary = {
        "cases": len(cases),
        "empty_rows": len([r for r in rows if not json.loads(r["context"])]),
        "descriptor": {
            "old_sha256": args.old_descriptor_sha256,
            "new_sha256": args.new_descriptor_sha256,
        },
        "groups": {},
        "transitions": {},
    }
    for label, group_results in results.items():
        summary["groups"][label] = {}
        for mode in ("all", "empty", "empty_unique"):
            summary["groups"][label][mode + "_strict"] = summarize_group(
                cases, group_results, rows, mode, lambda r: r["status"]
            )
            summary["groups"][label][mode + "_parse"] = summarize_group(
                cases, group_results, rows, mode, parse_label
            )
            summary["groups"][label][mode + "_validate"] = summarize_group(
                cases, group_results, rows, mode, validate_label
            )
    for pair in (("a", "b"), ("b", "c"), ("a", "c")):
        if pair[0] not in results or pair[1] not in results:
            continue
        summary["transitions"][f"{pair[0]}_to_{pair[1]}"] = {
            mode: transition(results[pair[0]], results[pair[1]], cases, rows, mode)
            for mode in ("all", "empty", "empty_unique")
        }

    comparison_fields = [
        "row", "id", "sha256", "message", "mode", "context",
    ]
    for label in results:
        comparison_fields += [
            f"{label}_status", f"{label}_decode_code", f"{label}_encode_code",
            f"{label}_first_error_field", f"{label}_first_error_rule",
            f"{label}_parse_ok", f"{label}_validate_code",
        ]
    with (outdir / "comparison.csv").open("w", encoding="utf-8-sig", newline="") as f:
        w = csv.writer(f)
        w.writerow(comparison_fields)
        for i, case in enumerate(cases):
            row = [
                case["row"], case["id"], case["sha256"], case["message"], case["mode"],
                json.dumps(case["context"], ensure_ascii=False),
            ]
            for label in results:
                r = results[label][i]
                e = first_strict_error(r) or {}
                row += [
                    r["status"], error_key(r, "decode_error"), error_key(r, "encode_error"),
                    e.get("field", ""), e.get("rule", ""),
                    r.get("parse_ok"), error_key(r, "validate_error"),
                ]
            w.writerow(row)

    (outdir / "summary.json").write_text(
        json.dumps(summary, indent=2, ensure_ascii=False), encoding="utf-8"
    )
    print(json.dumps(summary, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
