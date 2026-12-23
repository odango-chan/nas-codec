#!/usr/bin/env python3
"""Analyze Phase 2-E replay and diagnostic output without external statistics."""
from __future__ import annotations

import argparse
import collections
import csv
import itertools
import json
from pathlib import Path

DEFAULT_RESULT_FILES = {"pr11": "replay_pr11.jsonl", "pr12": "replay_pr12.jsonl"}
STATES = ("MATCH", "DECODE ERROR", "ENCODE ERROR", "DIFF")


def load_jsonl(path: Path) -> list[dict]:
    return [json.loads(line) for line in path.read_text(encoding="utf-8").splitlines() if line.strip()]


def err_code(record: dict) -> str:
    return record.get("error_code", "") or ""


def transition(pr11: dict, pr12: dict) -> str:
    a, b = pr11["state"], pr12["state"]
    if a != "MATCH" and b == "MATCH":
        return "new_success"
    if a == "MATCH" and b != "MATCH":
        return "success_to_failure"
    if a != b:
        return "error_type_change"
    if err_code(pr11) != err_code(pr12):
        return "error_subtype_change"
    if pr11.get("detail", "") != pr12.get("detail", ""):
        return "detail_change"
    return "same"


def write_csv(path: Path, rows: list[dict], fieldnames: list[str]) -> None:
    with path.open("w", encoding="utf-8-sig", newline="") as f:
        w = csv.DictWriter(f, fieldnames=fieldnames, extrasaction="ignore")
        w.writeheader()
        w.writerows(rows)


def state_counts(rows: list[dict], key: str) -> dict:
    return dict(collections.Counter(r[key] for r in rows))


def single_added_key(smaller: dict, larger: dict) -> str | None:
    """Accept only one added key with all shared JSON values unchanged."""
    added = larger.keys() - smaller.keys()
    if len(added) != 1 or len(larger) != len(smaller) + 1:
        return None
    if any(json.dumps(v, sort_keys=True) != json.dumps(larger[k], sort_keys=True)
           for k, v in smaller.items()):
        return None
    return next(iter(added))


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--results", type=Path, default=Path("phase2e-results"))
    ap.add_argument("--diag", type=Path, default=None, help="diag JSONL directory produced by tools/phase2e/diag")
    ap.add_argument("--out", type=Path, default=None, help="output directory (default: results directory)")
    args = ap.parse_args()
    out = args.out or args.results
    out.mkdir(parents=True, exist_ok=True)

    raw = {name: load_jsonl(args.results / filename) for name, filename in DEFAULT_RESULT_FILES.items()}
    for name, rows in raw.items():
        if len(rows) != 848:
            raise SystemExit(f"{name} has {len(rows)} rows, expected 848")
    pr11_rows, pr12_rows = raw["pr11"], raw["pr12"]

    comparison = []
    for a, b in zip(pr11_rows, pr12_rows, strict=True):
        if (a["row"], a["id"], a["sha256"]) != (b["row"], b["id"], b["sha256"]):
            raise SystemExit("replay files are not aligned")
        comparison.append(
            {
                "row": a["row"],
                "id": a["id"],
                "sha256": a["sha256"],
                "message": a["message"],
                "mode": a["mode"],
                "context": a["context"],
                "PR11": a["state"],
                "detail11": a.get("detail", ""),
                "error_code11": a.get("error_code", ""),
                "context_key11": a.get("context_key", ""),
                "rule_id11": a.get("rule_id", ""),
                "field11": a.get("field", ""),
                "message_type11": a.get("message_type", ""),
                "PR12": b["state"],
                "detail12": b.get("detail", ""),
                "error_code12": b.get("error_code", ""),
                "context_key12": b.get("context_key", ""),
                "rule_id12": b.get("rule_id", ""),
                "field12": b.get("field", ""),
                "message_type12": b.get("message_type", ""),
                "transition": transition(a, b),
                "lost_match": a["state"] == "MATCH" and b["state"] != "MATCH",
                "new_match": a["state"] != "MATCH" and b["state"] == "MATCH",
            }
        )
    comparison_fields = list(comparison[0].keys())
    write_csv(out / "comparison-848.csv", comparison, comparison_fields)

    empty = [r for r in comparison if r["mode"] == "empty"]
    if len(empty) != 408:
        raise SystemExit(f"empty rows = {len(empty)}, expected 408")
    empty_fields = comparison_fields
    write_csv(out / "per-sample-408.csv", empty, empty_fields)

    seen = set()
    dedup = []
    for r in empty:
        if r["sha256"] in seen:
            continue
        seen.add(r["sha256"])
        duplicates = [x["id"] for x in empty if x["sha256"] == r["sha256"]]
        d = dict(r)
        d["duplicate_count"] = len(duplicates)
        d["all_sample_ids"] = ";".join(str(x) for x in duplicates)
        dedup.append(d)
    if len(dedup) != 299:
        raise SystemExit(f"dedup rows = {len(dedup)}, expected 299")
    write_csv(out / "dedup-299.csv", dedup, empty_fields + ["duplicate_count", "all_sample_ids"])

    transitions = [r for r in empty if r["transition"] != "same"]
    transition_counts = dict(collections.Counter(r["transition"] for r in empty))
    dedup_transition_counts = dict(collections.Counter(r["transition"] for r in dedup))
    summary = {
        "raw_408": {name: state_counts(empty, name) for name in ("PR11", "PR12")},
        "dedup_299": {name: state_counts(dedup, name) for name in ("PR11", "PR12")},
        "raw_408_transitions": transition_counts,
        "dedup_299_transitions": dedup_transition_counts,
        "new_success_ids": [r["id"] for r in empty if r["transition"] == "new_success"],
        "success_to_failure_ids": [r["id"] for r in empty if r["transition"] == "success_to_failure"],
        "error_type_change_ids": [r["id"] for r in empty if r["transition"] == "error_type_change"],
        "candidate_440": {
            "PR11": state_counts([r for r in comparison if r["mode"] == "candidate"], "PR11"),
            "PR12": state_counts([r for r in comparison if r["mode"] == "candidate"], "PR12"),
        },
    }
    (out / "summary.json").write_text(json.dumps(summary, indent=2, ensure_ascii=False), encoding="utf-8")
    write_csv(out / "transitions-408.csv", transitions, empty_fields + ["transition"])

    # ------------------------------------------------------------------
    # Context-key attribution.
    # ------------------------------------------------------------------
    diag_events = []
    diag_dir = args.diag
    diag_files = []
    if diag_dir is not None:
        diag_files = [diag_dir] if diag_dir.is_file() else sorted(diag_dir.glob("diag_*.jsonl"))
        for path in diag_files:
            for record in load_jsonl(path):
                for source, op, trace in diag_traces(record):
                    for event in trace.get("events") or []:
                        row = dict(event)
                        # Older diagnostic builds assumed external ownership for every key.
                        row["external_business_state"] = "unknown"
                        row.update(
                            {
                                "source": source,
                                "row": record.get("row"),
                                "id": record.get("sample_id"),
                                "sha256": record.get("sha256"),
                                "message": record.get("message"),
                                "diag_file": path.name,
                                "operation": event.get("operation", op),
                            }
                        )
                        diag_events.append(row)
        if diag_events:
            event_fields = [
                "diag_file", "row", "id", "sha256", "message", "source", "operation", "context_key",
                "stage", "rule_id", "field", "message_type", "call_site", "wire_structure",
                "length_count", "oneof_discriminator", "conditional_block", "post_parse_semantic_only",
                "encode_precheck", "external_business_state",
            ]
            write_csv(out / "stage-events.csv", diag_events, event_fields)
        research_cases = []
        research_summaries = {}
        for path in diag_files:
            records = load_jsonl(path)
            for record in records:
                research_cases.append(research_case(record, path.name))
            research_summaries[path.name] = research_summary(records)
        if research_cases:
            write_csv(out / "research-cases.csv", research_cases, list(research_cases[0].keys()))
            (out / "research-summary.json").write_text(
                json.dumps(research_summaries, indent=2, ensure_ascii=False), encoding="utf-8"
            )

    keys = set()
    for r in comparison:
        keys.update(json.loads(r["context"]).keys())
        for ver in ("11", "12"):
            k = r.get("context_key" + ver)
            if k:
                keys.add(k)
    for event in diag_events:
        if event.get("context_key"):
            keys.add(event["context_key"])

    stats = {k: new_stat() for k in keys}
    # Empty-context first-missing attribution, per revision and dedup view.
    dedup_ids = {r["id"] for r in dedup}
    for ver in ("11", "12"):
        for r in empty:
            k = r.get("context_key" + ver)
            if not k:
                continue
            s = stats[k]
            s[f"empty_blocked_raw_pr{ver}"] += 1
            if r["id"] in dedup_ids:
                s[f"empty_blocked_unique_pr{ver}"] += 1
            s[f"blocked_message_types_pr{ver}"].add(r["message"])
            if r.get(f"rule_id{ver}"):
                s[f"rule_ids_pr{ver}"].add(r[f"rule_id{ver}"])
            s[f"blocked_operations_pr{ver}"].add(r["PR" + ver].split()[0])
            s[f"blocked_error_codes_pr{ver}"].add(r.get("error_code" + ver, ""))

    # Candidate rows and one-key marginal comparisons for both revisions.
    by_id = collections.defaultdict(list)
    for r in comparison:
        by_id[r["id"]].append(r)
    for r in comparison:
        ctx = json.loads(r["context"])
        for k in ctx:
            stats[k]["candidate_rows_with_key"] += 1
        if not ctx:
            continue
    for items in by_id.values():
        for r1, r2 in itertools.combinations(items, 2):
            c1, c2 = json.loads(r1["context"]), json.loads(r2["context"])
            small, big = r1, r2
            if len(c1) > len(c2):
                c1, c2 = c2, c1
                small, big = r2, r1
            k = single_added_key(c1, c2)
            if k is None:
                continue
            s = stats[k]
            for ver in ("11", "12"):
                s[f"marginal_pairs_pr{ver}"] += 1
                # use the displayed state plus error code; detail is intentionally not used to rank
                a = (small["PR" + ver], small.get("error_code" + ver, ""))
                b = (big["PR" + ver], big.get("error_code" + ver, ""))
                if a != b:
                    s[f"marginal_changed_pr{ver}"] += 1
                    if big["PR" + ver] == "MATCH":
                        s[f"marginal_to_match_pr{ver}"] += 1
                    if a[0] != b[0]:
                        s[f"marginal_state_change_pr{ver}"] += 1
    for event in diag_events:
        k = event.get("context_key")
        if not k:
            continue
        s = stats[k]
        s["diag_events"] += 1
        s["diag_sources"].add(event.get("source", ""))
        s["diag_operations"].add(event.get("operation", ""))
        s["diag_stages"].add(event.get("stage", ""))
        if event.get("rule_id"):
            s["rule_ids_pr12"].add(event["rule_id"])
        if event.get("message_type"):
            s["diag_message_types"].add(event["message_type"])
        if event.get("field"):
            s["diag_fields"].add(event["field"])
        if event.get("call_site"):
            s["diag_call_sites"].add(event["call_site"])
        if event.get("wire_structure"):
            s["wire_structure"] = True
        if event.get("length_count"):
            s["length_count"] = True
        if event.get("oneof_discriminator"):
            s["oneof_discriminator"] = True
        if event.get("conditional_block"):
            s["conditional_block"] = True
        if event.get("post_parse_semantic_only"):
            s["post_parse_semantic_only"] = True
        if event.get("encode_precheck"):
            s["encode_precheck"] = True

    key_rows = []
    for k, s in stats.items():
        key_rows.append(finish_stat(k, s))
    key_rows.sort(key=lambda r: (-r["empty_blocked_raw_pr12"], -r["marginal_changed_pr12"], r["context_key"]))
    key_fields = list(key_rows[0].keys())
    write_csv(out / "context-keys.csv", key_rows, key_fields)
    write_csv(out / "context-key-ranking-408.csv", key_rows, key_fields)

    missing_rows = []
    for r in empty:
        k = r.get("context_key12") or r.get("context_key11")
        if not k:
            continue
        missing_rows.append(
            {
                "id": r["id"], "sha256": r["sha256"], "message": r["message"],
                "PR11": r["PR11"], "PR12": r["PR12"],
                "context_key_pr11": r.get("context_key11", ""),
                "context_key_pr12": r.get("context_key12", ""),
                "error_code_pr11": r.get("error_code11", ""),
                "error_code_pr12": r.get("error_code12", ""),
                "rule_id_pr12": r.get("rule_id12", ""),
            }
        )
    write_csv(out / "empty-missing-408.csv", missing_rows, list(missing_rows[0].keys()) if missing_rows else [])

    print(json.dumps(summary, indent=2, ensure_ascii=False))
    return 0


def new_stat() -> dict:
    return {
        "empty_blocked_raw_pr11": 0, "empty_blocked_raw_pr12": 0,
        "empty_blocked_unique_pr11": 0, "empty_blocked_unique_pr12": 0,
        "candidate_rows_with_key": 0,
        "marginal_pairs_pr11": 0, "marginal_pairs_pr12": 0,
        "marginal_changed_pr11": 0, "marginal_changed_pr12": 0,
        "marginal_to_match_pr11": 0, "marginal_to_match_pr12": 0,
        "marginal_state_change_pr11": 0, "marginal_state_change_pr12": 0,
        "blocked_message_types_pr11": set(), "blocked_message_types_pr12": set(),
        "blocked_operations_pr11": set(), "blocked_operations_pr12": set(),
        "blocked_error_codes_pr11": set(), "blocked_error_codes_pr12": set(),
        "rule_ids_pr11": set(), "rule_ids_pr12": set(),
        "diag_events": 0, "diag_sources": set(), "diag_operations": set(), "diag_stages": set(),
        "diag_message_types": set(), "diag_fields": set(), "diag_call_sites": set(),
        "wire_structure": False, "length_count": False, "oneof_discriminator": False,
        "conditional_block": False, "post_parse_semantic_only": False, "encode_precheck": False,
    }


def finish_stat(key: str, s: dict) -> dict:
    return {
        "context_key": key,
        "empty_blocked_raw_pr11": s["empty_blocked_raw_pr11"],
        "empty_blocked_raw_pr12": s["empty_blocked_raw_pr12"],
        "empty_blocked_unique_pr11": s["empty_blocked_unique_pr11"],
        "empty_blocked_unique_pr12": s["empty_blocked_unique_pr12"],
        "candidate_rows_with_key": s["candidate_rows_with_key"],
        "marginal_pairs_pr11": s["marginal_pairs_pr11"],
        "marginal_pairs_pr12": s["marginal_pairs_pr12"],
        "marginal_changed_pr11": s["marginal_changed_pr11"],
        "marginal_changed_pr12": s["marginal_changed_pr12"],
        "marginal_to_match_pr11": s["marginal_to_match_pr11"],
        "marginal_to_match_pr12": s["marginal_to_match_pr12"],
        "marginal_state_change_pr11": s["marginal_state_change_pr11"],
        "marginal_state_change_pr12": s["marginal_state_change_pr12"],
        "blocked_message_types_pr11": ";".join(sorted(s["blocked_message_types_pr11"])),
        "blocked_message_types_pr12": ";".join(sorted(s["blocked_message_types_pr12"])),
        "blocked_operations_pr11": ";".join(sorted(s["blocked_operations_pr11"])),
        "blocked_operations_pr12": ";".join(sorted(s["blocked_operations_pr12"])),
        "blocked_error_codes_pr11": ";".join(sorted(s["blocked_error_codes_pr11"])),
        "blocked_error_codes_pr12": ";".join(sorted(s["blocked_error_codes_pr12"])),
        "rule_ids_pr11": ";".join(sorted(s["rule_ids_pr11"])),
        "rule_ids_pr12": ";".join(sorted(s["rule_ids_pr12"])),
        "diag_events": s["diag_events"],
        "diag_sources": ";".join(sorted(s["diag_sources"])),
        "diag_operations": ";".join(sorted(s["diag_operations"])),
        "diag_stages": ";".join(sorted(s["diag_stages"])),
        "diag_message_types": ";".join(sorted(s["diag_message_types"])),
        "diag_fields": ";".join(sorted(s["diag_fields"])),
        "diag_call_sites": ";".join(sorted(s["diag_call_sites"])),
        "wire_structure": s["wire_structure"],
        "length_count": s["length_count"],
        "oneof_discriminator": s["oneof_discriminator"],
        "conditional_block": s["conditional_block"],
        "post_parse_semantic_only": s["post_parse_semantic_only"],
        "encode_precheck": s["encode_precheck"],
        "external_business_state": "unknown",
        "determinable_from_message": "unknown",
        "caller_must_supply": "unknown",
        "determinability_note": "external procedure/UE/network/security state; not present in this NAS message",
    }


def diag_traces(record: dict):
    if record.get("decode", {}).get("trace"):
        yield "default-decode", "DECODE", record["decode"]["trace"]
    if record.get("encode", {}).get("trace"):
        yield "default-encode", "ENCODE", record["encode"]["trace"]
    research = record.get("research") or {}
    if research.get("trace"):
        yield "research-decode", "DECODE", research["trace"]


def research_case(record: dict, diag_file: str) -> dict:
    research = record.get("research") or {}
    decode = record.get("decode") or {}
    return {
        "diag_file": diag_file,
        "row": record.get("row"),
        "id": record.get("sample_id"),
        "sha256": record.get("sha256"),
        "message": record.get("message"),
        "mode": record.get("mode"),
        "default_decode_ok": decode.get("ok", False),
        "default_decode_code": (decode.get("error_info") or {}).get("code", "" if decode.get("ok") else "UNKNOWN"),
        "research_ok": research.get("ok", False),
        "wire_complete": research.get("wire_complete", False),
        "validation_complete": research.get("validation_complete", False),
        "recoverable_missing_context_only": research.get("recoverable", False),
        "other_error": research.get("other_error", ""),
        "protobuf_bytes": research.get("protobuf_bytes", 0),
        "protobuf_sha256": research.get("protobuf_sha256", ""),
    }


def research_summary(records: list[dict]) -> dict:
    def dedup(rows: list[dict]) -> list[dict]:
        seen = set()
        out = []
        for r in rows:
            if r.get("sha256") in seen:
                continue
            seen.add(r.get("sha256"))
            out.append(r)
        return out

    def aggregate(rows: list[dict]) -> dict:
        default_ok = sum(1 for r in rows if (r.get("decode") or {}).get("ok"))
        wire_complete = sum(1 for r in rows if (r.get("research") or {}).get("wire_complete"))
        validation_complete = sum(1 for r in rows if (r.get("research") or {}).get("validation_complete"))
        recoverable = sum(1 for r in rows if (r.get("research") or {}).get("recoverable"))
        missing = sum(
            1
            for r in rows
            if not (r.get("decode") or {}).get("ok")
            and ((r.get("decode") or {}).get("error_info") or {}).get("code") == "MISSING_CONTEXT"
        )
        return {
            "rows": len(rows),
            "default_decode_success": default_ok,
            "default_decode_missing_context": missing,
            "wire_complete": wire_complete,
            "validation_complete": validation_complete,
            "recoverable_missing_context_only": recoverable,
            "other_validation_failure": wire_complete - default_ok - recoverable,
            "wire_structure_unresolved": len(rows) - wire_complete,
            "can_return_full_protobuf_after_experiment": default_ok + recoverable,
            "validation_incomplete_after_experiment": recoverable,
        }

    empty = [r for r in records if r.get("mode") == "empty"]
    return {
        "all_rows": aggregate(records),
        "empty_rows": aggregate(empty),
        "empty_rows_dedup": aggregate(dedup(empty)),
    }


if __name__ == "__main__":
    raise SystemExit(main())
