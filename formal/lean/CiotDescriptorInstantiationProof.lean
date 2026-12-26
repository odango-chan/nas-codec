import CiotContainerSemanticsProof

namespace PlacementProof

/-- A field-coordinate snapshot taken from the fixed loaded Ciot metadata
evidence (ciot_load_metadata_fidelity_test.go and loaded metadata output). -/
structure CiotFieldCoord where
  bitOctet : Nat
  bitMsb : Nat
  bitWidth : Nat
  deriving DecidableEq, Repr

/-- The Ciot field-coordinate snapshot used by the independent model. -/
structure CiotDescriptorSnapshot where
  dataType : CiotFieldCoord
  cpDdx : CiotFieldCoord
  pduSessionIdentity : CiotFieldCoord
  smsSpareBits : CiotFieldCoord
  locationDdx : CiotFieldCoord
  locationSpareBits : CiotFieldCoord
  additionalInformationLength : CiotFieldCoord
  deriving DecidableEq, Repr

def ciotDescriptorSnapshot : CiotDescriptorSnapshot where
  dataType := { bitOctet := 1, bitMsb := 8, bitWidth := 3 }
  cpDdx := { bitOctet := 1, bitMsb := 5, bitWidth := 2 }
  pduSessionIdentity := { bitOctet := 1, bitMsb := 3, bitWidth := 3 }
  smsSpareBits := { bitOctet := 1, bitMsb := 5, bitWidth := 5 }
  locationDdx := { bitOctet := 1, bitMsb := 5, bitWidth := 2 }
  locationSpareBits := { bitOctet := 1, bitMsb := 3, bitWidth := 3 }
  additionalInformationLength := { bitOctet := 2, bitMsb := 8, bitWidth := 8 }

theorem ciot_descriptor_snapshot_coordinates :
    ciotDescriptorSnapshot.dataType = { bitOctet := 1, bitMsb := 8, bitWidth := 3 } ∧
    ciotDescriptorSnapshot.cpDdx = { bitOctet := 1, bitMsb := 5, bitWidth := 2 } ∧
    ciotDescriptorSnapshot.pduSessionIdentity = { bitOctet := 1, bitMsb := 3, bitWidth := 3 } ∧
    ciotDescriptorSnapshot.smsSpareBits = { bitOctet := 1, bitMsb := 5, bitWidth := 5 } ∧
    ciotDescriptorSnapshot.locationDdx = { bitOctet := 1, bitMsb := 5, bitWidth := 2 } ∧
    ciotDescriptorSnapshot.locationSpareBits = { bitOctet := 1, bitMsb := 3, bitWidth := 3 } ∧
    ciotDescriptorSnapshot.additionalInformationLength = { bitOctet := 2, bitMsb := 8, bitWidth := 8 } := by
  decide

/-- Field extraction from the shared first octet, following the snapshot's
bit coordinates: data type bits 8-6, DDX bits 5-4, PDU session identity bits
3-1, SMS spare bits 5-1, location spare bits 3-1. -/
def ciotDataType (first : Nat) : Nat := first / 32
def ciotDdx (first : Nat) : Nat := (first / 8) % 4
def ciotPduSessionIdentity (first : Nat) : Nat := first % 8
def ciotSmsSpareBits (first : Nat) : Nat := first % 32
def ciotLocationSpareBits (first : Nat) : Nat := first % 8

theorem ciot_cp_header_projection
    (ddx psi : Nat) (hddx : ddx < 3) (hpsi : psi < 8) :
    ciotDataType (ddx * 8 + psi) = 0 ∧
    ciotDdx (ddx * 8 + psi) = ddx ∧
    ciotPduSessionIdentity (ddx * 8 + psi) = psi := by
  refine ⟨?_, ?_, ?_⟩
  · simpa [ciotDataType] using Nat.div_eq_of_lt (ciot_cp_lt ddx psi hddx hpsi)
  · unfold ciotDdx
    rw [ciot_cp_div ddx psi hpsi]
    exact Nat.mod_eq_of_lt (by omega)
  · exact ciot_cp_mod ddx psi hpsi

theorem ciot_sms_header_projection :
    ciotDataType 32 = 1 ∧ ciotSmsSpareBits 32 = 0 := by
  decide

theorem ciot_location_header_projection
    (ddx : Nat) (hddx : ddx < 3) :
    ciotDataType (64 + ddx * 8) = 2 ∧
    ciotDdx (64 + ddx * 8) = ddx ∧
    ciotLocationSpareBits (64 + ddx * 8) = 0 := by
  refine ⟨?_, ?_, ?_⟩
  · simpa [ciotDataType] using
      Nat.div_eq_of_lt_le (k := 2) (n := 32) (m := 64 + ddx * 8)
        (by omega) (by omega)
  · unfold ciotDdx
    have hdiv : (64 + ddx * 8) / 8 = 8 + ddx := by
      rw [Nat.add_mul_div_right 64 ddx (by decide : 0 < 8)]
    rw [hdiv, show 8 + ddx = 4 * 2 + ddx by omega,
      Nat.mul_add_mod, Nat.mod_eq_of_lt (by omega)]
  · unfold ciotLocationSpareBits
    exact (ciot_location_lt ddx hddx).2.2

/-- Independent field-level payload placement: the shared first octet is
consumed for CP/SMS, and the one-octet additional-information length is
consumed for the location-services branch. -/
theorem ciot_encoded_payload_projection
    (ddx psi : Nat) (payload additionalInfo : List Nat) :
    List.drop 1 (encodeCiot (CiotMessage.controlPlane ddx psi payload)) = payload ∧
    List.drop 1 (encodeCiot (CiotMessage.sms payload)) = payload ∧
    List.drop 2 (encodeCiot
      (CiotMessage.locationServices ddx additionalInfo payload)) = additionalInfo ++ payload ∧
    List.head? (List.drop 1 (encodeCiot
      (CiotMessage.locationServices ddx additionalInfo payload))) = some additionalInfo.length := by
  simp [encodeCiot]

#print axioms ciot_descriptor_snapshot_coordinates
#print axioms ciot_cp_header_projection
#print axioms ciot_sms_header_projection
#print axioms ciot_location_header_projection
#print axioms ciot_encoded_payload_projection

end PlacementProof
