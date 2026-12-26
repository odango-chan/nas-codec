"""Rebuild independent scalar references using local TShark 4.6.7 only."""
import base64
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
        # Select the outer message only, including when a transport carries a nested PDU.
        offset = {"epd": 0, "mm.message_type": 2, "sm.message_type": 3,
                  "pdu_session_id": 1, "proc_trans_id": 2, "security_header_type": 1}
        if key in offset and int(field.get("pos", "-1")) != offset[key]:
            continue
        if key in mapping.get(name, {}):
            values.setdefault(mapping[name][key], []).append(number(field.attrib["show"]))
    if status == "compare" and any(len(v) != 1 for k, v in values.items() if "[]" not in k):
        status = "ambiguous"
    if status == "compare" and not values:
        status = "unmapped"
    digest = hashlib.sha256(bytes.fromhex(row["plain_hex"])).hexdigest()
    record = dict(row=i, sha=digest, name=name, status=status, values=values)
    b = bytes.fromhex(row["plain_hex"])
    header = 3 if b[0] == 126 else 4
    # Closed layouts only. Unknown tails must never be silently dropped.
    short = (len(b) == header or
             (len(b) == header + 1 and any(k.endswith((".cause", ".cause_value"))
                                           for k in values)) or
             (len(b) == 4 and name in ("DeregistrationRequestUeTerminated", "Notification",
                                       "IdentityRequest", "ControlPlaneServiceRequest")) or
             (len(b) == 5 and name == "RegistrationAccept" and b[3] == 1))
    res = name == "AuthenticationResponse" and len(b) == 21 and b[3:5] == bytes((45, 16))
    if status == "compare" and (short or res):
        obj = {}
        for path, seq in values.items():
            if "[]" in path or len(seq) != 1:
                raise ValueError(path)
            node = obj
            parts = path.split(".")
            for part in parts[:-1]:
                node = node.setdefault(part, {})
            is_bool = parts[-1] in {"sms_allowed", "nssaa_performed", "emergency_registered",
                                    "disaster_roaming_registration_result_value", "tsc",
                                    "re_registration_required", "switchoff"}
            node[parts[-1]] = bool(seq[0]) if is_bool else seq[0]
        if res:
            obj["authentication_response_parameter"] = {"value": base64.b64encode(b[5:]).decode()}
        record["object"] = obj
    output.append(json.dumps(record,
                             sort_keys=True, separators=(",", ":")))
(root / "vectors.jsonl").write_bytes(("\n".join(output) + "\n").encode())
