import CiotDescriptorInstantiationProof

namespace PlacementProof

/-- Kinds used by the fixed Ciot layout rule snapshots. -/
inductive CiotLayoutStepKind where
  | field
  | oneofVariant
  | lengthField
  | end
  deriving DecidableEq, Repr

structure CiotLayoutStepSnapshot where
  id : String
  kind : CiotLayoutStepKind
  field : String
  sharesDiscriminatorOctet : Bool
  lengthWidth : Nat
  lengthDerivationRule : String
  lengthFromField : String
  deriving DecidableEq, Repr

def ciotFieldStep (id field : String) : CiotLayoutStepSnapshot :=
  { id := id, kind := .field, field := field,
    sharesDiscriminatorOctet := false, lengthWidth := 0,
    lengthDerivationRule := "", lengthFromField := "" }

def ciotEndStep : CiotLayoutStepSnapshot :=
  { id := "end", kind := .end, field := "",
    sharesDiscriminatorOctet := false, lengthWidth := 0,
    lengthDerivationRule := "", lengthFromField := "" }

/-- The four loaded layout snapshots for the fixed Ciot baseline. -/
def ciotContainerLayout : List CiotLayoutStepSnapshot :=
  [ ciotFieldStep "data-type" "data_type",
    { id := "contents", kind := .oneofVariant, field := "contents",
      sharesDiscriminatorOctet := true, lengthWidth := 0,
      lengthDerivationRule := "", lengthFromField := "" },
    ciotEndStep ]

def ciotControlPlaneLayout : List CiotLayoutStepSnapshot :=
  [ ciotFieldStep "ddx" "ddx",
    ciotFieldStep "pdu-session-identity" "pdu_session_identity",
    ciotFieldStep "control-plane-user-data" "control_plane_user_data",
    ciotEndStep ]

def ciotSmsLayout : List CiotLayoutStepSnapshot :=
  [ ciotFieldStep "spare-bits" "spare_bits",
    ciotFieldStep "sms-message" "sms_message",
    ciotEndStep ]

def ciotLocationLayout : List CiotLayoutStepSnapshot :=
  [ ciotFieldStep "ddx" "ddx",
    ciotFieldStep "spare-bits" "spare_bits",
    { id := "additional-information-length", kind := .lengthField,
      field := "length_of_additional_information",
      sharesDiscriminatorOctet := false, lengthWidth := 1,
      lengthDerivationRule := "R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH",
      lengthFromField := "" },
    { id := "additional-information", kind := .field,
      field := "additional_information",
      sharesDiscriminatorOctet := false, lengthWidth := 0,
      lengthDerivationRule := "",
      lengthFromField := "length_of_additional_information" },
    ciotFieldStep "location-services-message" "location_services_message",
    ciotEndStep ]

structure CiotConditionBindingSnapshot where
  field : String
  enumValue : String
  discriminatorField : String
  presenceRelation : Nat
  scope : Nat
  deriving DecidableEq, Repr

/-- The loaded data-type condition has three biconditional, both-direction
bindings with the fixed enum values. -/
def ciotConditionBindings : List CiotConditionBindingSnapshot :=
  [ { field := "control_plane_user_data",
      enumValue := "CIOT_DATA_CONTAINER_DATA_TYPE_CONTROL_PLANE_USER_DATA",
      discriminatorField := "data_type", presenceRelation := 3, scope := 3 },
    { field := "sms_data",
      enumValue := "CIOT_DATA_CONTAINER_DATA_TYPE_SMS",
      discriminatorField := "data_type", presenceRelation := 3, scope := 3 },
    { field := "location_services_message",
      enumValue := "CIOT_DATA_CONTAINER_DATA_TYPE_LOCATION_SERVICES_MESSAGE_CONTAINER",
      discriminatorField := "data_type", presenceRelation := 3, scope := 3 } ]

structure CiotLengthDerivationSnapshot where
  lengthField : String
  measuredField : String
  defaultMeasure : String
  deriving DecidableEq, Repr

def ciotAdditionalInfoLength : CiotLengthDerivationSnapshot :=
  { lengthField := "length_of_additional_information",
    measuredField := "additional_information",
    defaultMeasure := "named_field_octets" }

theorem ciot_layout_snapshots :
    ciotContainerLayout.length = 3 ∧
    ciotControlPlaneLayout.length = 4 ∧
    ciotSmsLayout.length = 3 ∧
    ciotLocationLayout.length = 6 ∧
    ciotContainerLayout.any (fun s =>
      s.kind = .oneofVariant ∧ s.sharesDiscriminatorOctet = true) = true ∧
    ciotLocationLayout.any (fun s =>
      s.kind = .lengthField ∧ s.lengthWidth = 1 ∧
      s.lengthDerivationRule = "R-5GMM-CIOT-ADDITIONAL-INFORMATION-LENGTH") = true ∧
    ciotLocationLayout.any (fun s =>
      s.field = "additional_information" ∧
      s.lengthFromField = "length_of_additional_information") = true := by
  decide

theorem ciot_condition_bindings_snapshot :
    ciotConditionBindings.length = 3 ∧
    ciotConditionBindings.all (fun b =>
      b.discriminatorField = "data_type" ∧
      b.presenceRelation = 3 ∧ b.scope = 3) = true ∧
    ciotConditionBindings.any (fun b =>
      b.field = "control_plane_user_data" ∧
      b.enumValue = "CIOT_DATA_CONTAINER_DATA_TYPE_CONTROL_PLANE_USER_DATA") = true ∧
    ciotConditionBindings.any (fun b =>
      b.field = "sms_data" ∧
      b.enumValue = "CIOT_DATA_CONTAINER_DATA_TYPE_SMS") = true ∧
    ciotConditionBindings.any (fun b =>
      b.field = "location_services_message" ∧
      b.enumValue = "CIOT_DATA_CONTAINER_DATA_TYPE_LOCATION_SERVICES_MESSAGE_CONTAINER") = true := by
  decide

theorem ciot_length_derivation_snapshot :
    ciotAdditionalInfoLength =
      { lengthField := "length_of_additional_information",
        measuredField := "additional_information",
        defaultMeasure := "named_field_octets" } := by
  decide

#print axioms ciot_layout_snapshots
#print axioms ciot_condition_bindings_snapshot
#print axioms ciot_length_derivation_snapshot

end PlacementProof
