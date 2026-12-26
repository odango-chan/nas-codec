import LengthBoundaryProof

namespace PlacementProof

/-- The Go engine accepts length-field widths one or two octets. This wrapper
makes that caller restriction explicit in the abstract length model. -/
def readLengthAtGo (data : List Nat) (cursor width : Nat) : Option (Nat × Nat) :=
  if width = 1 ∨ width = 2 then readLengthAt data cursor width else none

theorem read_length_at_go_success_width
    (data : List Nat) (cursor width value cursorAfter : Nat)
    (hread : readLengthAtGo data cursor width = some (value, cursorAfter)) :
    width = 1 ∨ width = 2 := by
  by_cases hwidth : width = 1 ∨ width = 2
  · exact hwidth
  · simp [readLengthAtGo, hwidth] at hread

theorem read_length_at_go_value_lt
    (data : List Nat) (cursor width value cursorAfter : Nat)
    (hbytes : ∀ octet, octet ∈ data → octet < 256)
    (hread : readLengthAtGo data cursor width = some (value, cursorAfter)) :
    value < 65536 := by
  have hwidth := read_length_at_go_success_width data cursor width value cursorAfter hread
  have hread' : readLengthAt data cursor width = some (value, cursorAfter) := by
    simpa [readLengthAtGo, hwidth] using hread
  have hvalue := read_length_at_value_lt data cursor width value cursorAfter hbytes hread'
  rcases hwidth with hwidth | hwidth <;> subst width
  · have hpow : 256 ^ 1 = 256 := by decide
    rw [hpow] at hvalue
    omega
  · have hpow : 256 ^ 2 = 65536 := by decide
    rw [hpow] at hvalue
    exact hvalue

theorem read_length_at_go_encoded
    (pre suf : List Nat) (width value : Nat)
    (hwidth : width = 1 ∨ width = 2)
    (hvalue : value < 256 ^ width) :
    readLengthAtGo (pre ++ encodeBigEndianOctets width value ++ suf)
        pre.length width =
      some (value, pre.length + width) := by
  have hgo : readLengthAtGo
      (pre ++ encodeBigEndianOctets width value ++ suf) pre.length width =
      readLengthAt (pre ++ encodeBigEndianOctets width value ++ suf)
        pre.length width := by
    simp [readLengthAtGo, hwidth]
  rw [hgo]
  exact read_length_at_encoded pre suf width value hvalue

theorem read_length_at_go_truncated
    (data : List Nat) (cursor width : Nat)
    (htruncated : data.length < cursor + width) :
    readLengthAtGo data cursor width = none := by
  by_cases hwidth : width = 1 ∨ width = 2
  · simp [readLengthAtGo, hwidth,
      read_length_at_truncated data cursor width htruncated]
  · simp [readLengthAtGo, hwidth]

/-- Constant-length boundary for a length field that does not include itself. -/
def constantExclusiveEnd (start width constant limit : Nat) : Option Nat :=
  if start + width + constant ≤ limit then
    some (start + width + constant)
  else
    none

theorem constant_exclusive_end_sound
    (start width constant limit stop : Nat)
    (h : constantExclusiveEnd start width constant limit = some stop) :
    stop = start + width + constant ∧ stop ≤ limit ∧
      stop - (start + width) = constant := by
  by_cases hfit : start + width + constant ≤ limit
  · simp only [constantExclusiveEnd, if_pos hfit, Option.some.injEq] at h
    subst stop
    exact ⟨rfl, hfit, by omega⟩
  · simp [constantExclusiveEnd, hfit] at h

theorem constant_exclusive_end_rejects
    (start width constant limit : Nat)
    (hover : limit < start + width + constant) :
    constantExclusiveEnd start width constant limit = none := by
  have hnot : ¬ start + width + constant ≤ limit := by omega
  simp [constantExclusiveEnd, hnot]

/-- Constant-length boundary for an inclusive length (constant includes its
own length-field width). -/
def constantInclusiveEnd (start width constant limit : Nat) : Option Nat :=
  if width ≤ constant ∧ start + constant ≤ limit then
    some (start + constant)
  else
    none

theorem constant_inclusive_end_sound
    (start width constant limit stop : Nat)
    (h : constantInclusiveEnd start width constant limit = some stop) :
    stop = start + constant ∧ width ≤ constant ∧ stop ≤ limit ∧
      stop - (start + width) = constant - width := by
  by_cases hfit : width ≤ constant ∧ start + constant ≤ limit
  · simp only [constantInclusiveEnd, if_pos hfit, Option.some.injEq] at h
    subst stop
    exact ⟨rfl, hfit.1, hfit.2, by omega⟩
  · simp [constantInclusiveEnd, hfit] at h

theorem constant_inclusive_end_rejects_short
    (start width constant limit : Nat) (hshort : constant < width) :
    constantInclusiveEnd start width constant limit = none := by
  have hnot : ¬ (width ≤ constant ∧ start + constant ≤ limit) := by omega
  simp [constantInclusiveEnd, hnot]

theorem constant_inclusive_end_rejects_beyond
    (start width constant limit : Nat) (hover : limit < start + constant) :
    constantInclusiveEnd start width constant limit = none := by
  have hnot : ¬ (width ≤ constant ∧ start + constant ≤ limit) := by omega
  simp [constantInclusiveEnd, hnot]

/-- Named-field length boundary: the decoded declared length must equal the
named field's expected value, and its following-octet end must fit the limit. -/
def namedLengthBoundary
    (cursorAfter declared expected limit : Nat) : Option Nat :=
  if declared = expected ∧ cursorAfter + declared ≤ limit then
    some (cursorAfter + declared)
  else
    none

theorem named_length_boundary_sound
    (cursorAfter declared expected limit stop : Nat)
    (h : namedLengthBoundary cursorAfter declared expected limit = some stop) :
    stop = cursorAfter + declared ∧ declared = expected ∧ stop ≤ limit ∧
      stop - cursorAfter = declared := by
  by_cases hfit : declared = expected ∧ cursorAfter + declared ≤ limit
  · simp only [namedLengthBoundary, if_pos hfit, Option.some.injEq] at h
    subst stop
    exact ⟨rfl, hfit.1, hfit.2, by omega⟩
  · simp [namedLengthBoundary, hfit] at h

theorem named_length_boundary_rejects_mismatch
    (cursorAfter declared expected limit : Nat) (hmismatch : declared ≠ expected) :
    namedLengthBoundary cursorAfter declared expected limit = none := by
  have hnot : ¬ (declared = expected ∧ cursorAfter + declared ≤ limit) := by
    intro h
    exact hmismatch h.1
  simp [namedLengthBoundary, hnot]

theorem named_length_boundary_rejects_beyond
    (cursorAfter declared expected limit : Nat)
    (hover : limit < cursorAfter + declared) :
    namedLengthBoundary cursorAfter declared expected limit = none := by
  have hnot : ¬ (declared = expected ∧ cursorAfter + declared ≤ limit) := by omega
  simp [namedLengthBoundary, hnot]

/-- For an inclusive named length, Go subtracts the length-field width before
matching the named field; exclusive named lengths keep the declared value. -/
def namedLengthValue (declared width : Nat) (includesSelf : Bool) : Option Nat :=
  if includesSelf then
    if width ≤ declared then some (declared - width) else none
  else
    some declared

theorem named_length_value_exclusive (declared width : Nat) :
    namedLengthValue declared width false = some declared := by
  simp [namedLengthValue]

theorem named_length_value_inclusive
    (declared width : Nat) (hfit : width ≤ declared) :
    namedLengthValue declared width true = some (declared - width) := by
  simp [namedLengthValue, hfit]

theorem named_length_value_rejects_short
    (declared width : Nat) (hshort : declared < width) :
    namedLengthValue declared width true = none := by
  have hnot : ¬ width ≤ declared := by omega
  simp [namedLengthValue, hnot]

#print axioms read_length_at_go_success_width
#print axioms read_length_at_go_value_lt
#print axioms read_length_at_go_encoded
#print axioms read_length_at_go_truncated
#print axioms constant_exclusive_end_sound
#print axioms constant_exclusive_end_rejects
#print axioms constant_inclusive_end_sound
#print axioms constant_inclusive_end_rejects_short
#print axioms constant_inclusive_end_rejects_beyond
#print axioms named_length_boundary_sound
#print axioms named_length_boundary_rejects_mismatch
#print axioms named_length_boundary_rejects_beyond
#print axioms named_length_value_exclusive
#print axioms named_length_value_inclusive
#print axioms named_length_value_rejects_short

end PlacementProof
