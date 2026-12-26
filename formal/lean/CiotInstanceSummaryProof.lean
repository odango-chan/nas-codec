import CiotContainerCharacterizationProof
import CiotContainerValidityProof
import CiotDescriptorRulesProof
import CiotFirstOctetProof
import CiotOccurrenceSnapshotProof

namespace PlacementProof

/-- Single model-level correctness bundle for the fixed Ciot instance. This
packages the instance-level soundness, completeness, round-trip and byte-range
results; it is not a generic Codec theorem or a Go refinement theorem. -/
theorem ciot_model_correct :
    (∀ m, LegalCiot m → decodeCiot (encodeCiot m) = some m) ∧
    (∀ w m, decodeCiot w = some m → encodeCiot m = w) ∧
    (∀ w m, decodeCiot w = some m → LegalCiot m) ∧
    (∀ w, decodeCiot w = none ↔ ∀ m, LegalCiot m → encodeCiot m ≠ w) ∧
    (∀ w m, decodeCiot w = some m ↔ LegalCiot m ∧ encodeCiot m = w) ∧
    (∀ m, LegalCiotBytes m → ∀ x, x ∈ encodeCiot m → x < 256) := by
  refine ⟨decode_encode_ciot, ?_, ?_, ?_, ?_, ?_⟩
  · intro w m h
    exact encode_decode_ciot w m h
  · intro w m h
    exact decodeCiot_some_legal w m h
  · intro w
    exact decodeCiot_none_iff w
  · intro w m
    exact decodeCiot_some_iff w m
  · intro m h x hx
    exact encodeCiot_octets_valid m h x hx

/-- Single descriptor-snapshot bundle for the fixed Ciot instance. -/
theorem ciot_descriptor_snapshot_complete :
    (ciotDescriptorSnapshot =
      { dataType := { bitOctet := 1, bitMsb := 8, bitWidth := 3 },
        cpDdx := { bitOctet := 1, bitMsb := 5, bitWidth := 2 },
        pduSessionIdentity := { bitOctet := 1, bitMsb := 3, bitWidth := 3 },
        smsSpareBits := { bitOctet := 1, bitMsb := 5, bitWidth := 5 },
        locationDdx := { bitOctet := 1, bitMsb := 5, bitWidth := 2 },
        locationSpareBits := { bitOctet := 1, bitMsb := 3, bitWidth := 3 },
        additionalInformationLength := { bitOctet := 2, bitMsb := 8, bitWidth := 8 } }) ∧
    ciotContainerLayout.length = 3 ∧
    ciotControlPlaneLayout.length = 4 ∧
    ciotSmsLayout.length = 3 ∧
    ciotLocationLayout.length = 6 ∧
    ciotConditionBindings.length = 3 ∧
    ciotOccurrenceSnapshot.fieldNumber = 7 ∧
    ciotOccurrenceSnapshot.iei = 111 ∧
    ciotOccurrenceSnapshot.valueMinOctets = 2 ∧
    ciotOccurrenceSnapshot.valueMaxOctets = 255 := by
  decide

#print axioms ciot_model_correct
#print axioms ciot_descriptor_snapshot_complete

end PlacementProof
