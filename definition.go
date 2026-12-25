package golibqbe

import "github.com/Orphoros/GoLibQBE/statics"

// Linkage is shared by functions and data. A nil SectionFlags omits the flags.
type Linkage struct {
	Exported, ThreadLocal bool
	Section               *string
	SectionFlags          *string
}

func (l *Linkage) setSection(name string, flags []string) {
	if len(flags) > 1 {
		panic("golibqbe: at most one section flags string")
	}
	l.Section = &name
	l.SectionFlags = nil
	if len(flags) == 1 {
		l.SectionFlags = &flags[0]
	}
}

// Param represents an ABI parameter or the variadic marker.
type Param struct {
	Type       statics.T_QBE_TYPE
	Name       string
	Temporary  TemporaryRef // optional live temporary reference
	TypeSource *ObjQbeType
	Variadic   bool
}

// ObjQbeFunction is a function definition. An empty ReturnType denotes void.
type ObjQbeFunction struct {
	Visitor          QbeVisitor
	Name             string
	ReturnType       statics.T_QBE_TYPE
	ReturnTypeSource *ObjQbeType
	Linkage          Linkage
	Params           []Param
	Blocks           []*ObjBlock
}

func NewQbeFunctionBuilder(v QbeVisitor, name string, ret TypeRef) *ObjQbeFunction {
	return &ObjQbeFunction{Visitor: v, Name: name, ReturnType: requireABIType(ret, false, true), ReturnTypeSource: typeSource(ret)}
}
func (s *ObjQbeFunction) SetExported() *ObjQbeFunction { s.Linkage.Exported = true; return s }
func (s *ObjQbeFunction) SetSection(name string, flags ...string) *ObjQbeFunction {
	s.Linkage.setSection(name, flags)
	return s
}
func (s *ObjQbeFunction) AddParam(t TypeRef, name TemporaryRef) *ObjQbeFunction {
	p := Param{Type: requireABIType(t, true, false), TypeSource: typeSource(t), Name: referenceName(name, temporaryRole)}
	if _, ok := name.(string); !ok {
		p.Temporary = name
	}
	s.Params = append(s.Params, p)
	return s
}
func (s *ObjQbeFunction) AddEnvParam(name TemporaryRef) *ObjQbeFunction {
	return s.AddParam(statics.QBE_TYPE_ENV, name)
}
func (s *ObjQbeFunction) SetVariadic() *ObjQbeFunction {
	s.Params = append(s.Params, Param{Variadic: true})
	return s
}
func (s *ObjQbeFunction) AddBlock(b *ObjBlock) *ObjQbeFunction {
	s.Blocks = append(s.Blocks, b)
	return s
}
func (*ObjQbeFunction) definition()                  {}
func (s *ObjQbeFunction) Accept(v QbeVisitor) []byte { return visitorOrDefault(v).VisitFunction(s) }
func (s *ObjQbeFunction) Build() []byte              { return s.Accept(s.Visitor) }

// TypeMember describes one member of a struct or union alternative. Count 0
// means the repetition count is omitted (one member).
type TypeMember struct {
	Type       statics.T_QBE_TYPE
	TypeSource *ObjQbeType
	Count      uint64
}

// Member makes a member with an optional repetition count.
func Member(t TypeRef, count ...uint64) TypeMember {
	if len(count) > 1 {
		panic("golibqbe: at most one member count")
	}
	m := TypeMember{Type: requireMemberType(t), TypeSource: typeSource(t)}
	if len(count) == 1 {
		m.Count = count[0]
	}
	return m
}

// ObjQbeType represents a regular, union or opaque aggregate definition.
// Use one layout mode per definition, and set alignment for opaque types.
type ObjQbeType struct {
	Visitor      QbeVisitor
	Name         string
	Align        uint64
	Members      []TypeMember
	Alternatives [][]TypeMember
	OpaqueSize   *uint64
}

func NewQbeTypeBuilder(v QbeVisitor, name string) *ObjQbeType {
	return &ObjQbeType{Visitor: v, Name: name}
}
func (s *ObjQbeType) SetAlign(n uint64) *ObjQbeType { s.Align = n; return s }
func (s *ObjQbeType) AddMember(t TypeRef, count ...uint64) *ObjQbeType {
	if s.OpaqueSize != nil || len(s.Alternatives) != 0 {
		panic("golibqbe: cannot mix aggregate layouts")
	}
	s.Members = append(s.Members, Member(t, count...))
	return s
}
func (s *ObjQbeType) AddAlternative(members ...TypeMember) *ObjQbeType {
	if s.OpaqueSize != nil || len(s.Members) != 0 {
		panic("golibqbe: cannot mix aggregate layouts")
	}
	s.Alternatives = append(s.Alternatives, append([]TypeMember(nil), members...))
	return s
}
func (s *ObjQbeType) SetOpaque(size uint64) *ObjQbeType {
	if len(s.Alternatives) != 0 || len(s.Members) != 0 {
		panic("golibqbe: cannot mix aggregate layouts")
	}
	s.OpaqueSize = &size
	return s
}
func (*ObjQbeType) definition()                  {}
func (s *ObjQbeType) Accept(v QbeVisitor) []byte { return visitorOrDefault(v).VisitType(s) }
func (s *ObjQbeType) Build() []byte              { return s.Accept(s.Visitor) }

// DataItem is one static initializer: a constant, string, or symbol+offset.
// A string may contain arbitrary bytes; it does not include a trailing NUL.
type DataItem struct {
	Value  QbeElement
	String *string
	Offset *uint64
}

func DataValue(v QbeElement) DataItem { return DataItem{Value: reference(v, staticRole)} }
func DataString(text string) DataItem { return DataItem{String: &text} }
func DataSymbol(name GlobalRef, offset ...uint64) DataItem {
	if len(offset) > 1 {
		panic("golibqbe: at most one symbol offset")
	}
	item := DataItem{Value: reference(name, globalRole)}
	if len(offset) == 1 {
		item.Offset = &offset[0]
	}
	return item
}

// DataField groups one or more data items of the same extended type or a
// zero-filled region of ZeroSize bytes.
type DataField struct {
	Type     statics.T_QBE_TYPE
	Items    []DataItem
	ZeroSize uint64
}

// ObjQbeData defines a packed, static data object.
type ObjQbeData struct {
	Visitor QbeVisitor
	Name    string
	Linkage Linkage
	Align   uint64
	Fields  []DataField
}

func NewQbeDataBuilder(v QbeVisitor, name string) *ObjQbeData {
	return &ObjQbeData{Visitor: v, Name: name}
}
func (s *ObjQbeData) SetExported() *ObjQbeData { s.Linkage.Exported = true; return s }
func (s *ObjQbeData) SetThreaded() *ObjQbeData { s.Linkage.ThreadLocal = true; return s }
func (s *ObjQbeData) SetSection(name string, flags ...string) *ObjQbeData {
	s.Linkage.setSection(name, flags)
	return s
}
func (s *ObjQbeData) SetAlign(n uint64) *ObjQbeData { s.Align = n; return s }
func (s *ObjQbeData) AddField(t statics.T_QBE_TYPE, items ...DataItem) *ObjQbeData {
	s.Fields = append(s.Fields, DataField{Type: t, Items: append([]DataItem(nil), items...)})
	return s
}
func (s *ObjQbeData) AddValues(t statics.T_QBE_TYPE, values ...QbeElement) *ObjQbeData {
	items := make([]DataItem, len(values))
	for i, v := range values {
		items[i] = DataValue(v)
	}
	return s.AddField(t, items...)
}
func (s *ObjQbeData) AddString(text string) *ObjQbeData {
	return s.AddField(statics.QBE_TYPE_BYTE, DataString(text))
}
func (s *ObjQbeData) AddCString(text string) *ObjQbeData {
	return s.AddField(statics.QBE_TYPE_BYTE, DataString(text), DataValue(Const(0)))
}
func (s *ObjQbeData) AddZero(size uint64) *ObjQbeData {
	s.Fields = append(s.Fields, DataField{Type: statics.QBE_TYPE_ZERO, ZeroSize: size})
	return s
}
func (*ObjQbeData) definition()                  {}
func (s *ObjQbeData) Accept(v QbeVisitor) []byte { return visitorOrDefault(v).VisitData(s) }
func (s *ObjQbeData) Build() []byte              { return s.Accept(s.Visitor) }

// ParameterName returns the current temporary name of a non-variadic parameter.
func (p Param) ParameterName() string {
	return referenceName(p, temporaryRole)
}

// ABIType returns the current parameter type.
func (p Param) ABIType() statics.T_QBE_TYPE { return currentType(p.Type, p.TypeSource) }

// Accept renders a reference to this parameter as a temporary value.
func (p Param) Accept(v QbeVisitor) []byte { return Temp(p.ParameterName()).Accept(v) }

// ABIType returns the current function return type.
func (s *ObjQbeFunction) ABIType() statics.T_QBE_TYPE {
	return currentType(s.ReturnType, s.ReturnTypeSource)
}

// MemberType returns the current type of the member.
func (m TypeMember) MemberType() statics.T_QBE_TYPE { return currentType(m.Type, m.TypeSource) }
