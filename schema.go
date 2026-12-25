package nascodec

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
)

// ContractRulesRegistryVersion is the rule-registry version implemented by this
// engine build. It is part of the public API and is distinct from the
// nascodec.v1 Protobuf option namespace: the namespace version names the
// contract package, while this value names the rule-registry generation.
//
// A registry version identifies the rule vocabulary generation: it changes when
// rules are added, removed, renamed or re-kinded. It is not a declaration that
// every rule in the generation is executable by this engine build; rule
// execution capability is a separate axis and unsupported rule kinds,
// unsupported condition operands and INCOMPLETE rules still fail closed when an
// operation needs them.
const ContractRulesRegistryVersion uint32 = 8

// supportedRulesRegistryVersions is the closed set of rule-registry
// generations whose rule structure this engine build can decode. This engine
// supports registry v8 only. Registry v1 is not accepted through a compatibility
// path; an unlisted version is rejected instead of being interpreted or
// bypassed. A registry version is not the nascodec.v1 contract namespace.
var supportedRulesRegistryVersions = [...]uint32{8}

// LoadOptions controls descriptor loading and schema identity verification.
//
// The zero value accepts any declared schema version and only the rule registry
// version implemented by this engine build. The engine never binds itself to a
// fixed descriptor digest or to a fixed schema version: a caller that needs a
// reproducible input pins it explicitly through ExpectedSHA256 and, optionally,
// SupportedSchemaVersions.
type LoadOptions struct {
	// ExpectedSHA256 is the expected hex SHA-256 of the descriptor set bytes.
	// When empty the digest is not checked; the loaded digest is still reported
	// by Schema.DescriptorSHA256 and Decoded.DescriptorSHA256. When set, a
	// mismatch fails with ErrDescriptorDigestMismatch.
	ExpectedSHA256 string
	// SupportedSchemaVersions restricts the accepted schema_version values
	// declared by the descriptor set's files. When empty, any version declared
	// consistently by the schema files is accepted, because the schema version
	// belongs to the caller's schema and not to this engine.
	SupportedSchemaVersions []string
	// SupportedRegistryVersions restricts the accepted embedded rule registry
	// versions. When empty it selects the engine's closed set of implemented
	// registry generations ({5}). A non-empty value may only narrow that set:
	// it can never make an unimplemented version acceptable. A requested version
	// outside the engine's implemented set is rejected, and the embedded
	// registry version must appear in both the engine's set and the caller's
	// list.
	SupportedRegistryVersions []uint32
}

// Schema is a loaded, validated NAS schema. It is immutable after loading and
// safe for concurrent Decode/Encode calls.
type Schema struct {
	raw             []byte
	sha256          string
	files           *protoregistry.Files
	filesMeta       map[string]*FileMeta
	spec            string
	schemaVersion   string
	registryVersion uint32

	exts extSet

	rules     map[string]*Rule
	messages  map[protoreflect.FullName]*MessageType
	epdGroups map[uint32]*epdGroup
	ieMeta    map[protoreflect.FullName]*IEMeta
	wireMeta  map[protoreflect.FullName]*WireMeta
	envMeta   map[protoreflect.FullName]*EnvelopeMeta

	ieRuleCache map[protoreflect.FullName][]*Rule

	// fieldsByMessage is the derived field metadata plan for every message in
	// the descriptor set (NAS messages, IE value structures and nested element
	// messages). It is a cache derived from the DescriptorSet.
	fieldsByMessage map[protoreflect.FullName][]*Field
	fieldByName     map[protoreflect.FullName]map[protoreflect.Name]*Field
	placementPlans  map[placementPlanKey]*placementPlan
}

type extSet struct {
	file     protoreflect.ExtensionDescriptor
	message  protoreflect.ExtensionDescriptor
	ie       protoreflect.ExtensionDescriptor
	wire     protoreflect.ExtensionDescriptor
	envelope protoreflect.ExtensionDescriptor
	field    protoreflect.ExtensionDescriptor
}

// MessageType is one NAS message descriptor with its decoded metadata.
type MessageType struct {
	Desc     protoreflect.MessageDescriptor
	Meta     MessageMeta
	Wire     *WireMeta
	Envelope *EnvelopeMeta
	Fields   []*Field
	// Header contains mandatory, non-IEI fields with format V: the fixed header
	// whose field positions are declared by bit coordinates or fixed octet
	// widths. The message-type selector, when present, is one of these fields.
	Header []*Field
	// Spare contains explicit four-bit spare fields, regardless of whether
	// their position belongs to the fixed header or mandatory imperative part.
	Spare []*Field
	// Mandatory contains the mandatory imperative part of a dispatchable
	// message: every mandatory non-IEI field after the message-type selector,
	// whether its format is V, LV or LV-E. They are encoded after the fixed
	// header and before the optional IEI-bearing part.
	Mandatory []*Field
	// Optional contains the IEI-bearing fields whose declared presence is
	// OPTIONAL. Presence, not the mere presence of an IEI, decides this
	// classification.
	Optional []*Field
	// Conditional contains the IEI-bearing fields whose declared presence is
	// CONDITIONAL. Their inclusion is governed by the structured condition
	// rule; they are still located by their IEI on receive, exactly like an
	// optional occurrence.
	Conditional []*Field
	FieldByName map[protoreflect.Name]*Field
	Selector    *Field
	// SelectorOffset is the octet offset of the message-type selector inside
	// the plain NAS header.
	SelectorOffset int
	// Dispatchable reports whether this message is selected by EPD and message
	// type and can be the target of Schema.Decode. A non-dispatchable message
	// (for example the security-protected wrapper) carries no message-type
	// selector; no synthetic type code is assigned to it.
	Dispatchable bool

	// headerLayout and fixedHeaderOctets are derived from Header at Load time.
	headerLayout      []headerFieldLayout
	fixedHeaderOctets int
	// mandatoryLayout and fixedMandatoryVOctets describe the leading V-format
	// fields of the mandatory imperative part. Length-prefixed LV/LV-E fields
	// follow that fixed V block.
	mandatoryLayout       []headerFieldLayout
	fixedMandatoryVOctets int

	// ieFields is the IEI-bearing part in canonical encoding order: Optional
	// and Conditional merged by encoding_order. It is derived at Load time and
	// is the only list the Decode/Encode IE interpreters iterate.
	ieFields []*Field
}

type headerFieldLayout struct {
	field     *Field
	bitOffset int
	bitWidth  int
	variable  bool
}

type epdGroup struct {
	epd            uint32
	selectorOffset int
	selectorWidth  int
	messages       map[uint32]*MessageType
}

// Load parses and validates the FileDescriptorSet bytes and returns the derived
// execution schema. The returned Schema contains an internal execution cache
// derived entirely from the DescriptorSet; it is not an authored model.
func Load(descriptorSet []byte, opts LoadOptions) (*Schema, error) {
	if len(descriptorSet) == 0 {
		return nil, newError(ErrInvalidDescriptor, "empty FileDescriptorSet")
	}
	sum := sha256.Sum256(descriptorSet)
	digest := hex.EncodeToString(sum[:])
	if expected := opts.ExpectedSHA256; expected != "" && !strings.EqualFold(expected, digest) {
		return nil, newError(ErrDescriptorDigestMismatch, "descriptor SHA-256 is %s, expected %s", digest, expected)
	}

	fds := &descriptorpb.FileDescriptorSet{}
	if err := proto.Unmarshal(descriptorSet, fds); err != nil {
		return nil, newError(ErrInvalidDescriptor, "cannot unmarshal FileDescriptorSet: %v", err)
	}
	files, err := protodesc.NewFiles(fds)
	if err != nil {
		return nil, newError(ErrInvalidDescriptor, "cannot build proto registry: %v", err)
	}

	s := &Schema{
		raw:             descriptorSet,
		sha256:          digest,
		files:           files,
		filesMeta:       map[string]*FileMeta{},
		rules:           map[string]*Rule{},
		messages:        map[protoreflect.FullName]*MessageType{},
		epdGroups:       map[uint32]*epdGroup{},
		ieMeta:          map[protoreflect.FullName]*IEMeta{},
		wireMeta:        map[protoreflect.FullName]*WireMeta{},
		envMeta:         map[protoreflect.FullName]*EnvelopeMeta{},
		ieRuleCache:     map[protoreflect.FullName][]*Rule{},
		fieldsByMessage: map[protoreflect.FullName][]*Field{},
		fieldByName:     map[protoreflect.FullName]map[protoreflect.Name]*Field{},
		placementPlans:  map[placementPlanKey]*placementPlan{},
	}

	if err := s.resolveExtensions(); err != nil {
		return nil, err
	}
	if err := s.loadFileMetadata(opts); err != nil {
		return nil, err
	}
	if err := s.loadRuleRegistry(); err != nil {
		return nil, err
	}
	if err := s.validateRuleRegistryReferences(); err != nil {
		return nil, err
	}
	if err := s.scanDescriptors(); err != nil {
		return nil, err
	}
	if err := s.buildMessages(); err != nil {
		return nil, err
	}
	if err := s.validateRuleReferences(); err != nil {
		return nil, err
	}
	if err := s.buildPlacementPlans(); err != nil {
		return nil, err
	}
	if err := s.validateConsistencyRules(); err != nil {
		return nil, err
	}
	if err := s.prewarmRuleCaches(); err != nil {
		return nil, err
	}
	return s, nil
}

// prewarmRuleCaches populates the derived per-message rule caches while Load is
// still the only owner of the Schema. Decode and Encode never mutate the Schema,
// so a loaded Schema is safe for concurrent use.
//
// Prewarming also validates every rule reference the interpreter can reach, so a
// structurally invalid descriptor set (a missing or wrong-kind nested rule
// reference, or an element-layout reference cycle) is rejected here with
// ErrInvalidDescriptor instead of being discovered by the first Decode or Encode
// call.
func (s *Schema) prewarmRuleCaches() error {
	var walk func(messages protoreflect.MessageDescriptors) error
	walk = func(messages protoreflect.MessageDescriptors) error {
		for _, message := range sortedMessages(messages) {
			if _, err := s.ieRules(message); err != nil {
				return err
			}
			if message.Messages().Len() > 0 {
				if err := walk(message.Messages()); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, file := range s.allFiles() {
		if err := walk(file.Messages()); err != nil {
			return err
		}
	}
	return nil
}

// DescriptorSHA256 returns the SHA-256 of the loaded descriptor set bytes,
// whether or not the caller pinned an expected digest with LoadOptions.ExpectedSHA256.
func (s *Schema) DescriptorSHA256() string { return s.sha256 }

// SchemaVersion returns the schema version declared by the descriptor set.
func (s *Schema) SchemaVersion() string { return s.schemaVersion }

// RulesRegistryVersion returns the embedded rule registry version.
func (s *Schema) RulesRegistryVersion() uint32 { return s.registryVersion }

// Specification returns the specification string declared by the descriptor set.
func (s *Schema) Specification() string { return s.spec }

// Messages returns the indexed NAS message types keyed by their ProtoBuf full
// name. The returned map must not be modified.
func (s *Schema) Messages() map[protoreflect.FullName]*MessageType { return s.messages }

// MessageByFullName resolves a NAS message type from a ProtoBuf message
// descriptor full name.
func (s *Schema) MessageByFullName(name protoreflect.FullName) (*MessageType, bool) {
	mt, ok := s.messages[name]
	return mt, ok
}

// Rule returns one rule by id.
func (s *Schema) Rule(id string) (*Rule, bool) {
	r, ok := s.rules[id]
	return r, ok
}

// Rules returns the embedded rule registry keyed by rule id. The returned map
// and its Rule values are derived from the DescriptorSet and must not be
// modified. It is intended for coverage and audit tooling; execution still goes
// through the message/field metadata and the fail-closed rule checks.
func (s *Schema) Rules() map[string]*Rule { return s.rules }

// allFiles returns the descriptor files of the set in a stable order.
func (s *Schema) allFiles() []protoreflect.FileDescriptor {
	var files []protoreflect.FileDescriptor
	s.files.RangeFiles(func(fd protoreflect.FileDescriptor) bool {
		files = append(files, fd)
		return true
	})
	sort.Slice(files, func(i, j int) bool { return files[i].Path() < files[j].Path() })
	return files
}

func (s *Schema) resolveExtensions() error {
	find := func(name string) (protoreflect.ExtensionDescriptor, error) {
		d, err := s.files.FindDescriptorByName(protoreflect.FullName(name))
		if err != nil {
			return nil, newError(ErrInvalidDescriptor, "required NAS option %q is not present: %v", name, err)
		}
		ext, ok := d.(protoreflect.ExtensionDescriptor)
		if !ok {
			return nil, newError(ErrInvalidDescriptor, "%q is not a proto extension", name)
		}
		return ext, nil
	}
	var err error
	if s.exts.file, err = find("nascodec.v1.nas_file"); err != nil {
		return err
	}
	if s.exts.message, err = find("nascodec.v1.nas_message"); err != nil {
		return err
	}
	if s.exts.ie, err = find("nascodec.v1.nas_ie"); err != nil {
		return err
	}
	if s.exts.wire, err = find("nascodec.v1.nas_wire"); err != nil {
		return err
	}
	if s.exts.envelope, err = find("nascodec.v1.nas_envelope"); err != nil {
		return err
	}
	if s.exts.field, err = find("nascodec.v1.nas"); err != nil {
		return err
	}
	return nil
}

func (s *Schema) loadFileMetadata(opts LoadOptions) error {
	var schemaVersions []string
	var registryVersions []uint32
	identities := map[string]bool{}
	for _, fd := range s.allFiles() {
		meta, ok, err := decodeOption(fd.Options(), s.exts.file)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		fm, err := convertFileMeta(meta)
		if err != nil {
			return err
		}
		s.filesMeta[fd.Path()] = &fm
		schemaVersions = append(schemaVersions, fm.SchemaVersion)
		// Only the file that carries the embedded rule registry declares the
		// registry version; other schema files leave it unset.
		if fm.RulesRegistryVersion != 0 || fm.RuleCount != 0 {
			registryVersions = append(registryVersions, fm.RulesRegistryVersion)
		}
		if fm.SchemaIdentity != "" {
			if identities[fm.SchemaIdentity] {
				return newError(ErrInvalidDescriptor, "duplicate schema identity %q", fm.SchemaIdentity)
			}
			identities[fm.SchemaIdentity] = true
		}
		if s.spec == "" {
			s.spec = fm.Specification
		}
	}
	if len(schemaVersions) == 0 {
		return newError(ErrInvalidDescriptor, "descriptor set declares no schema file option")
	}
	for _, v := range schemaVersions {
		if v == "" {
			return newError(ErrInvalidDescriptor, "schema file option declares an empty schema_version")
		}
		if v != schemaVersions[0] {
			return newError(ErrInvalidDescriptor, "schema files declare inconsistent schema versions: %v", schemaVersions)
		}
	}
	for _, v := range registryVersions {
		if v != registryVersions[0] {
			return newError(ErrInvalidDescriptor, "schema files declare inconsistent rule registry versions: %v", registryVersions)
		}
	}
	if len(registryVersions) == 0 {
		return newError(ErrInvalidDescriptor, "descriptor set declares no embedded rule registry version")
	}
	s.schemaVersion = schemaVersions[0]
	s.registryVersion = registryVersions[0]

	if acceptedSchemas := opts.SupportedSchemaVersions; len(acceptedSchemas) != 0 && !containsString(acceptedSchemas, s.schemaVersion) {
		return &Error{Code: ErrUnsupportedSchemaVersion, Offset: -1,
			Message: fmt.Sprintf("schema version %q is not accepted by the caller (accepted %v)", s.schemaVersion, acceptedSchemas)}
	}
	acceptedRegistry := append([]uint32(nil), supportedRulesRegistryVersions[:]...)
	if requested := opts.SupportedRegistryVersions; len(requested) != 0 {
		for _, v := range requested {
			if !containsUint32(acceptedRegistry, v) {
				return &Error{Code: ErrUnsupportedRegistryVersion, Offset: -1,
					Message: fmt.Sprintf("requested rule registry version %d is not supported by this engine build (supported %v)", v, acceptedRegistry)}
			}
		}
		acceptedRegistry = append([]uint32(nil), requested...)
	}
	if !containsUint32(acceptedRegistry, s.registryVersion) {
		return &Error{Code: ErrUnsupportedRegistryVersion, Offset: -1,
			Message: fmt.Sprintf("rule registry version %d is not supported by this engine build (supported %v)", s.registryVersion, acceptedRegistry)}
	}
	return nil
}

func containsString(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func containsUint32(values []uint32, want uint32) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func (s *Schema) loadRuleRegistry() error {
	// The registry travels in the file option of the schema files; locate the
	// file(s) that carry rules rather than relying on a hard-coded path.
	decoded := 0
	paths := make([]string, 0, len(s.filesMeta))
	for path := range s.filesMeta {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		fd, err := s.files.FindFileByPath(path)
		if err != nil {
			return newError(ErrInvalidDescriptor, "cannot resolve file %q: %v", path, err)
		}
		meta, ok, err := decodeOption(fd.Options(), s.exts.file)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		rulesFD, err := lookupMsgField(meta, "rules")
		if err != nil {
			return err
		}
		list := meta.Get(rulesFD).List()
		for i := 0; i < list.Len(); i++ {
			rule, err := convertRule(list.Get(i).Message())
			if err != nil {
				return err
			}
			if rule.ID == "" {
				return newError(ErrInvalidDescriptor, "rule registry contains an empty rule id")
			}
			if !validRuleReadiness(rule.Readiness) {
				return newError(ErrInvalidDescriptor, "rule %s declares unknown readiness %d", rule.ID, rule.Readiness)
			}
			if rule.Readiness == readinessSemanticOnly && rule.Kind != ruleKindConditional {
				return newError(ErrInvalidDescriptor, "semantic-only rule %s must be conditional", rule.ID)
			}
			if _, exists := s.rules[rule.ID]; exists {
				return newError(ErrInvalidDescriptor, "duplicate rule id %q", rule.ID)
			}
			s.rules[rule.ID] = rule
			decoded++
		}
	}
	for _, rule := range s.rules {
		if rule.ElementLayout != nil {
			if err := s.checkLayoutReadiness(rule.ElementLayout.Steps); err != nil {
				return err
			}
		}
	}
	if decoded == 0 {
		return newError(ErrInvalidDescriptor, "embedded rule registry is empty")
	}
	for _, fm := range s.filesMeta {
		if fm.RuleCount != 0 && fm.RuleCount != decoded {
			return newError(ErrInvalidDescriptor, "declared rule count %d differs from decoded registry %d", fm.RuleCount, decoded)
		}
	}
	return nil
}

func (s *Schema) checkLayoutReadiness(steps []LayoutStep) error {
	for _, step := range steps {
		if r := s.rules[step.ConditionRuleID]; r != nil && r.Readiness == readinessSemanticOnly {
			return newError(ErrInvalidDescriptor, "semantic-only rule %s cannot determine wire layout", r.ID)
		}
		if err := s.checkLayoutReadiness(step.Steps); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) scanDescriptors() error {
	var walk func(msgs protoreflect.MessageDescriptors) error
	walk = func(msgs protoreflect.MessageDescriptors) error {
		for _, md := range sortedMessages(msgs) {
			if md.Options() != nil {
				if meta, ok, err := decodeOption(md.Options(), s.exts.ie); err != nil {
					return err
				} else if ok {
					im, err := convertIEMeta(meta)
					if err != nil {
						return err
					}
					copied := im
					s.ieMeta[md.FullName()] = &copied
				}
				if meta, ok, err := decodeOption(md.Options(), s.exts.wire); err != nil {
					return err
				} else if ok {
					wm, err := convertWireMeta(meta)
					if err != nil {
						return err
					}
					copied := wm
					s.wireMeta[md.FullName()] = &copied
				}
				if meta, ok, err := decodeOption(md.Options(), s.exts.envelope); err != nil {
					return err
				} else if ok {
					em, err := convertEnvelopeMeta(meta)
					if err != nil {
						return err
					}
					copied := em
					s.envMeta[md.FullName()] = &copied
				}
			}
			if err := s.buildFieldPlan(md); err != nil {
				return err
			}
			if err := s.validateValueCoordinates(md); err != nil {
				return err
			}
			if md.Messages().Len() > 0 {
				if err := walk(md.Messages()); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, fd := range s.allFiles() {
		if err := walk(fd.Messages()); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) buildMessages() error {
	var walk func(msgs protoreflect.MessageDescriptors) error
	walk = func(msgs protoreflect.MessageDescriptors) error {
		for _, md := range sortedMessages(msgs) {
			meta, ok, err := decodeOption(md.Options(), s.exts.message)
			if err != nil {
				return err
			}
			if ok {
				mm, err := convertMessageMeta(meta)
				if err != nil {
					return err
				}
				if mm.SchemaVersion == "" {
					return newError(ErrInvalidDescriptor, "NAS message %s declares no schema_version", md.FullName())
				}
				if mm.SchemaVersion != s.schemaVersion {
					return newError(ErrInvalidDescriptor, "NAS message %s declares schema_version %q, but the schema set declares %q", md.FullName(), mm.SchemaVersion, s.schemaVersion)
				}
				mt, err := s.buildMessageType(md, mm)
				if err != nil {
					return err
				}
				if _, exists := s.messages[md.FullName()]; exists {
					return newError(ErrInvalidDescriptor, "duplicate NAS message %s", md.FullName())
				}
				s.messages[md.FullName()] = mt
			}
			if err := s.buildFieldPlan(md); err != nil {
				return err
			}
			if md.Messages().Len() > 0 {
				if err := walk(md.Messages()); err != nil {
					return err
				}
			}
		}
		return nil
	}
	for _, fd := range s.allFiles() {
		if err := walk(fd.Messages()); err != nil {
			return err
		}
	}
	return nil
}

func sortedMessages(msgs protoreflect.MessageDescriptors) []protoreflect.MessageDescriptor {
	out := make([]protoreflect.MessageDescriptor, 0, msgs.Len())
	for i := 0; i < msgs.Len(); i++ {
		out = append(out, msgs.Get(i))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].FullName() < out[j].FullName() })
	return out
}
