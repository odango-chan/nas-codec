# R4 real sample references

Rows are keyed by the one-based data row and plaintext digest of ../corpus/samples.csv. Join to that file for original bytes, source file, line and review flag. This is plaintext evidence, not protected-wrapper acceptance. Independent fixtures in field_oracle_test.go remain separate and overlap this set.

- Rebuild offline with TShark 4.6.7 (set TSHARK if not on PATH): python testdata/golden/generate.py. Inspect the diff and the matching ca-schemas #56 dictionary before accepting changes. CI consumes the frozen file without Wireshark. Never derive expected data from this Codec.
- Run go test -count=1 -v -run TestPlacement . with NAS_PLACEMENT_DESCRIPTOR set to the same PR52 descriptor as CI.
- compare means a second parser produced mapped scalars. Only successful decodes can be checked. An object additionally enables exact Protobuf equality and fresh independent encoding for a closed layout. Unlisted paths are not validated by scalar comparison. Nested PDUs are excluded. Arrays compare values in occurrence order.
- check, source-conflict and dissector-warning are separate review queues, never passes. A warning from another parser does not establish an invalid sample. Rows 258 and 276 have contradictory upstream type expectations. Do not replace original input. Previously blocked rows are listed in the test to detect new failures. Revisit the list after fixes.
- No claim of protocol completeness or full coverage of all 299 unique inputs. Keep version, spelling and semantics of the external map under review.
