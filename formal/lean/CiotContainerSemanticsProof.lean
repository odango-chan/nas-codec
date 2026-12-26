import PlacementShiftWithinIffProof

namespace PlacementProof

/-- A typed value of the real `CiotSmallDataContainer` IE (TS 24.501
9.11.3.18B), at the abstract value level. -/
inductive CiotMessage where
  | controlPlane (ddx pduSessionIdentity : Nat) (payload : List Nat)
  | sms (payload : List Nat)
  | locationServices (ddx : Nat) (additionalInfo payload : List Nat)
  deriving DecidableEq, Repr

/-- Independent legal-message domain for the demonstration instance.  The
length bounds are the per-message bounds from the Schema; byte-range validity
of payload octets is deliberately a separate assumption for now. -/
def LegalCiot : CiotMessage → Prop
  | CiotMessage.controlPlane ddx pduSessionIdentity payload =>
      ddx < 3 ∧ pduSessionIdentity < 8 ∧
        1 ≤ payload.length ∧ payload.length ≤ 254
  | CiotMessage.sms payload =>
      1 ≤ payload.length ∧ payload.length ≤ 254
  | CiotMessage.locationServices ddx additionalInfo payload =>
      ddx < 3 ∧ additionalInfo.length ≤ 253 ∧ payload.length ≤ 253 ∧
        2 + additionalInfo.length + payload.length ≤ 255

/-- Independent encoding of the CiotSmallDataContainer value. -/
def encodeCiot : CiotMessage → List Nat
  | CiotMessage.controlPlane ddx pduSessionIdentity payload =>
      (ddx * 8 + pduSessionIdentity) :: payload
  | CiotMessage.sms payload => 32 :: payload
  | CiotMessage.locationServices ddx additionalInfo payload =>
      (64 + ddx * 8) :: additionalInfo.length :: (additionalInfo ++ payload)

/-- Independent decoding of the CiotSmallDataContainer value. -/
def decodeCiot (w : List Nat) : Option CiotMessage :=
  match w with
  | [] => none
  | first :: rest =>
      if first < 32 then
        let ddx := first / 8
        let pduSessionIdentity := first % 8
        if ddx < 3 ∧ 1 ≤ rest.length ∧ rest.length ≤ 254 then
          some (CiotMessage.controlPlane ddx pduSessionIdentity rest)
        else none
      else if first = 32 then
        if 1 ≤ rest.length ∧ rest.length ≤ 254 then
          some (CiotMessage.sms rest)
        else none
      else if 64 ≤ first ∧ first < 88 ∧ first % 8 = 0 then
        match rest with
        | [] => none
        | len :: tail =>
            let additionalInfo := tail.take len
            let payload := tail.drop len
            if len ≤ 253 ∧ len ≤ tail.length ∧
                additionalInfo.length ≤ 253 ∧ payload.length ≤ 253 ∧
                2 + additionalInfo.length + payload.length ≤ 255 then
              some (CiotMessage.locationServices ((first - 64) / 8)
                additionalInfo payload)
            else none
      else none

-- Header arithmetic used by the instance proof.
theorem ciot_cp_div (ddx pduSessionIdentity : Nat)
    (hpsi : pduSessionIdentity < 8) :
    (ddx * 8 + pduSessionIdentity) / 8 = ddx := by
  rw [Nat.mul_comm ddx 8, Nat.mul_add_div (by decide : 0 < 8), Nat.div_eq_of_lt hpsi]
  simp

theorem ciot_cp_mod (ddx pduSessionIdentity : Nat)
    (hpsi : pduSessionIdentity < 8) :
    (ddx * 8 + pduSessionIdentity) % 8 = pduSessionIdentity := by
  rw [Nat.mul_comm ddx 8, Nat.mul_add_mod 8 ddx pduSessionIdentity,
    Nat.mod_eq_of_lt hpsi]

theorem ciot_cp_lt (ddx pduSessionIdentity : Nat)
    (hddx : ddx < 3) (hpsi : pduSessionIdentity < 8) :
    ddx * 8 + pduSessionIdentity < 32 := by omega

theorem ciot_location_div (ddx : Nat) :
    (64 + ddx * 8 - 64) / 8 = ddx := by
  have h : 64 + ddx * 8 - 64 = ddx * 8 := by omega
  rw [h, Nat.mul_comm ddx 8, Nat.mul_div_right ddx (by decide : 0 < 8)]

theorem ciot_location_lt (ddx : Nat) (hddx : ddx < 3) :
    64 ≤ 64 + ddx * 8 ∧ 64 + ddx * 8 < 88 ∧
      (64 + ddx * 8) % 8 = 0 := by
  refine ⟨by omega, by omega, ?_⟩
  rw [Nat.mul_comm ddx 8, Nat.add_mul_mod_self_left]

/-- The abstract instance round trip: every legal CiotSmallDataContainer value
encodes to bytes that decode back to the same value.  This is the model-level
`decode_encode_roundtrip` obligation for the first real-description instance;
it does not yet connect to Go. -/
theorem decode_encode_ciot (m : CiotMessage) (hlegal : LegalCiot m) :
    decodeCiot (encodeCiot m) = some m := by
  cases m with
  | controlPlane ddx psi payload =>
      simp only [LegalCiot] at hlegal
      rcases hlegal with ⟨hddx, hpsi, hlen1, hlen2⟩
      simp [encodeCiot, decodeCiot, ciot_cp_lt ddx psi hddx hpsi,
        ciot_cp_div ddx psi hpsi, ciot_cp_mod ddx psi hpsi,
        hddx, hlen1, hlen2]
  | sms payload =>
      simp only [LegalCiot] at hlegal
      rcases hlegal with ⟨hlen1, hlen2⟩
      simp [encodeCiot, decodeCiot, hlen1, hlen2]
  | locationServices ddx info payload =>
      simp only [LegalCiot] at hlegal
      rcases hlegal with ⟨hddx, hinfo, hpayload, htotal⟩
      have hfirst : 64 ≤ 64 + ddx * 8 ∧ 64 + ddx * 8 < 88 ∧
          (64 + ddx * 8) % 8 = 0 := ciot_location_lt ddx hddx
      rcases hfirst with ⟨hge, hlt, hmod⟩
      have htake : (info ++ payload).take info.length = info := List.take_left
      have hdrop : (info ++ payload).drop info.length = payload := List.drop_left
      have hnotlt : ¬ (64 + ddx * 8 < 32) := by omega
      have hnoteq : 64 + ddx * 8 ≠ 32 := by omega
      simp [encodeCiot, decodeCiot, hge, hlt, hmod,
        hnotlt, hnoteq, hinfo, hpayload, htotal, htake, hdrop]

theorem encode_decode_ciot (w : List Nat) (m : CiotMessage)
    (h : decodeCiot w = some m) : encodeCiot m = w := by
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
          have hdiv : first / 8 * 8 + first % 8 = first := by
            have hdm := Nat.div_add_mod first 8
            omega
          simp [encodeCiot, hdiv]
        · simp at h
      · rename_i hnotlt
        split at h
        · rename_i heq
          split at h
          · rename_i hcond
            simp only [Option.some.injEq] at h
            subst m
            simp [encodeCiot, heq]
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
                have hfirst : first = 64 + ((first - 64) / 8) * 8 := by
                  have hmod : first % 8 = 0 := hloc.2.2
                  have hdm := Nat.div_add_mod (first - 64) 8
                  have hsubmod : (first - 64) % 8 = 0 := by
                    rw [Nat.sub_mod_eq_zero_of_mod_eq hmod]
                  omega
                have htake_len : (List.take tail hrest).length = tail := by
                  rw [List.length_take]
                  exact Nat.min_eq_left hcond.2.1
                have happend : List.take tail hrest ++ List.drop tail hrest = hrest :=
                  List.take_append_drop tail hrest
                simp only [encodeCiot, htake_len]
                rw [happend]
                exact congrArg (fun x => x :: tail :: hrest) hfirst.symm
              · simp at h
          · simp at h

#print axioms decode_encode_ciot
#print axioms encode_decode_ciot

end PlacementProof
