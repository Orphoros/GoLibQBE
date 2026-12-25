package golibqbe

import "github.com/Orphoros/GoLibQBE/statics"

// CallArg is an ABI-typed operand, an environment operand, or a variadic marker.
type CallArg struct {
	Type       statics.T_QBE_TYPE
	TypeSource *ObjQbeType // optional live aggregate reference
	Value      QbeElement
	Variadic   bool
}

// PhiIncoming associates a predecessor block with its value.
type PhiIncoming struct {
	Label       string
	Predecessor QbeElement // optional live label reference
	Value       QbeElement
}

// ObjQbeInstr represents regular instructions, jumps, call and phi. Regular
// operands are comma-separated; calls and phi have their own structured syntax.
type ObjQbeInstr struct {
	Destination     TemporaryRef // optional live result reference
	IdentTypeSource *ObjQbeType
	Ident           *string
	IdentSigil      *statics.T_QBE_SIGIL
	IdentExtty      *statics.T_QBE_TYPE
	Visitor         QbeVisitor
	Inst            statics.T_QBE_INST
	Args            []QbeElement
	CallArgs        []CallArg
	Incoming        []PhiIncoming
}

func NewQbeInstrBuilder(v QbeVisitor, inst statics.T_QBE_INST) *ObjQbeInstr {
	return &ObjQbeInstr{Visitor: v, Inst: inst}
}
func (s *ObjQbeInstr) AddArg(arg QbeElement) *ObjQbeInstr { return s.AddArgs(arg) }
func (s *ObjQbeInstr) AddArgs(args ...QbeElement) *ObjQbeInstr {
	normalized := make([]QbeElement, len(args))
	for i, a := range args {
		normalized[i] = reference(a, instructionArgRole(s.Inst, len(s.Args)+i))
	}
	s.Args = append(s.Args, normalized...)
	return s
}
func (s *ObjQbeInstr) AssignToIdentFuncScope(name TemporaryRef, t TypeRef) *ObjQbeInstr {
	scope := statics.QBE_SIGIL_FUNC_LABEL
	// A result may reference another result, but never itself, even indirectly.
	resolved := *resolveReferencePath(name, temporaryRole, map[any]bool{s: true}).(*ObjQbeValue).Ident
	typ := resolveType(t)
	s.Destination = nil
	if _, ok := name.(string); !ok {
		s.Destination = name
	}
	s.IdentTypeSource = typeSource(t)
	s.Ident = &resolved
	s.IdentSigil = &scope
	s.IdentExtty = &typ
	return s
}

// Assign is shorthand for AssignToIdentFuncScope.
func (s *ObjQbeInstr) Assign(name TemporaryRef, t TypeRef) *ObjQbeInstr {
	return s.AssignToIdentFuncScope(name, t)
}

// AssignToIdentGlobalScope is retained for source compatibility, but panics:
// QBE globals are addresses, not instruction destinations. Use a store instead.
// Deprecated: assign to a temporary or store through a global address.
func (s *ObjQbeInstr) AssignToIdentGlobalScope(_ GlobalRef, _ TypeRef) *ObjQbeInstr {
	panic("golibqbe: QBE cannot assign instruction results to globals; use store")
}
func NewQbeCallBuilder(v QbeVisitor, callee CalleeRef) *ObjQbeInstr {
	return NewQbeInstrBuilder(v, statics.QBE_INST_CALL).AddArg(reference(callee, calleeRole))
}
func (s *ObjQbeInstr) AddCallArg(t TypeRef, value QbeElement) *ObjQbeInstr {
	if s.Inst != statics.QBE_INST_CALL {
		panic("golibqbe: typed arguments are only valid on call")
	}
	s.CallArgs = append(s.CallArgs, Arg(t, value))
	return s
}
func (s *ObjQbeInstr) AddEnvArg(value QbeElement) *ObjQbeInstr {
	return s.AddCallArg(statics.QBE_TYPE_ENV, value)
}
func (s *ObjQbeInstr) AddVariadicMarker() *ObjQbeInstr {
	if s.Inst != statics.QBE_INST_CALL {
		panic("golibqbe: variadic marker is only valid on call")
	}
	s.CallArgs = append(s.CallArgs, CallArg{Variadic: true})
	return s
}
func NewQbePhiBuilder(v QbeVisitor, name TemporaryRef, t TypeRef) *ObjQbeInstr {
	return NewQbeInstrBuilder(v, statics.QBE_INST_PHI).Assign(name, t)
}
func (s *ObjQbeInstr) AddIncoming(label BlockRef, value QbeElement) *ObjQbeInstr {
	if s.Inst != statics.QBE_INST_PHI {
		panic("golibqbe: incoming edges are only valid on phi")
	}
	s.Incoming = append(s.Incoming, Incoming(label, value))
	return s
}
func (s *ObjQbeInstr) Accept(v QbeVisitor) []byte { return visitorOrDefault(v).VisitInstr(s) }
func (s *ObjQbeInstr) Build() []byte              { return s.Accept(s.Visitor) }

// DestinationName returns the current result name, without the percent sigil.
// A result-less instruction has no value and panics if referenced as one.
func (s *ObjQbeInstr) DestinationName() string {
	return referenceName(s, temporaryRole)
}

// ResultType returns the current result type (including a live aggregate).
func (s *ObjQbeInstr) ResultType() statics.T_QBE_TYPE {
	if s.IdentExtty == nil {
		return statics.QBE_TYPE_VOID
	}
	return currentType(*s.IdentExtty, s.IdentTypeSource)
}

// PredecessorName returns the current incoming block name without @.
func (p PhiIncoming) PredecessorName() string {
	if p.Predecessor != nil {
		return referenceName(p.Predecessor, blockRole)
	}
	return requireName(p.Label)
}

// ABIType returns the current ABI argument type.
func (a CallArg) ABIType() statics.T_QBE_TYPE { return currentType(a.Type, a.TypeSource) }

func instructionArgRole(op statics.T_QBE_INST, index int) refRole {
	switch op {
	case statics.QBE_INST_JMP:
		return blockRole
	case statics.QBE_INST_JNZ:
		if index > 0 {
			return blockRole
		}
	case statics.QBE_INST_CALL:
		return calleeRole
	}
	return operandRole
}

func checkedCallArgs(args []CallArg) []CallArg {
	out := append([]CallArg(nil), args...)
	for i, a := range out {
		if !a.Variadic {
			requireABIType(a.ABIType(), true, false)
			out[i].Value = operand(a.Value)
		}
	}
	return out
}
func checkedIncoming(incoming []PhiIncoming) []PhiIncoming {
	out := append([]PhiIncoming(nil), incoming...)
	for i, a := range out {
		a.PredecessorName()
		out[i].Value = operand(a.Value)
	}
	return out
}
