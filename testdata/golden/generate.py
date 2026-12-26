"""Rebuild independent scalar references using local TShark 4.6.7 only."""
import csv
import hashlib
import json
import os
from pathlib import Path
import struct
import subprocess
import tempfile
import xml.etree.ElementTree as ET

root = Path(__file__).resolve().parent
ts = os.environ.get("TSHARK", "tshark")
version = subprocess.check_output([ts, "-v"], text=True, encoding="utf-8").splitlines()[0]
if " 4.6.7 " not in version:
    raise SystemExit(version)
with (root.parent / "corpus/samples.csv").open(encoding="utf-8", newline="") as stream:
    rows = list(csv.DictReader(stream))
mapping = json.loads((root / "wireshark.json").read_text())
with tempfile.TemporaryDirectory() as tmp:
    path = Path(tmp) / "nas.pcap"
    with path.open("wb") as stream:
        stream.write(struct.pack("<IHHIIII", 0xa1b2c3d4, 2, 4, 0, 0, 65535, 147))
        for i, row in enumerate(rows):
            b = bytes.fromhex(row["plain_hex"])
            stream.write(struct.pack("<IIII", i, 0, len(b), len(b)) + b)
    packets = ET.fromstring(subprocess.check_output([
        ts, "-n", "-r", str(path), "-o",
        'uat:user_dlts:"User 0 (DLT=147)","nas-5gs","0","","0",""', "-T", "pdml"]))
if len(rows) != len(packets) or len(rows) != 408:
    raise ValueError("packet count")

def fields(node):
    for elem in node:
        if elem.tag == "proto":
            continue  # never merge embedded messages into the outer message
        if elem.tag == "field":
            yield elem
        yield from fields(elem)

def number(value):
    if value in ("False", "True"):
        return int(value == "True")
    return int(value, 0)

output = []
for i, (row, packet) in enumerate(zip(rows, packets), 1):
    name = row["inventory_name"]
    status = "compare"
    if row["review"]:
        status = "check"
    elif i in (258, 276):
        status = "source-conflict"
    elif any(e.get("name") == "_ws.malformed" for e in packet.iter()):
        status = "dissector-warning"
    proto = packet.find(".//proto[@name='nas-5gs']")
    values = {}
    for field in fields(proto if proto is not None else []):
        key = field.get("name", "").removeprefix("nas-5gs.")
        if key in mapping.get(name, {}):
            values.setdefault(mapping[name][key], []).append(number(field.attrib["show"]))
    if status == "compare" and any(len(v) != 1 for k, v in values.items() if "[]" not in k):
        status = "ambiguous"
    if status == "compare" and not values:
        status = "unmapped"
    digest = hashlib.sha256(bytes.fromhex(row["plain_hex"])).hexdigest()
    output.append(json.dumps(dict(row=i, sha=digest, name=name, status=status, values=values),
                             sort_keys=True, separators=(",", ":")))
(root / "vectors.jsonl").write_bytes(("\n".join(output) + "\n").encode())
