package golibqbe

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/Orphoros/GoLibQBE/statics"
)

// VisQbeSsaGen serializes the object tree into QBE IL. It is stateless and
// does not perform SSA conversion. If embedding it in a custom visitor, set
// Delegate to the outer visitor so recursive visits dispatch to overrides.
type VisQbeSsaGen struct{ Delegate QbeVisitor }

var _ QbeVisitor = (*VisQbeSsaGen)(nil)

func (v *VisQbeSsaGen) child() QbeVisitor {
	if v.Delegate != nil {
		return v.Delegate
	}
	return v
}

func (v *VisQbeSsaGen) render(e QbeElement) string { return string(e.Accept(v.child())) }

func (v *VisQbeSsaGen) VisitModule(s *ObjQbeModule) []byte {
	var b strings.Builder
	for i, d := range s.Definitions {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(strings.TrimRight(v.render(d), "\n"))
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

func (v *VisQbeSsaGen) VisitBlock(s *ObjBlock) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "@%s\n", s.Label)
	for _, i := range s.Instrs {
		for _, line := range strings.Split(strings.TrimRight(v.render(i), "\n"), "\n") {
			fmt.Fprintf(&b, "    %s\n", line)
		}
	}
	return []byte(b.String())
}

func (v *VisQbeSsaGen) VisitComment(s *ObjQbeComment) []byte {
	return []byte("# " + strings.ReplaceAll(strings.ReplaceAll(s.Text, "\r\n", "\n"), "\n", "\n# "))
}

func (v *VisQbeSsaGen) VisitValue(s *ObjQbeValue) []byte {
	if s.Ident != nil {
		var b strings.Builder
		if s.Extern {
			b.WriteString("extern ")
		}
		if s.Threaded {
			b.WriteString("thread ")
		}
		sigil := s.Sigil
		if sigil == "" {
			sigil = statics.QBE_SIGIL_GLOBAL_VAR
		}
		b.WriteString(string(sigil))
		b.WriteString(*s.Ident)
		return []byte(b.String())
	}
	c := reflect.ValueOf(s.Constant)
	switch c.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return []byte(strconv.FormatInt(c.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return []byte(strconv.FormatUint(c.Uint(), 10))
	case reflect.Float32:
		f := float32(c.Float())
		if math.IsNaN(float64(f)) || math.IsInf(float64(f), 0) {
			return []byte(strconv.FormatUint(uint64(math.Float32bits(f)), 10))
		}
		return []byte("s_" + strconv.FormatFloat(float64(f), 'g', -1, 32))
	case reflect.Float64:
		f := c.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return []byte(strconv.FormatUint(math.Float64bits(f), 10))
		}
		return []byte("d_" + strconv.FormatFloat(f, 'g', -1, 64))
	default:
		panic("golibqbe: empty or unsupported value")
	}
}

func (v *VisQbeSsaGen) VisitInstr(s *ObjQbeInstr) []byte {
	var b strings.Builder
	if s.Ident != nil {
		fmt.Fprintf(&b, "%%%s =%s ", s.DestinationName(), s.ResultType())
	}
	b.WriteString(string(s.Inst))
	switch s.Inst {
	case statics.QBE_INST_CALL:
		if len(s.Args) != 1 {
			panic("golibqbe: call needs exactly one callee; use AddCallArg for typed arguments")
		}
		fmt.Fprintf(&b, " %s(", v.render(reference(s.Args[0], calleeRole)))
		for i, a := range s.CallArgs {
			if i > 0 {
				b.WriteString(", ")
			}
			if a.Variadic {
				b.WriteString("...")
			} else {
				fmt.Fprintf(&b, "%s %s", a.ABIType(), v.render(operand(a.Value)))
			}
		}
		b.WriteByte(')')
	case statics.QBE_INST_PHI:
		if len(s.Args) != 0 {
			panic("golibqbe: use AddIncoming for phi operands")
		}
		for i, a := range s.Incoming {
			if i == 0 {
				b.WriteByte(' ')
			} else {
				b.WriteString(", ")
			}
			fmt.Fprintf(&b, "@%s %s", a.PredecessorName(), v.render(operand(a.Value)))
		}
	default:
		for i, a := range s.Args {
			if i == 0 {
				b.WriteByte(' ')
			} else {
				b.WriteString(", ")
			}
			b.WriteString(v.render(reference(a, instructionArgRole(s.Inst, i))))
		}
	}
	return []byte(b.String())
}

// quote emits an assembler-compatible string (three-digit octal for bytes
// outside printable ASCII, and conventional escapes for quote/backslash).
func quote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if c < 32 || c > 126 {
				fmt.Fprintf(&b, `\%03o`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

func linkage(b *strings.Builder, l Linkage) {
	if l.Exported {
		b.WriteString("export ")
	}
	if l.ThreadLocal {
		b.WriteString("thread ")
	}
	if l.Section != nil {
		fmt.Fprintf(b, "section %s ", quote(*l.Section))
		if l.SectionFlags != nil {
			fmt.Fprintf(b, "%s ", quote(*l.SectionFlags))
		}
	}
}

func (v *VisQbeSsaGen) VisitFunction(s *ObjQbeFunction) []byte {
	var b strings.Builder
	linkage(&b, s.Linkage)
	b.WriteString("function ")
	if s.ABIType() != "" {
		fmt.Fprintf(&b, "%s ", s.ABIType())
	}
	fmt.Fprintf(&b, "$%s(", s.Name)
	for i, p := range s.Params {
		if i > 0 {
			b.WriteString(", ")
		}
		if p.Variadic {
			b.WriteString("...")
		} else {
			fmt.Fprintf(&b, "%s %%%s", p.ABIType(), p.ParameterName())
		}
	}
	b.WriteString(") {\n")
	for _, block := range s.Blocks {
		b.WriteString(strings.TrimRight(v.render(block), "\n"))
		b.WriteByte('\n')
	}
	b.WriteString("}\n")
	return []byte(b.String())
}

func alignment(b *strings.Builder, n uint64) {
	if n != 0 {
		fmt.Fprintf(b, "align %d ", n)
	}
}

func members(b *strings.Builder, m []TypeMember) {
	b.WriteString("{ ")
	for i, a := range m {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(string(a.MemberType()))
		if a.Count != 0 {
			fmt.Fprintf(b, " %d", a.Count)
		}
	}
	b.WriteString(" }")
}

func (v *VisQbeSsaGen) VisitType(s *ObjQbeType) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "type :%s = ", s.Name)
	alignment(&b, s.Align)
	if s.OpaqueSize != nil {
		if s.Align == 0 {
			panic("golibqbe: opaque type requires alignment")
		}
		fmt.Fprintf(&b, "{ %d }", *s.OpaqueSize)
	} else if len(s.Alternatives) > 0 {
		b.WriteString("{ ")
		for i, m := range s.Alternatives {
			if i > 0 {
				b.WriteByte(' ')
			}
			members(&b, m)
		}
		b.WriteString(" }")
	} else {
		members(&b, s.Members)
	}
	b.WriteByte('\n')
	return []byte(b.String())
}

func (v *VisQbeSsaGen) VisitData(s *ObjQbeData) []byte {
	var b strings.Builder
	linkage(&b, s.Linkage)
	fmt.Fprintf(&b, "data $%s = ", s.Name)
	alignment(&b, s.Align)
	b.WriteString("{ ")
	for i, f := range s.Fields {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(string(f.Type))
		if f.Type == statics.QBE_TYPE_ZERO {
			fmt.Fprintf(&b, " %d", f.ZeroSize)
			continue
		}
		for _, a := range f.Items {
			b.WriteByte(' ')
			if a.String != nil {
				b.WriteString(quote(*a.String))
			} else {
				role := staticRole
				if a.Offset != nil {
					role = globalRole
				}
				b.WriteString(v.render(reference(a.Value, role)))
				if a.Offset != nil {
					fmt.Fprintf(&b, " + %d", *a.Offset)
				}
			}
		}
	}
	b.WriteString(" }\n")
	return []byte(b.String())
}
