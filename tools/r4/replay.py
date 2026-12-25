#!/usr/bin/env python3
"""Replay the external NAS corpus against one exact descriptor and codec driver.

The corpus and context-trial files stay external. This tool emits separate raw,
deduplicated, candidate, CHECK, and optional context-trial denominators.
"""
from __future__ import annotations

import argparse
import collections
import csv
import hashlib
import json
import subprocess
import sys
from pathlib import Path

EXPECTED_SAMPLE_SHA256 = "4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb"
EXPECTED_CONTEXT_SHA256 = "0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95"
EXPECTED_SAMPLE_ROWS = 408
EXPECTED_UNIQUE_ROWS = 299
EXPECTED_CANDIDATE_ROWS = 391
EXPECTED_CHECK_ROWS = 17
EXPECTED_CONTEXT_ROWS = 848


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def read_csv(path: Path) -> list[dict[str, str]]:
    with path.open(encoding="utf-8-sig", newline="") as stream:
        return list(csv.DictReader(stream))


def status_counts(rows: list[dict]) -> dict[str, int]:
    return dict(sorted(collections.Counter(row["status"] for row in rows).items()))


def attribution_counts(rows: list[dict]) -> dict[str, int]:
    return dict(sorted(collections.Counter(row["attribution"] for row in rows).items()))


def jsonl_write(path: Path, rows: list[dict]) -> None:
    with path.open("w", encoding="utf-8") as stream:
        for row in rows:
            stream.write(json.dumps(row, sort_keys=True, ensure_ascii=False) + "\n")


def csv_write(path: Path, rows: list[dict]) -> None:
    if not rows:
        path.write_text("", encoding="utf-8")
        return
    with path.open("w", encoding="utf-8-sig", newline="") as stream:
        writer = csv.DictWriter(stream, fieldnames=list(rows[0]), extrasaction="ignore")
        writer.writeheader()
        writer.writerows(rows)


def run_cases(driver: Path, descriptor: Path, cases: list[dict]) -> list[dict]:
    proc = subprocess.run(
        [str(driver.resolve()), str(descriptor.resolve())],
        input=json.dumps(cases, separators=(",", ":")).encode("utf-8"),
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        check=False,
    )
    if proc.returncode:
        sys.stderr.write(proc.stderr.decode("utf-8", "replace"))
        raise SystemExit(f"replay driver exited {proc.returncode}")
    lines = proc.stdout.decode("utf-8").splitlines()
    if len(lines) != len(cases):
        raise SystemExit(f"driver returned {len(lines)} rows for {len(cases)} cases")
    return [json.loads(line) for line in lines]


def mapped_result(sample: dict, row_number: int, result: dict) -> dict:
    error = result.get("decode_error") or result.get("encode_error") or {}
    semantic_error = result.get("semantic_round_trip_error") or {}
    byte_equal = result.get("round_trip_equal", False)
    semantic_equal = result.get("semantic_round_trip_equal", False)
    if error:
        attribution = "UNCLASSIFIED_NEEDS_REVIEW"
    elif byte_equal:
        attribution = "BYTE_EQUAL"
    elif semantic_error:
        attribution = "SEMANTIC_REDECODE_ERROR"
    elif semantic_equal:
        attribution = "BYTE_DIFFERENT_SEMANTIC_EQUAL"
    else:
        attribution = "SEMANTIC_ROUND_TRIP_MISMATCH"
    return {
        "row": row_number,
        "source": sample.get("source", ""),
        "file": sample.get("file", ""),
        "line": sample.get("line", ""),
        "label": sample.get("label", ""),
        "message": sample.get("inventory_name", ""),
        "review": sample.get("review", ""),
        "plain_sha256": sample["plain_sha256"],
        "status": result["status"],
        "decode_ok": result.get("decode_ok", False),
        "error_code": error.get("code", ""),
        "error_offset": error.get("offset", ""),
        "error_field": error.get("field", ""),
        "error_rule": error.get("rule", ""),
        "context_key": error.get("context_key", ""),
        "message_type": error.get("message_type", ""),
        "error_text": error.get("text", ""),
        "encode_hex": result.get("encode_hex", ""),
        "round_trip_equal": byte_equal,
        "semantic_round_trip_equal": semantic_equal,
        "semantic_round_trip_error_code": semantic_error.get("code", ""),
        "semantic_round_trip_error_text": semantic_error.get("text", ""),
        "attribution": attribution,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--samples", required=True, type=Path, help="external samples.csv")
    parser.add_argument("--descriptor", required=True, type=Path, help="formal NAS FileDescriptorSet")
    parser.add_argument("--driver", required=True, type=Path, help="current replay binary built from this revision")
    parser.add_argument("--contexts", type=Path, help="optional external 848-row contexts.csv")
    parser.add_argument("--out", type=Path, default=Path("r4-results"))
    args = parser.parse_args()

    if not args.samples.is_file() or not args.descriptor.is_file() or not args.driver.is_file():
        raise SystemExit("samples, descriptor and replay driver must all exist")
    if sha256(args.samples) != EXPECTED_SAMPLE_SHA256:
        raise SystemExit("samples.csv checksum does not match the Phase 2-E corpus")
    samples = read_csv(args.samples)
    if len(samples) != EXPECTED_SAMPLE_ROWS:
        raise SystemExit(f"samples.csv has {len(samples)} rows; expected {EXPECTED_SAMPLE_ROWS}")

    by_digest: dict[str, list[tuple[int, dict[str, str]]]] = {}
    for index, sample in enumerate(samples, 1):
        raw_hex = sample.get("plain_hex", "")
        if not raw_hex:
            raise SystemExit(f"sample row {index} has no plain_hex")
        if hashlib.sha256(bytes.fromhex(raw_hex)).hexdigest() != sample.get("plain_sha256"):
            raise SystemExit(f"sample row {index} plain_sha256 does not match its bytes")
        by_digest.setdefault(sample["plain_sha256"], []).append((index, sample))

    if len(by_digest) != EXPECTED_UNIQUE_ROWS:
        raise SystemExit(f"unique plain NAS inputs = {len(by_digest)}; expected {EXPECTED_UNIQUE_ROWS}")
    candidate_rows = [(i, s) for i, s in enumerate(samples, 1) if s.get("review", "") != "CHECK"]
    check_rows = [(i, s) for i, s in enumerate(samples, 1) if s.get("review", "") == "CHECK"]
    if len(candidate_rows) != EXPECTED_CANDIDATE_ROWS or len(check_rows) != EXPECTED_CHECK_ROWS:
        raise SystemExit("candidate/CHECK denominator differs from the locked 391/17 split")

    unique_groups = []
    candidate_unique = []
    check_unique = []
    for digest, entries in by_digest.items():
        reviews = {sample.get("review", "") for _, sample in entries}
        if len(reviews) != 1:
            raise SystemExit(f"same NAS bytes cross candidate/CHECK classes: {digest}")
        group = (entries[0][0], entries[0][1], [index for index, _ in entries])
        unique_groups.append(group)
        target = check_unique if reviews == {"CHECK"} else candidate_unique
        target.append(group)
    if len(candidate_unique) != 283 or len(check_unique) != 16:
        raise SystemExit("candidate/CHECK unique denominator differs from the locked 283/16 split")

    args.out.mkdir(parents=True, exist_ok=True)
    raw_cases = [
        {"row": index, "hex": sample["plain_hex"], "context": {}}
        for index, sample in enumerate(samples, 1)
    ]
    raw_results = run_cases(args.driver, args.descriptor, raw_cases)
    raw_mapped = [mapped_result(sample, index, result)
                  for index, (sample, result) in enumerate(zip(samples, raw_results, strict=True), 1)]
    jsonl_write(args.out / "results-raw-408.jsonl", raw_mapped)
    csv_write(args.out / "raw-408.csv", raw_mapped)

    unique_cases = [
        {"row": first_index, "hex": sample["plain_hex"], "context": {}}
        for first_index, sample, _ in unique_groups
    ]
    unique_samples = [sample for _, sample, _ in unique_groups]
    unique_results = run_cases(args.driver, args.descriptor, unique_cases)
    unique_mapped = [mapped_result(sample, int(result["row"]), result)
                     for sample, result in zip(unique_samples, unique_results, strict=True)]
    jsonl_write(args.out / "results-unique-299.jsonl", unique_mapped)
    csv_write(args.out / "unique-299.csv", unique_mapped)

    candidate_cases = [
        {"row": first_index, "hex": sample["plain_hex"], "context": {}}
        for first_index, sample, _ in candidate_unique
    ]
    candidate_samples = [sample for _, sample, _ in candidate_unique]
    candidate_results = run_cases(args.driver, args.descriptor, candidate_cases)
    candidate_mapped = [mapped_result(sample, int(result["row"]), result)
                        for sample, result in zip(candidate_samples, candidate_results, strict=True)]
    jsonl_write(args.out / "results-candidate-unique-283.jsonl", candidate_mapped)
    csv_write(args.out / "candidate-unique-283.csv", candidate_mapped)

    summary = {
        "descriptor_role": "caller-supplied formal NAS descriptor; no descriptor digest identity binding",
        "context_mode": "empty-context baseline",
        "denominators": {
            "raw_samples": len(samples),
            "candidate_samples": len(candidate_rows),
            "CHECK_samples": len(check_rows),
            "unique_plain_inputs": len(by_digest),
            "candidate_unique_inputs": len(candidate_unique),
            "CHECK_unique_inputs": len(check_unique),
        },
        "status_counts": {
            "raw_408": status_counts(raw_mapped),
            "candidate_raw_391": status_counts([r for r in raw_mapped if r["review"] != "CHECK"]),
            "CHECK_raw_17": status_counts([r for r in raw_mapped if r["review"] == "CHECK"]),
            "unique_299": status_counts(unique_mapped),
            "candidate_unique_283": status_counts(candidate_mapped),
            "CHECK_unique_16": status_counts([r for r in unique_mapped if r["review"] == "CHECK"]),
        },
        "attribution_counts": {
            "raw_408": attribution_counts(raw_mapped),
            "candidate_raw_391": attribution_counts([r for r in raw_mapped if r["review"] != "CHECK"]),
            "CHECK_raw_17": attribution_counts([r for r in raw_mapped if r["review"] == "CHECK"]),
            "unique_299": attribution_counts(unique_mapped),
            "candidate_unique_283": attribution_counts(candidate_mapped),
            "CHECK_unique_16": attribution_counts([r for r in unique_mapped if r["review"] == "CHECK"]),
        },
        "context_trials": {"status": "NOT_RUN", "reason": "no contexts.csv supplied"},
        "limitations": [
            "Empty-context results are not the 848-row historical context-trial results.",
            "Historical candidate contexts are diagnostic hypotheses, not evidence of real procedure state.",
            "DECODE/ENCODE errors and byte differences require per-sample attribution before being called defects.",
            "CHECK rows are negative/boundary inputs and are reported separately from candidate acceptance.",
        ],
    }

    if args.contexts:
        if sha256(args.contexts) != EXPECTED_CONTEXT_SHA256:
            raise SystemExit("contexts.csv checksum does not match the Phase 2-E context corpus")
        context_rows = read_csv(args.contexts)
        if len(context_rows) != EXPECTED_CONTEXT_ROWS:
            raise SystemExit(f"contexts.csv has {len(context_rows)} rows; expected {EXPECTED_CONTEXT_ROWS}")
        cases = []
        linked = []
        for index, row in enumerate(context_rows, 1):
            sample_id = int(row["id"])
            if sample_id < 1 or sample_id > len(samples):
                raise SystemExit(f"context row {index} references invalid sample id {sample_id}")
            context = json.loads(row["context"])
            if not isinstance(context, dict):
                raise SystemExit(f"context row {index} context must be a JSON object")
            sample = samples[sample_id - 1]
            cases.append({"row": index, "hex": sample["plain_hex"], "context": context})
            linked.append({"context_row": index, "sample_id": sample_id, "sample": sample,
                           "context": row["context"], "mode": "empty" if not context else "candidate"})
        if sum(not json.loads(row["context"]) for row in context_rows) != EXPECTED_SAMPLE_ROWS:
            raise SystemExit("contexts.csv must contain exactly 408 empty-context rows")
        context_results = run_cases(args.driver, args.descriptor, cases)
        context_mapped = []
        for link, result in zip(linked, context_results, strict=True):
            mapped = mapped_result(link["sample"], link["context_row"], result)
            mapped.update({"context_row": link["context_row"], "sample_id": link["sample_id"],
                           "mode": link["mode"], "context": link["context"]})
            context_mapped.append(mapped)
        jsonl_write(args.out / "results-contexts-848.jsonl", context_mapped)
        csv_write(args.out / "contexts-848.csv", context_mapped)
        summary["context_trials"] = {
            "status": "EXECUTED",
            "rows": len(context_mapped),
            "empty_rows": sum(row["mode"] == "empty" for row in context_mapped),
            "candidate_rows": sum(row["mode"] == "candidate" for row in context_mapped),
            "status_counts": {
                "all_848": status_counts(context_mapped),
                "empty_408": status_counts([r for r in context_mapped if r["mode"] == "empty"]),
                "candidate_440": status_counts([r for r in context_mapped if r["mode"] == "candidate"]),
            },
            "attribution_counts": {
                "all_848": attribution_counts(context_mapped),
                "empty_408": attribution_counts([r for r in context_mapped if r["mode"] == "empty"]),
                "candidate_440": attribution_counts([r for r in context_mapped if r["mode"] == "candidate"]),
            },
            "interpretation": "historical context candidates are diagnostic only, not real procedure-state evidence",
        }

    (args.out / "summary.json").write_text(
        json.dumps(summary, indent=2, ensure_ascii=False) + "\n", encoding="utf-8"
    )
    print(json.dumps(summary["denominators"], ensure_ascii=False))
    print(json.dumps(summary["status_counts"], ensure_ascii=False))
    print(f"context trials: {summary['context_trials']['status']}")
    print(f"results written to {args.out.resolve()}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
