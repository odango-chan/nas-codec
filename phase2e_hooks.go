package nascodec

import "google.golang.org/protobuf/reflect/protoreflect"

// phase2eObserver is an internal, build-gated diagnostic hook used only by the
// Phase 2-E experiment build (go build -tags phase2ediag). The default build
// never installs an observer, so verification and encode/decode behavior are
// unchanged. The interface is intentionally unexported and does not extend the
// public API.
type phase2eObserver interface {
	noteCondition(ruleID, field, messageType string, decode bool)
	missingContext(key string)
}

// decodeHooks carries optional internal experiment hooks. A nil validate field
// means the production validateMessageConditions path. The default Decode entry
// point always passes the zero value.
type decodeHooks struct {
	observer phase2eObserver
	validate func(*MessageType, protoreflect.Message, *evalContext) error
}

func (c *evalContext) noteMissingContext(key string) {
	if c != nil && c.phase2e != nil {
		c.phase2e.missingContext(key)
	}
}

func (c *evalContext) noteCondition(ruleID, field, messageType string, decode bool) {
	if c != nil && c.phase2e != nil {
		c.phase2e.noteCondition(ruleID, field, messageType, decode)
	}
}
