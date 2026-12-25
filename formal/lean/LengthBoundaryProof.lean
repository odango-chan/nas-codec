import PlacementProof

namespace PlacementProof

/-- A list of valid octet values decodes below the capacity of its byte width. -/
theorem decode_octets_lt
    (octets : List Nat)
    (hvalid : ∀ octet, octet ∈ octets → octet < 256) :
    decodeOctets octets < 256 ^ octets.length := by
  induction octets with
  | nil => simp [decodeOctets]
  | cons octet rest ih =>
      have hoctet : octet < 256 := hvalid octet (by simp)
      have hrest : ∀ item, item ∈ rest → item < 256 := by
        intro item hmem
        exact hvalid item (by simp [hmem])
      have htail := ih hrest
      have hsucc : decodeOctets rest + 1 ≤ 256 ^ rest.length :=
        Nat.succ_le_of_lt htail
      have hmul : 256 * (decodeOctets rest + 1) ≤
          256 * 256 ^ rest.length := Nat.mul_le_mul_left 256 hsucc
      have hstrict : octet + 256 * decodeOctets rest <
          256 * (decodeOctets rest + 1) := by
        simp only [Nat.mul_add, Nat.mul_one]
        omega
      have hpow : 256 * 256 ^ rest.length = 256 ^ (rest.length + 1) := by
        rw [Nat.pow_succ']
      have hresult := Nat.lt_of_lt_of_le hstrict hmul
      simpa [decodeOctets, hpow] using hresult

theorem decode_big_endian_octets_lt
    (octets : List Nat)
    (hvalid : ∀ octet, octet ∈ octets → octet < 256) :
    decodeBigEndianOctets octets < 256 ^ octets.length := by
  have hrev : ∀ octet, octet ∈ octets.reverse → octet < 256 := by
    intro octet hmem
    exact hvalid octet (by simpa using hmem)
  have h := decode_octets_lt octets.reverse hrev
  simpa [decodeBigEndianOctets, List.length_reverse] using h

/-- Read a big-endian length prefix and return `(value, cursorAfter)`.
The width is caller-selected (the Go engine accepts one or two octets). -/
def readLengthAt (data : List Nat) (cursor width : Nat) : Option (Nat × Nat) :=
  if cursor + width ≤ data.length then
    some (decodeBigEndianOctets ((data.drop cursor).take width), cursor + width)
  else
    none

theorem read_length_at_value_lt
    (data : List Nat) (cursor width value cursorAfter : Nat)
    (hbytes : ∀ octet, octet ∈ data → octet < 256)
    (hread : readLengthAt data cursor width = some (value, cursorAfter)) :
    value < 256 ^ width := by
  by_cases hfit : cursor + width ≤ data.length
  · simp only [readLengthAt, if_pos hfit, Option.some.injEq, Prod.mk.injEq] at hread
    rcases hread with ⟨hvalue, _hcursor⟩
    have hvalidSlice : ∀ octet,
        octet ∈ (data.drop cursor).take width → octet < 256 := by
      intro octet hmem
      exact hbytes octet (List.mem_of_mem_drop (List.mem_of_mem_take hmem))
    have hlength : ((data.drop cursor).take width).length = width := by
      rw [List.length_take, List.length_drop]
      omega
    have hbound := decode_big_endian_octets_lt
      ((data.drop cursor).take width) hvalidSlice
    rw [hlength] at hbound
    simpa [hvalue] using hbound
  · simp only [readLengthAt, if_neg hfit] at hread
    contradiction

theorem read_length_at_truncated
    (data : List Nat) (cursor width : Nat)
    (htruncated : data.length < cursor + width) :
    readLengthAt data cursor width = none := by
  have hnot : ¬ cursor + width ≤ data.length := by omega
  simp [readLengthAt, hnot]

theorem read_length_at_encoded
    (pre suf : List Nat) (width value : Nat)
    (hvalue : value < 256 ^ width) :
    readLengthAt (pre ++ encodeBigEndianOctets width value ++ suf)
        pre.length width =
      some (value, pre.length + width) := by
  have hlen : (encodeBigEndianOctets width value).length = width := by
    simp [encodeBigEndianOctets, encode_octets_length]
  have hfit : pre.length + width ≤
      (pre ++ encodeBigEndianOctets width value ++ suf).length := by
    simp [hlen]
  simp only [readLengthAt, if_pos hfit]
  have hdrop :
      (pre ++ encodeBigEndianOctets width value ++ suf).drop pre.length =
        encodeBigEndianOctets width value ++ suf := by
    simp
  rw [hdrop]
  have htake : (encodeBigEndianOctets width value ++ suf).take width =
      encodeBigEndianOctets width value := by
    have htake0 : List.take (encodeBigEndianOctets width value).length
        (encodeBigEndianOctets width value ++ suf) =
        encodeBigEndianOctets width value := List.take_left
    simpa [hlen] using htake0
  simp [htake, decode_encode_big_endian_octets width value hvalue]

/-- The boundary check for a "following octets" length. -/
def followingOctetsEnd (cursorAfter declared limit : Nat) : Option Nat :=
  if cursorAfter + declared ≤ limit then some (cursorAfter + declared) else none

theorem following_octets_end_sound
    (cursorAfter declared limit stop : Nat)
    (h : followingOctetsEnd cursorAfter declared limit = some stop) :
    stop = cursorAfter + declared ∧ stop ≤ limit ∧
      stop - cursorAfter = declared := by
  by_cases hfit : cursorAfter + declared ≤ limit
  · simp only [followingOctetsEnd, if_pos hfit, Option.some.injEq] at h
    subst stop
    refine ⟨rfl, hfit, by omega⟩
  · simp [followingOctetsEnd, hfit] at h

theorem following_octets_end_rejects
    (cursorAfter declared limit : Nat)
    (hover : limit < cursorAfter + declared) :
    followingOctetsEnd cursorAfter declared limit = none := by
  have hnot : ¬ cursorAfter + declared ≤ limit := by omega
  simp [followingOctetsEnd, hnot]

/-- The boundary check for an inclusive length (the length includes its own
width). The result is the exclusive end of the length-delimited element. -/
def inclusiveOctetsEnd (start width declared limit : Nat) : Option Nat :=
  if width ≤ declared ∧ start + declared ≤ limit then
    some (start + declared)
  else
    none

theorem inclusive_octets_end_sound
    (start width declared limit stop : Nat)
    (h : inclusiveOctetsEnd start width declared limit = some stop) :
    stop = start + declared ∧ width ≤ declared ∧ stop ≤ limit ∧
      stop - (start + width) = declared - width := by
  by_cases hfit : width ≤ declared ∧ start + declared ≤ limit
  · simp only [inclusiveOctetsEnd, if_pos hfit, Option.some.injEq] at h
    subst stop
    refine ⟨rfl, hfit.1, hfit.2, by omega⟩
  · simp [inclusiveOctetsEnd, hfit] at h

theorem inclusive_octets_end_rejects_short
    (start width declared limit : Nat) (hshort : declared < width) :
    inclusiveOctetsEnd start width declared limit = none := by
  have hnot : ¬ (width ≤ declared ∧ start + declared ≤ limit) := by omega
  simp [inclusiveOctetsEnd, hnot]

theorem inclusive_octets_end_rejects_beyond
    (start width declared limit : Nat) (hover : limit < start + declared) :
    inclusiveOctetsEnd start width declared limit = none := by
  have hnot : ¬ (width ≤ declared ∧ start + declared ≤ limit) := by omega
  simp [inclusiveOctetsEnd, hnot]

/-- Reading an encoded exclusive length prefix and then checking its following
octets boundary gives the exact end when the declared value fits the limit. -/
theorem read_length_at_encoded_following_boundary
    (pre suf : List Nat) (width value limit : Nat)
    (hvalue : value < 256 ^ width)
    (hlimit : pre.length + width + value ≤ limit) :
    readLengthAt (pre ++ encodeBigEndianOctets width value ++ suf)
        pre.length width =
        some (value, pre.length + width) ∧
      followingOctetsEnd (pre.length + width) value limit =
        some (pre.length + width + value) := by
  constructor
  · exact read_length_at_encoded pre suf width value hvalue
  · simp [followingOctetsEnd, hlimit]

/-- Reading an encoded inclusive length prefix and then checking its inclusive
boundary gives the exact end when the value covers its own width and fits the
limit. -/
theorem read_length_at_encoded_inclusive_boundary
    (pre suf : List Nat) (width value limit : Nat)
    (hvalue : value < 256 ^ width)
    (hwidth : width ≤ value)
    (hlimit : pre.length + value ≤ limit) :
    readLengthAt (pre ++ encodeBigEndianOctets width value ++ suf)
        pre.length width =
        some (value, pre.length + width) ∧
      inclusiveOctetsEnd pre.length width value limit =
        some (pre.length + value) := by
  constructor
  · exact read_length_at_encoded pre suf width value hvalue
  · simp [inclusiveOctetsEnd, hwidth, hlimit]

#print axioms decode_octets_lt
#print axioms decode_big_endian_octets_lt
#print axioms read_length_at_value_lt
#print axioms read_length_at_truncated
#print axioms read_length_at_encoded
#print axioms following_octets_end_sound
#print axioms following_octets_end_rejects
#print axioms inclusive_octets_end_sound
#print axioms inclusive_octets_end_rejects_short
#print axioms inclusive_octets_end_rejects_beyond
#print axioms read_length_at_encoded_following_boundary
#print axioms read_length_at_encoded_inclusive_boundary

end PlacementProof
