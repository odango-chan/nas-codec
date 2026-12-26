import CiotDescriptorRulesProof

namespace PlacementProof

/-- Occurrence metadata of the Ciot field in ControlPlaneServiceRequest,
taken from the fixed loaded-metadata test evidence. -/
structure CiotOccurrenceSnapshot where
  message : String
  fieldName : String
  fieldNumber : Nat
  iei : Nat
  ieiWidthBits : Nat
  format : Nat
  category : Nat
  presence : Nat
  lengthIndicator : Nat
  encodingOrder : Nat
  valueMinOctets : Nat
  valueMaxOctets : Nat
  conditionRuleID : String
  deriving DecidableEq, Repr

def ciotOccurrenceSnapshot : CiotOccurrenceSnapshot where
  message := "ca.protocol.nas.v1.ControlPlaneServiceRequest"
  fieldName := "ciot_small_data_container"
  fieldNumber := 7
  iei := 111
  ieiWidthBits := 8
  format := 5
  category := 4
  presence := 2
  lengthIndicator := 1
  encodingOrder := 7
  valueMinOctets := 2
  valueMaxOctets := 255
  conditionRuleID := "R-CPSERVICEREQ-CIOT-SMALL-DATA-CONTAINER"

theorem ciot_occurrence_snapshot :
    ciotOccurrenceSnapshot =
      { message := "ca.protocol.nas.v1.ControlPlaneServiceRequest",
        fieldName := "ciot_small_data_container",
        fieldNumber := 7,
        iei := 111,
        ieiWidthBits := 8,
        format := 5,
        category := 4,
        presence := 2,
        lengthIndicator := 1,
        encodingOrder := 7,
        valueMinOctets := 2,
        valueMaxOctets := 255,
        conditionRuleID := "R-CPSERVICEREQ-CIOT-SMALL-DATA-CONTAINER" } := by
  decide

#print axioms ciot_occurrence_snapshot

end PlacementProof
