package golibqbe

import (
	"strings"

	"github.com/Orphoros/GoLibQBE/statics"
)

// addResultInstr and addEffectInstr are the common implementation of the fluent
// instruction API. They append ordinary visitor-dispatched ObjQbeInstr nodes;
// no IL is rendered until Build or Accept is called.
func (s *ObjBlock) addResultInstr(op statics.T_QBE_INST, dest TemporaryRef, typ statics.T_QBE_TYPE, allowed string, args ...QbeElement) *ObjBlock {
	if len(typ) != 1 || !strings.Contains(allowed, string(typ)) {
		panic("golibqbe: invalid result type for " + string(op) + ": " + string(typ))
	}
	return s.AddInstr(NewQbeInstrBuilder(s.Visitor, op).Assign(dest, typ).AddArgs(args...))
}

func (s *ObjBlock) addEffectInstr(op statics.T_QBE_INST, args ...QbeElement) *ObjBlock {
	return s.AddInstr(NewQbeInstrBuilder(s.Visitor, op).AddArgs(args...))
}

// Each AddInstr method returns the same block for chaining. Destinations are
// temporary objects or names without a % sigil. A result type is explicit only when QBE
// permits more than one; fixed result types are supplied by the method.

// AddInstrAdd appends add; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrAdd(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_ADD, dest, typ, "wlsd", lhs, rhs)
}

// AddInstrAnd appends and; typ must be one of w, l.
func (s *ObjBlock) AddInstrAnd(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_AND, dest, typ, "wl", lhs, rhs)
}

// AddInstrDiv appends div; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrDiv(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_DIV, dest, typ, "wlsd", lhs, rhs)
}

// AddInstrMul appends mul; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrMul(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_MUL, dest, typ, "wlsd", lhs, rhs)
}

// AddInstrNeg appends neg; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrNeg(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_NEG, dest, typ, "wlsd", value)
}

// AddInstrOr appends or; typ must be one of w, l.
func (s *ObjBlock) AddInstrOr(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_OR, dest, typ, "wl", lhs, rhs)
}

// AddInstrRem appends rem; typ must be one of w, l.
func (s *ObjBlock) AddInstrRem(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_REM, dest, typ, "wl", lhs, rhs)
}

// AddInstrSar appends sar; typ must be one of w, l.
func (s *ObjBlock) AddInstrSar(dest TemporaryRef, typ statics.T_QBE_TYPE, value, shift QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_SAR, dest, typ, "wl", value, shift)
}

// AddInstrShl appends shl; typ must be one of w, l.
func (s *ObjBlock) AddInstrShl(dest TemporaryRef, typ statics.T_QBE_TYPE, value, shift QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_SHL, dest, typ, "wl", value, shift)
}

// AddInstrShr appends shr; typ must be one of w, l.
func (s *ObjBlock) AddInstrShr(dest TemporaryRef, typ statics.T_QBE_TYPE, value, shift QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_SHR, dest, typ, "wl", value, shift)
}

// AddInstrSub appends sub; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrSub(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_SUB, dest, typ, "wlsd", lhs, rhs)
}

// AddInstrUdiv appends udiv; typ must be one of w, l.
func (s *ObjBlock) AddInstrUdiv(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_UDIV, dest, typ, "wl", lhs, rhs)
}

// AddInstrUrem appends urem; typ must be one of w, l.
func (s *ObjBlock) AddInstrUrem(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_UREM, dest, typ, "wl", lhs, rhs)
}

// AddInstrXor appends xor; typ must be one of w, l.
func (s *ObjBlock) AddInstrXor(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_XOR, dest, typ, "wl", lhs, rhs)
}

// AddInstrAlloc16 appends alloc16 with a long result.
func (s *ObjBlock) AddInstrAlloc16(dest TemporaryRef, size QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_ALLOC16, dest, statics.QBE_TYPE_LONG, "l", size)
}

// AddInstrAlloc4 appends alloc4 with a long result.
func (s *ObjBlock) AddInstrAlloc4(dest TemporaryRef, size QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_ALLOC4, dest, statics.QBE_TYPE_LONG, "l", size)
}

// AddInstrAlloc8 appends alloc8 with a long result. Pass a reusable Temp
// object (or another TemporaryRef) as dest; size is a QBE value.
func (s *ObjBlock) AddInstrAlloc8(dest TemporaryRef, size QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_ALLOC8, dest, statics.QBE_TYPE_LONG, "l", size)
}

// AddInstrLoadd appends loadd with a double result.
func (s *ObjBlock) AddInstrLoadd(dest TemporaryRef, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADD, dest, statics.QBE_TYPE_DOUBLE, "d", address)
}

// AddInstrLoadl appends loadl with a long result.
func (s *ObjBlock) AddInstrLoadl(dest TemporaryRef, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADL, dest, statics.QBE_TYPE_LONG, "l", address)
}

// AddInstrLoads appends loads with a single result.
func (s *ObjBlock) AddInstrLoads(dest TemporaryRef, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADS, dest, statics.QBE_TYPE_SINGLE, "s", address)
}

// AddInstrLoadsb appends loadsb; typ must be one of w, l.
func (s *ObjBlock) AddInstrLoadsb(dest TemporaryRef, typ statics.T_QBE_TYPE, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADSB, dest, typ, "wl", address)
}

// AddInstrLoadsh appends loadsh; typ must be one of w, l.
func (s *ObjBlock) AddInstrLoadsh(dest TemporaryRef, typ statics.T_QBE_TYPE, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADSH, dest, typ, "wl", address)
}

// AddInstrLoadsw appends loadsw; typ must be one of w, l.
func (s *ObjBlock) AddInstrLoadsw(dest TemporaryRef, typ statics.T_QBE_TYPE, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADSW, dest, typ, "wl", address)
}

// AddInstrLoadub appends loadub; typ must be one of w, l.
func (s *ObjBlock) AddInstrLoadub(dest TemporaryRef, typ statics.T_QBE_TYPE, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADUB, dest, typ, "wl", address)
}

// AddInstrLoaduh appends loaduh; typ must be one of w, l.
func (s *ObjBlock) AddInstrLoaduh(dest TemporaryRef, typ statics.T_QBE_TYPE, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADUH, dest, typ, "wl", address)
}

// AddInstrLoaduw appends loaduw; typ must be one of w, l.
func (s *ObjBlock) AddInstrLoaduw(dest TemporaryRef, typ statics.T_QBE_TYPE, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADUW, dest, typ, "wl", address)
}

// AddInstrLoadw appends loadw with a word result.
func (s *ObjBlock) AddInstrLoadw(dest TemporaryRef, address QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_LOADW, dest, statics.QBE_TYPE_WORD, "w", address)
}

// AddInstrStoreb appends storeb.
func (s *ObjBlock) AddInstrStoreb(value, address QbeElement) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_STOREB, value, address)
}

// AddInstrStored appends stored.
func (s *ObjBlock) AddInstrStored(value, address QbeElement) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_STORED, value, address)
}

// AddInstrStoreh appends storeh.
func (s *ObjBlock) AddInstrStoreh(value, address QbeElement) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_STOREH, value, address)
}

// AddInstrStorel appends storel.
func (s *ObjBlock) AddInstrStorel(value, address QbeElement) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_STOREL, value, address)
}

// AddInstrStores appends stores.
func (s *ObjBlock) AddInstrStores(value, address QbeElement) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_STORES, value, address)
}

// AddInstrStorew appends storew.
func (s *ObjBlock) AddInstrStorew(value, address QbeElement) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_STOREW, value, address)
}

// AddInstrCeqd appends ceqd; typ must be one of w, l.
func (s *ObjBlock) AddInstrCeqd(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CEQD, dest, typ, "wl", lhs, rhs)
}

// AddInstrCeql appends ceql; typ must be one of w, l.
func (s *ObjBlock) AddInstrCeql(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CEQL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCeqs appends ceqs; typ must be one of w, l.
func (s *ObjBlock) AddInstrCeqs(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CEQS, dest, typ, "wl", lhs, rhs)
}

// AddInstrCeqw appends ceqw; typ must be one of w, l.
func (s *ObjBlock) AddInstrCeqw(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CEQW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCged appends cged; typ must be one of w, l.
func (s *ObjBlock) AddInstrCged(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CGED, dest, typ, "wl", lhs, rhs)
}

// AddInstrCges appends cges; typ must be one of w, l.
func (s *ObjBlock) AddInstrCges(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CGES, dest, typ, "wl", lhs, rhs)
}

// AddInstrCgtd appends cgtd; typ must be one of w, l.
func (s *ObjBlock) AddInstrCgtd(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CGTD, dest, typ, "wl", lhs, rhs)
}

// AddInstrCgts appends cgts; typ must be one of w, l.
func (s *ObjBlock) AddInstrCgts(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CGTS, dest, typ, "wl", lhs, rhs)
}

// AddInstrCled appends cled; typ must be one of w, l.
func (s *ObjBlock) AddInstrCled(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CLED, dest, typ, "wl", lhs, rhs)
}

// AddInstrCles appends cles; typ must be one of w, l.
func (s *ObjBlock) AddInstrCles(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CLES, dest, typ, "wl", lhs, rhs)
}

// AddInstrCltd appends cltd; typ must be one of w, l.
func (s *ObjBlock) AddInstrCltd(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CLTD, dest, typ, "wl", lhs, rhs)
}

// AddInstrClts appends clts; typ must be one of w, l.
func (s *ObjBlock) AddInstrClts(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CLTS, dest, typ, "wl", lhs, rhs)
}

// AddInstrCned appends cned; typ must be one of w, l.
func (s *ObjBlock) AddInstrCned(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CNED, dest, typ, "wl", lhs, rhs)
}

// AddInstrCnel appends cnel; typ must be one of w, l.
func (s *ObjBlock) AddInstrCnel(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CNEL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCnes appends cnes; typ must be one of w, l.
func (s *ObjBlock) AddInstrCnes(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CNES, dest, typ, "wl", lhs, rhs)
}

// AddInstrCnew appends cnew; typ must be one of w, l.
func (s *ObjBlock) AddInstrCnew(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CNEW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCod appends cod; typ must be one of w, l.
func (s *ObjBlock) AddInstrCod(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_COD, dest, typ, "wl", lhs, rhs)
}

// AddInstrCos appends cos; typ must be one of w, l.
func (s *ObjBlock) AddInstrCos(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_COS, dest, typ, "wl", lhs, rhs)
}

// AddInstrCsgel appends csgel; typ must be one of w, l.
func (s *ObjBlock) AddInstrCsgel(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSGEL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCsgew appends csgew; typ must be one of w, l.
func (s *ObjBlock) AddInstrCsgew(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSGEW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCsgtl appends csgtl; typ must be one of w, l.
func (s *ObjBlock) AddInstrCsgtl(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSGTL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCsgtw appends csgtw; typ must be one of w, l.
func (s *ObjBlock) AddInstrCsgtw(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSGTW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCslel appends cslel; typ must be one of w, l.
func (s *ObjBlock) AddInstrCslel(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSLEL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCslew appends cslew; typ must be one of w, l.
func (s *ObjBlock) AddInstrCslew(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSLEW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCsltl appends csltl; typ must be one of w, l.
func (s *ObjBlock) AddInstrCsltl(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSLTL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCsltw appends csltw; typ must be one of w, l.
func (s *ObjBlock) AddInstrCsltw(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CSLTW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCugel appends cugel; typ must be one of w, l.
func (s *ObjBlock) AddInstrCugel(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CUGEL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCugew appends cugew; typ must be one of w, l.
func (s *ObjBlock) AddInstrCugew(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CUGEW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCugtl appends cugtl; typ must be one of w, l.
func (s *ObjBlock) AddInstrCugtl(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CUGTL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCugtw appends cugtw; typ must be one of w, l.
func (s *ObjBlock) AddInstrCugtw(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CUGTW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCulel appends culel; typ must be one of w, l.
func (s *ObjBlock) AddInstrCulel(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CULEL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCulew appends culew; typ must be one of w, l.
func (s *ObjBlock) AddInstrCulew(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CULEW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCultl appends cultl; typ must be one of w, l.
func (s *ObjBlock) AddInstrCultl(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CULTL, dest, typ, "wl", lhs, rhs)
}

// AddInstrCultw appends cultw; typ must be one of w, l.
func (s *ObjBlock) AddInstrCultw(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CULTW, dest, typ, "wl", lhs, rhs)
}

// AddInstrCuod appends cuod; typ must be one of w, l.
func (s *ObjBlock) AddInstrCuod(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CUOD, dest, typ, "wl", lhs, rhs)
}

// AddInstrCuos appends cuos; typ must be one of w, l.
func (s *ObjBlock) AddInstrCuos(dest TemporaryRef, typ statics.T_QBE_TYPE, lhs, rhs QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CUOS, dest, typ, "wl", lhs, rhs)
}

// AddInstrDtosi appends dtosi; typ must be one of w, l.
func (s *ObjBlock) AddInstrDtosi(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_DTOSI, dest, typ, "wl", value)
}

// AddInstrDtoui appends dtoui; typ must be one of w, l.
func (s *ObjBlock) AddInstrDtoui(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_DTOUI, dest, typ, "wl", value)
}

// AddInstrExts appends exts with a double result.
func (s *ObjBlock) AddInstrExts(dest TemporaryRef, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_EXTS, dest, statics.QBE_TYPE_DOUBLE, "d", value)
}

// AddInstrExtsb appends extsb; typ must be one of w, l.
func (s *ObjBlock) AddInstrExtsb(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_EXTSB, dest, typ, "wl", value)
}

// AddInstrExtsh appends extsh; typ must be one of w, l.
func (s *ObjBlock) AddInstrExtsh(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_EXTSH, dest, typ, "wl", value)
}

// AddInstrExtsw appends extsw with a long result.
func (s *ObjBlock) AddInstrExtsw(dest TemporaryRef, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_EXTSW, dest, statics.QBE_TYPE_LONG, "l", value)
}

// AddInstrExtub appends extub; typ must be one of w, l.
func (s *ObjBlock) AddInstrExtub(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_EXTUB, dest, typ, "wl", value)
}

// AddInstrExtuh appends extuh; typ must be one of w, l.
func (s *ObjBlock) AddInstrExtuh(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_EXTUH, dest, typ, "wl", value)
}

// AddInstrExtuw appends extuw with a long result.
func (s *ObjBlock) AddInstrExtuw(dest TemporaryRef, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_EXTUW, dest, statics.QBE_TYPE_LONG, "l", value)
}

// AddInstrSltof appends sltof; typ must be one of s, d.
func (s *ObjBlock) AddInstrSltof(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_SLTOF, dest, typ, "sd", value)
}

// AddInstrUltof appends ultof; typ must be one of s, d.
func (s *ObjBlock) AddInstrUltof(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_ULTOF, dest, typ, "sd", value)
}

// AddInstrStosi appends stosi; typ must be one of w, l.
func (s *ObjBlock) AddInstrStosi(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_STOSI, dest, typ, "wl", value)
}

// AddInstrStoui appends stoui; typ must be one of w, l.
func (s *ObjBlock) AddInstrStoui(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_STOUI, dest, typ, "wl", value)
}

// AddInstrSwtof appends swtof; typ must be one of s, d.
func (s *ObjBlock) AddInstrSwtof(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_SWTOF, dest, typ, "sd", value)
}

// AddInstrUwtof appends uwtof; typ must be one of s, d.
func (s *ObjBlock) AddInstrUwtof(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_UWTOF, dest, typ, "sd", value)
}

// AddInstrTruncd appends truncd with a single result.
func (s *ObjBlock) AddInstrTruncd(dest TemporaryRef, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_TRUNCD, dest, statics.QBE_TYPE_SINGLE, "s", value)
}

// AddInstrCast appends cast; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrCast(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_CAST, dest, typ, "wlsd", value)
}

// AddInstrCopy appends copy; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrCopy(dest TemporaryRef, typ statics.T_QBE_TYPE, value QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_COPY, dest, typ, "wlsd", value)
}

// AddInstrVastart appends vastart.
func (s *ObjBlock) AddInstrVastart(list QbeElement) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_VASTART, list)
}

// AddInstrVaarg appends vaarg; typ must be one of w, l, s, d.
func (s *ObjBlock) AddInstrVaarg(dest TemporaryRef, typ statics.T_QBE_TYPE, list QbeElement) *ObjBlock {
	return s.addResultInstr(statics.QBE_INST_VAARG, dest, typ, "wlsd", list)
}

// AddInstrBlit copies byteCount bytes from src to dst. The byte count is a
// nonnegative numeric constant, not an SSA operand. QBE checks memory semantics.
func (s *ObjBlock) AddInstrBlit(src, dst QbeElement, byteCount uint32) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_BLIT, src, dst, Const(byteCount))
}

// Arg constructs a typed ABI call argument (including aggregate and subword types).
func Arg(typ TypeRef, value QbeElement) CallArg {
	return CallArg{Type: requireABIType(typ, true, false), TypeSource: typeSource(typ), Value: operand(value)}
}

// EnvArg constructs a call's optional first environment argument.
func EnvArg(value QbeElement) CallArg { return Arg(statics.QBE_TYPE_ENV, value) }

// VariadicMarker separates the fixed arguments from the variadic ones.
func VariadicMarker() CallArg { return CallArg{Variadic: true} }

// AddInstrCall calls a function object, global symbol or function pointer
// with an ABI-typed result and ordered ABI arguments. Use AddInstrCallVoid only for a void function.
func (s *ObjBlock) AddInstrCall(callee CalleeRef, dest TemporaryRef, typ TypeRef, args ...CallArg) *ObjBlock {
	return s.AddInstrCallIndirect(callee, dest, typ, args...)
}

// AddInstrCallIndirect is an alias for the object-aware AddInstrCall API.
// A non-void function needs a result temporary even if the result is unused.
func (s *ObjBlock) AddInstrCallIndirect(callee CalleeRef, dest TemporaryRef, typ TypeRef, args ...CallArg) *ObjBlock {
	if !isCallABIType(resolveType(typ)) {
		panic("golibqbe: non-void call requires a result temporary and ABI type")
	}
	i := NewQbeCallBuilder(s.Visitor, callee).Assign(dest, typ)
	i.CallArgs = checkedCallArgs(args)
	return s.AddInstr(i)
}

// AddInstrCallVoid calls a function object, symbol or pointer with no result.
func (s *ObjBlock) AddInstrCallVoid(callee CalleeRef, args ...CallArg) *ObjBlock {
	return s.AddInstrCallIndirectVoid(callee, args...)
}

// AddInstrCallIndirectVoid is an alias for the object-aware void call API.
func (s *ObjBlock) AddInstrCallIndirectVoid(callee CalleeRef, args ...CallArg) *ObjBlock {
	i := NewQbeCallBuilder(s.Visitor, callee)
	i.CallArgs = checkedCallArgs(args)
	return s.AddInstr(i)
}

func isCallABIType(typ statics.T_QBE_TYPE) bool {
	switch typ {
	case statics.QBE_TYPE_WORD, statics.QBE_TYPE_LONG, statics.QBE_TYPE_SINGLE, statics.QBE_TYPE_DOUBLE,
		statics.QBE_TYPE_SIGNED_BYTE, statics.QBE_TYPE_UNSIGNED_BYTE, statics.QBE_TYPE_SIGNED_HALF, statics.QBE_TYPE_UNSIGNED_HALF:
		return true
	}
	return len(typ) > 1 && strings.HasPrefix(string(typ), ":")
}

// Incoming constructs one predecessor/value pair for a phi instruction.
func Incoming(label BlockRef, value QbeElement) PhiIncoming {
	name := referenceName(label, blockRole)
	return PhiIncoming{Label: name, Predecessor: reference(label, blockRole), Value: operand(value)}
}

// AddInstrPhi appends a phi instruction with at least one incoming pair.
// It must precede regular instructions in its block.
func (s *ObjBlock) AddInstrPhi(dest TemporaryRef, typ statics.T_QBE_TYPE, incoming ...PhiIncoming) *ObjBlock {
	if len(typ) != 1 || !strings.Contains("wlsd", string(typ)) {
		panic("golibqbe: phi requires a result temporary and base type")
	}
	if len(incoming) == 0 {
		panic("golibqbe: phi requires at least one incoming pair")
	}
	i := NewQbePhiBuilder(s.Visitor, dest, typ)
	i.Incoming = checkedIncoming(incoming)
	return s.AddInstr(i)
}

// AddInstrJmp terminates the block with an unconditional jump.
func (s *ObjBlock) AddInstrJmp(label BlockRef) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_JMP, reference(label, blockRole))
}

// AddInstrJnz branches to yes if cond is nonzero, or no otherwise.
func (s *ObjBlock) AddInstrJnz(cond QbeElement, yes, no BlockRef) *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_JNZ, cond, reference(yes, blockRole), reference(no, blockRole))
}

// AddInstrRet returns zero values (void) or one value from the function.
func (s *ObjBlock) AddInstrRet(values ...QbeElement) *ObjBlock {
	if len(values) > 1 {
		panic("golibqbe: ret accepts at most one value")
	}
	return s.addEffectInstr(statics.QBE_INST_RET, values...)
}

// AddInstrHlt terminates execution with a target-dependent error.
func (s *ObjBlock) AddInstrHlt() *ObjBlock {
	return s.addEffectInstr(statics.QBE_INST_HLT)
}
