// Package golibqbe builds textual QBE IL with fluent builders and visitors.
// It does not invoke QBE or perform its SSA construction or type checking.
package golibqbe

// QbeElement is a node that can dispatch itself to a visitor.
type QbeElement interface{ Accept(QbeVisitor) []byte }

// QbeVisitor defines the public double-dispatch interface. Implementations can
// embed VisQbeSsaGen and override only the node types they are interested in.
// Child traversal is the responsibility of each Visit method.
type QbeVisitor interface {
	VisitModule(*ObjQbeModule) []byte
	VisitType(*ObjQbeType) []byte
	VisitData(*ObjQbeData) []byte
	VisitFunction(*ObjQbeFunction) []byte
	VisitBlock(*ObjBlock) []byte
	VisitInstr(*ObjQbeInstr) []byte
	VisitValue(*ObjQbeValue) []byte
	VisitComment(*ObjQbeComment) []byte
	// See VisQbeSsaGen.Delegate for traversal through an embedded visitor.
}

// IQbeModBuilder is implemented by all buildable nodes.
type IQbeModBuilder interface{ Build() []byte }

// IQbedefinition is a module-level type, data, function or comment.
type IQbedefinition interface {
	QbeElement
	definition()
}

// QbeDefinition is the preferred spelling of IQbedefinition.
type QbeDefinition = IQbedefinition

func visitorOrDefault(v QbeVisitor) QbeVisitor {
	if v == nil {
		return &VisQbeSsaGen{}
	}
	return v
}

// ObjQbeModule holds definitions in insertion order. Define aggregate types
// before any definition that references them.
type ObjQbeModule struct {
	Visitor     QbeVisitor
	Definitions []QbeDefinition
}

func NewQbeModuleBuilder(v QbeVisitor) *ObjQbeModule { return &ObjQbeModule{Visitor: v} }
func (s *ObjQbeModule) AddDefinition(d QbeDefinition) *ObjQbeModule {
	s.Definitions = append(s.Definitions, d)
	return s
}
func (s *ObjQbeModule) AddType(d *ObjQbeType) *ObjQbeModule         { return s.AddDefinition(d) }
func (s *ObjQbeModule) AddData(d *ObjQbeData) *ObjQbeModule         { return s.AddDefinition(d) }
func (s *ObjQbeModule) AddFunction(d *ObjQbeFunction) *ObjQbeModule { return s.AddDefinition(d) }
func (s *ObjQbeModule) AddComment(text string) *ObjQbeModule {
	return s.AddDefinition(NewQbeComment(s.Visitor, text))
}
func (s *ObjQbeModule) Accept(v QbeVisitor) []byte { return visitorOrDefault(v).VisitModule(s) }
func (s *ObjQbeModule) Build() []byte              { return s.Accept(s.Visitor) }

// ObjBlock stores instructions (including phi nodes and terminators) in order.
// Use explicit jumps or QBE's implicit fallthrough to the following block.
type ObjBlock struct {
	Visitor QbeVisitor
	Label   string
	Instrs  []QbeElement
}

func NewQbeBlockBuilder(v QbeVisitor, label string) *ObjBlock {
	return &ObjBlock{Visitor: v, Label: label}
}
func (s *ObjBlock) AddInstr(instr QbeElement) *ObjBlock { s.Instrs = append(s.Instrs, instr); return s }
func (s *ObjBlock) AddComment(text string) *ObjBlock {
	return s.AddInstr(NewQbeComment(s.Visitor, text))
}
func (s *ObjBlock) Jump(label BlockRef) *ObjBlock {
	return s.AddInstrJmp(label)
}
func (s *ObjBlock) Branch(cond QbeElement, yes, no BlockRef) *ObjBlock {
	return s.AddInstrJnz(cond, yes, no)
}

// Return accepts zero values for a void function or one otherwise.
func (s *ObjBlock) Return(values ...QbeElement) *ObjBlock {
	return s.AddInstrRet(values...)
}
func (s *ObjBlock) Halt() *ObjBlock {
	return s.AddInstrHlt()
}
func (s *ObjBlock) Accept(v QbeVisitor) []byte { return visitorOrDefault(v).VisitBlock(s) }
func (s *ObjBlock) Build() []byte              { return s.Accept(s.Visitor) }

// ObjQbeComment represents one or more lines of comments.
type ObjQbeComment struct {
	Visitor QbeVisitor
	Text    string
}

func NewQbeComment(v QbeVisitor, text string) *ObjQbeComment { return &ObjQbeComment{v, text} }
func (*ObjQbeComment) definition()                           {}
func (s *ObjQbeComment) Accept(v QbeVisitor) []byte          { return visitorOrDefault(v).VisitComment(s) }
func (s *ObjQbeComment) Build() []byte                       { return s.Accept(s.Visitor) }
