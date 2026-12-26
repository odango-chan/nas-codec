import CiotContainerSemanticsProof

namespace PlacementProof

/-- Payload octets of the typed Ciot message are valid byte values. -/
def CiotOctetsValid : CiotMessage → Prop
  | CiotMessage.controlPlane _ _ payload =>
      ∀ x, x ∈ payload → x < 256
  | CiotMessage.sms payload =>
      ∀ x, x ∈ payload → x < 256
  | CiotMessage.locationServices _ additionalInfo payload =>
      (∀ x, x ∈ additionalInfo → x < 256) ∧
        (∀ x, x ∈ payload → x < 256)

/-- The instance legal domain with byte-range validity of payload octets. -/
def LegalCiotBytes (m : CiotMessage) : Prop :=
  LegalCiot m ∧ CiotOctetsValid m

/-- A successful abstract decode of a Ciot value always returns a legal typed
value.  This is the instance-level `decode_sound` obligation. -/
theorem decodeCiot_some_legal
    (w : List Nat) (m : CiotMessage)
    (h : decodeCiot w = some m) : LegalCiot m := by
  cases w with
  | nil => simp [decodeCiot] at h
  | cons first rest =>
      simp only [decodeCiot] at h
      split at h
      · rename_i hlt
        split at h
        · rename_i hcond
          simp only [Option.some.injEq] at h
          subst m
          simp only [LegalCiot]
          rcases hcond with ⟨hddx, hlen1, hlen2⟩
          exact ⟨hddx, Nat.mod_lt first (by decide : 0 < 8), hlen1, hlen2⟩
        · simp at h
      · rename_i hnotlt
        split at h
        · rename_i heq
          split at h
          · rename_i hcond
            simp only [Option.some.injEq] at h
            subst m
            exact hcond
          · simp at h
        · rename_i hnoteq
          split at h
          · rename_i hloc
            split at h
            · simp at h
            · rename_i len tail hrest
              split at h
              · rename_i hcond
                simp only [Option.some.injEq] at h
                subst m
                have hlt24 : first - 64 < 24 := by omega
                have hddx : (first - 64) / 8 < 3 := by
                  rw [Nat.div_lt_iff_lt_mul (by decide : 0 < 8)]
                  omega
                simp only [LegalCiot]
                rcases hcond with ⟨hlen253, hlenle, hinfo, hpayload, htotal⟩
                exact ⟨hddx, hinfo, hpayload, htotal⟩
              · simp at h
          · simp at h

/-- Encoding a legal, byte-valid Ciot message yields only valid octet values.
This is the instance-level `encode_sound` byte-range obligation. -/
theorem encodeCiot_octets_valid
    (m : CiotMessage) (h : LegalCiotBytes m) :
    ∀ x, x ∈ encodeCiot m → x < 256 := by
  rcases h with ⟨hlegal, hoctets⟩
  cases m with
  | controlPlane ddx psi payload =>
      simp only [LegalCiot] at hlegal
      rcases hlegal with ⟨hddx, hpsi, hlen1, hlen2⟩
      simp only [CiotOctetsValid] at hoctets
      intro x hx
      simp only [encodeCiot, List.mem_cons] at hx
      rcases hx with rfl | hmem
      · omega
      · exact hoctets x hmem
  | sms payload =>
      simp only [LegalCiot] at hlegal
      rcases hlegal with ⟨hlen1, hlen2⟩
      simp only [CiotOctetsValid] at hoctets
      intro x hx
      simp only [encodeCiot, List.mem_cons] at hx
      rcases hx with rfl | hmem
      · omega
      · exact hoctets x hmem
  | locationServices ddx info payload =>
      simp only [LegalCiot] at hlegal
      rcases hlegal with ⟨hddx, hinfo, hpayload, htotal⟩
      simp only [CiotOctetsValid] at hoctets
      rcases hoctets with ⟨hinfoBytes, hpayloadBytes⟩
      intro x hx
      simp only [encodeCiot, List.mem_cons, List.mem_append] at hx
      rcases hx with rfl | rfl | hmem | hmem
      · omega
      · omega
      · exact hinfoBytes x hmem
      · exact hpayloadBytes x hmem

#print axioms decodeCiot_some_legal
#print axioms encodeCiot_octets_valid

end PlacementProof
