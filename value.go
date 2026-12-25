package golibqbe

import (
	"reflect"

	"github.com/Orphoros/GoLibQBE/statics"
)

// ObjQbeValue represents an integer or floating constant, global symbol,
// temporary or block label. Names are provided without a sigil.
type ObjQbeValue struct {
	Visitor  QbeVisitor
	Extty    *statics.T_QBE_TYPE // constant's Go-derived type; integers emit without a prefix
	Ident    *string
	Sigil    statics.T_QBE_SIGIL
	Threaded bool
	Extern   bool
	Constant interface{}
}

func NewQbeValueBuilder(v QbeVisitor) *ObjQbeValue { return &ObjQbeValue{Visitor: v} }

// NewQbeValueBuilder2 preserves the original constructor.
func NewQbeValueBuilder2(v QbeVisitor) *ObjQbeValue { return NewQbeValueBuilder(v) }
func (s *ObjQbeValue) setSymbol(name string, sigil statics.T_QBE_SIGIL) *ObjQbeValue {
	s.Ident = &name
	s.Sigil = sigil
	s.Constant = nil
	s.Extty = nil
	if sigil != statics.QBE_SIGIL_GLOBAL_VAR {
		s.Threaded = false
		s.Extern = false
	}
	return s
}

// SetIdent retains the original meaning: a global symbol.
func (s *ObjQbeValue) SetIdent(name string) *ObjQbeValue { return s.SetGlobal(name) }
func (s *ObjQbeValue) SetGlobal(name string) *ObjQbeValue {
	return s.setSymbol(name, statics.QBE_SIGIL_GLOBAL_VAR)
}
func (s *ObjQbeValue) SetTemporary(name string) *ObjQbeValue {
	return s.setSymbol(name, statics.QBE_SIGIL_FUNC_LABEL)
}
func (s *ObjQbeValue) SetLabel(name string) *ObjQbeValue {
	return s.setSymbol(name, statics.QBE_SIGIL_BLOCK_LABEL)
}
func (s *ObjQbeValue) SetThreaded() *ObjQbeValue { s.Threaded = true; return s }
func (s *ObjQbeValue) SetExtern() *ObjQbeValue   { s.Extern = true; return s }

// SetConstant accepts all Go signed/unsigned integer and float types (including
// named types). Unsupported values panic rather than emitting malformed IL.
func (s *ObjQbeValue) SetConstant(c interface{}) *ObjQbeValue {
	var t statics.T_QBE_TYPE
	switch reflect.ValueOf(c).Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32:
		t = statics.QBE_TYPE_WORD
	case reflect.Int64, reflect.Uint64, reflect.Uintptr:
		t = statics.QBE_TYPE_LONG
	case reflect.Float32:
		t = statics.QBE_TYPE_SINGLE
	case reflect.Float64:
		t = statics.QBE_TYPE_DOUBLE
	default:
		panic("golibqbe: constant must be an integer or floating-point value")
	}
	s.Ident = nil
	s.Sigil = ""
	s.Threaded = false
	s.Extern = false
	s.Constant = c
	s.Extty = &t
	return s
}
func (s *ObjQbeValue) Accept(v QbeVisitor) []byte { return visitorOrDefault(v).VisitValue(s) }
func (s *ObjQbeValue) Build() []byte              { return s.Accept(s.Visitor) }

// Shortcuts for operands. They use the visitor passed down from the parent.
func Const(c interface{}) *ObjQbeValue { return NewQbeValueBuilder(nil).SetConstant(c) }
func Temp(name string) *ObjQbeValue    { return NewQbeValueBuilder(nil).SetTemporary(name) }
func Global(name string) *ObjQbeValue  { return NewQbeValueBuilder(nil).SetGlobal(name) }
func Label(name string) *ObjQbeValue   { return NewQbeValueBuilder(nil).SetLabel(name) }
