#!/usr/bin/env python3
"""Phase 2-E dual-revision replay.

Runs the same external corpus and descriptor against two exact nas-codec
revisions. It does not use any previously reported numbers: every result is
produced by executing the selected revisions.
"""
from __future__ import annotations

import argparse
import csv
import hashlib
import json
import os
import subprocess
import sys
import tempfile
import zipfile
from pathlib import Path

DEFAULT_REFS = {
    "pr11": "034b5deb6a8263b6fd5fcf183771c6faf89a39e2",
    "pr12": "802e674c72619917aac2c6e7f10312c1ccbd1c4d",
}
DEFAULT_DESCRIPTOR_SHA = "0dc3c79c374586669543ac5ac7fe9ac1c0f7bcf9509ee34b58fda8a71df9add6"
EXPECTED_SAMPLES = 408
EXPECTED_CONTEXTS = 848
EXPECTED_SAMPLE_SHA = "4463ecfe22174d92178b828a645d101f1d467449f9713db0fdba5c03c867b8cb"
EXPECTED_CONTEXTS_SHA = "0a4aad9eb51b921a16304d626593db8eaf368366d5e4a807a2fd8d2cbddc6f95"


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def read_csv(path: Path):
    with path.open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def git(repo: Path, *args: str) -> str:
    return subprocess.check_output(["git", "-C", str(repo), *args], text=True, stderr=subprocess.PIPE)


def run_ref(repo: Path, ref: str, cases, descriptor: Path, driver: Path, work_root: Path) -> list[dict]:
    git(repo, "cat-file", "-e", ref + "^{commit}")
    with tempfile.TemporaryDirectory(dir=work_root) as td:
        work = Path(td)
        archive = work / "src.zip"
        subprocess.run(
            ["git", "-C", str(repo), "archive", "--format=zip", "-o", str(archive), ref],
            check=True,
        )
        with zipfile.ZipFile(archive) as z:
            z.extractall(work)
        # Place the public-API-only driver inside the extracted module so the
        # selected revision's import path is always the one compiled.
        driver_dir = work / "phase2e_replay_driver"
        driver_dir.mkdir()
        (driver_dir / "main.go").write_bytes(driver.read_bytes())
        payload = json.dumps(cases).encode()
        proc = subprocess.run(
            ["go", "run", "./phase2e_replay_driver", str(descriptor.resolve())],
            cwd=work,
            input=payload,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            env=dict(os.environ, GOWORK="off"),
            check=False,
        )
        if proc.returncode != 0:
            sys.stderr.write(proc.stderr.decode("utf-8", "replace"))
            raise SystemExit(f"go run failed for {ref}")
        lines = proc.stdout.decode().splitlines()
        if len(lines) != len(cases):
            raise SystemExit(f"driver returned {len(lines)} results for {len(cases)} cases at {ref}")
        return [json.loads(line) for line in lines]


def main() -> int:
    root = Path(__file__).resolve().parents[2]
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--repo", required=True, type=Path, help="nas-codec clone containing both PR commits")
    ap.add_argument("--samples-dir", required=True, type=Path, help="directory holding samples.csv and contexts.csv")
    ap.add_argument("--descriptor", required=True, type=Path, help="pinned nas_schema.descriptor.pb")
    ap.add_argument("--out", type=Path, default=Path("phase2e-results"))
    ap.add_argument("--driver", type=Path, default=root / "tools/phase2e/replay_driver/main.go")
    ap.add_argument("--ref", action="append", default=[], help="name=commit (repeatable); defaults to PR #11 and PR #12")
    args = ap.parse_args()

    samples_path = args.samples_dir / "samples.csv"
    contexts_path = args.samples_dir / "contexts.csv"
    if sha256(samples_path) != EXPECTED_SAMPLE_SHA:
        raise SystemExit("samples.csv SHA-256 does not match the Phase 2-E corpus")
    if sha256(contexts_path) != EXPECTED_CONTEXTS_SHA:
        raise SystemExit("contexts.csv SHA-256 does not match the Phase 2-E corpus")
    if sha256(args.descriptor) != DEFAULT_DESCRIPTOR_SHA:
        raise SystemExit("descriptor SHA-256 does not match the CI-pinned ca-schemas descriptor")
    samples = read_csv(samples_path)
    rows = read_csv(contexts_path)
    if len(samples) != EXPECTED_SAMPLES or len(rows) != EXPECTED_CONTEXTS:
        raise SystemExit("unexpected samples.csv/contexts.csv row counts")
    for r in samples:
        if hashlib.sha256(bytes.fromhex(r["plain_hex"])).hexdigest() != r["plain_sha256"]:
            raise SystemExit(f"samples.csv row {r.get('inventory_name')} has a bad plain_sha256")
    if sorted(int(r["id"]) for r in rows if not json.loads(r["context"])) != list(range(1, 409)):
        raise SystemExit("the 408 empty-context rows are not exactly sample ids 1..408")

    cases = [
        {"hex": samples[int(r["id"]) - 1]["plain_hex"], "context": json.loads(r["context"])}
        for r in rows
    ]
    refs = DEFAULT_REFS.copy()
    for spec in args.ref:
        name, commit = spec.split("=", 1)
        refs[name] = commit

    out = args.out
    out.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="phase2e-replay-") as td:
        for name, ref in refs.items():
            results = run_ref(args.repo, ref, cases, args.descriptor, args.driver, Path(td))
            records = []
            for idx, (row, res) in enumerate(zip(rows, results, strict=True)):
                sample = samples[int(row["id"]) - 1]
                records.append(
                    {
                        "row": idx + 1,
                        "id": int(row["id"]),
                        "sha256": sample["plain_sha256"],
                        "message": sample["inventory_name"],
                        "mode": "candidate" if json.loads(row["context"]) else "empty",
                        "context": row["context"],
                        **res,
                    }
                )
            target = out / f"replay_{name}.jsonl"
            with target.open("w", encoding="utf-8") as f:
                for record in records:
                    f.write(json.dumps(record, sort_keys=True) + "\n")
            counts = {}
            for record in records:
                counts[record["state"]] = counts.get(record["state"], 0) + 1
            print(f"{name} {ref} {counts}")
    print(f"wrote {len(refs)} raw result files under {out}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
