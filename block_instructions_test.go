package golibqbe_test

import (
	"os"
	"regexp"
	"testing"

	q "github.com/Orphoros/GoLibQBE"
	s "github.com/Orphoros/GoLibQBE/statics"
)

// TestFluentInstructionIndex checks every public mnemonic and all allowed
// regular result types. This tests serialization, not operand type checking.
func TestFluentInstructionIndex(t *testing.T) {
	cases := []struct {
		op   string
		add  func(*q.ObjBlock) *q.ObjBlock
		want string
	}{
		{"add", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrAdd(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w add %a, %b"},
		{"add", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrAdd(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l add %a, %b"},
		{"add", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrAdd(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a"), q.Temp("b"))
		}, "%r =s add %a, %b"},
		{"add", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrAdd(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a"), q.Temp("b"))
		}, "%r =d add %a, %b"},
		{"and", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrAnd(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w and %a, %b"},
		{"and", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrAnd(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l and %a, %b"},
		{"div", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrDiv(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w div %a, %b"},
		{"div", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrDiv(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l div %a, %b"},
		{"div", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrDiv(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a"), q.Temp("b"))
		}, "%r =s div %a, %b"},
		{"div", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrDiv(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a"), q.Temp("b"))
		}, "%r =d div %a, %b"},
		{"mul", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrMul(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w mul %a, %b"},
		{"mul", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrMul(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l mul %a, %b"},
		{"mul", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrMul(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a"), q.Temp("b"))
		}, "%r =s mul %a, %b"},
		{"mul", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrMul(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a"), q.Temp("b"))
		}, "%r =d mul %a, %b"},
		{"neg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrNeg(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w neg %a"},
		{"neg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrNeg(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l neg %a"},
		{"neg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrNeg(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s neg %a"},
		{"neg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrNeg(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d neg %a"},
		{"or", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrOr(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w or %a, %b"},
		{"or", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrOr(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l or %a, %b"},
		{"rem", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrRem(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w rem %a, %b"},
		{"rem", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrRem(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l rem %a, %b"},
		{"sar", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrSar(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w sar %a, %b"},
		{"sar", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrSar(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l sar %a, %b"},
		{"shl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrShl(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w shl %a, %b"},
		{"shl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrShl(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l shl %a, %b"},
		{"shr", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrShr(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w shr %a, %b"},
		{"shr", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrShr(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l shr %a, %b"},
		{"sub", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrSub(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w sub %a, %b"},
		{"sub", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrSub(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l sub %a, %b"},
		{"sub", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrSub(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a"), q.Temp("b"))
		}, "%r =s sub %a, %b"},
		{"sub", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrSub(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a"), q.Temp("b"))
		}, "%r =d sub %a, %b"},
		{"udiv", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrUdiv(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w udiv %a, %b"},
		{"udiv", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrUdiv(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l udiv %a, %b"},
		{"urem", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrUrem(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w urem %a, %b"},
		{"urem", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrUrem(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l urem %a, %b"},
		{"xor", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrXor(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w xor %a, %b"},
		{"xor", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrXor(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l xor %a, %b"},
		{"alloc16", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrAlloc16(q.Temp("r"), q.Temp("a")) }, "%r =l alloc16 %a"},
		{"alloc4", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrAlloc4(q.Temp("r"), q.Temp("a")) }, "%r =l alloc4 %a"},
		{"alloc8", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrAlloc8(q.Temp("r"), q.Temp("a")) }, "%r =l alloc8 %a"},
		{"loadd", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadd(q.Temp("r"), q.Temp("a")) }, "%r =d loadd %a"},
		{"loadl", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadl(q.Temp("r"), q.Temp("a")) }, "%r =l loadl %a"},
		{"loads", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoads(q.Temp("r"), q.Temp("a")) }, "%r =s loads %a"},
		{"loadsb", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadsb(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w loadsb %a"},
		{"loadsb", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadsb(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l loadsb %a"},
		{"loadsh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadsh(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w loadsh %a"},
		{"loadsh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadsh(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l loadsh %a"},
		{"loadsw", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadsw(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w loadsw %a"},
		{"loadsw", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadsw(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l loadsw %a"},
		{"loadub", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadub(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w loadub %a"},
		{"loadub", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadub(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l loadub %a"},
		{"loaduh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoaduh(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w loaduh %a"},
		{"loaduh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoaduh(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l loaduh %a"},
		{"loaduw", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoaduw(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w loaduw %a"},
		{"loaduw", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoaduw(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l loaduw %a"},
		{"loadw", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrLoadw(q.Temp("r"), q.Temp("a")) }, "%r =w loadw %a"},
		{"storeb", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStoreb(q.Temp("a"), q.Temp("b")) }, "storeb %a, %b"},
		{"stored", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStored(q.Temp("a"), q.Temp("b")) }, "stored %a, %b"},
		{"storeh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStoreh(q.Temp("a"), q.Temp("b")) }, "storeh %a, %b"},
		{"storel", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStorel(q.Temp("a"), q.Temp("b")) }, "storel %a, %b"},
		{"stores", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStores(q.Temp("a"), q.Temp("b")) }, "stores %a, %b"},
		{"storew", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStorew(q.Temp("a"), q.Temp("b")) }, "storew %a, %b"},
		{"ceqd", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeqd(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w ceqd %a, %b"},
		{"ceqd", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeqd(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l ceqd %a, %b"},
		{"ceql", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeql(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w ceql %a, %b"},
		{"ceql", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeql(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l ceql %a, %b"},
		{"ceqs", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeqs(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w ceqs %a, %b"},
		{"ceqs", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeqs(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l ceqs %a, %b"},
		{"ceqw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeqw(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w ceqw %a, %b"},
		{"ceqw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCeqw(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l ceqw %a, %b"},
		{"cged", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCged(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cged %a, %b"},
		{"cged", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCged(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cged %a, %b"},
		{"cges", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCges(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cges %a, %b"},
		{"cges", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCges(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cges %a, %b"},
		{"cgtd", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCgtd(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cgtd %a, %b"},
		{"cgtd", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCgtd(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cgtd %a, %b"},
		{"cgts", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCgts(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cgts %a, %b"},
		{"cgts", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCgts(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cgts %a, %b"},
		{"cled", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCled(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cled %a, %b"},
		{"cled", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCled(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cled %a, %b"},
		{"cles", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCles(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cles %a, %b"},
		{"cles", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCles(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cles %a, %b"},
		{"cltd", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCltd(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cltd %a, %b"},
		{"cltd", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCltd(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cltd %a, %b"},
		{"clts", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrClts(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w clts %a, %b"},
		{"clts", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrClts(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l clts %a, %b"},
		{"cned", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCned(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cned %a, %b"},
		{"cned", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCned(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cned %a, %b"},
		{"cnel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCnel(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cnel %a, %b"},
		{"cnel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCnel(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cnel %a, %b"},
		{"cnes", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCnes(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cnes %a, %b"},
		{"cnes", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCnes(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cnes %a, %b"},
		{"cnew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCnew(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cnew %a, %b"},
		{"cnew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCnew(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cnew %a, %b"},
		{"cod", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCod(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cod %a, %b"},
		{"cod", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCod(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cod %a, %b"},
		{"cos", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCos(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cos %a, %b"},
		{"cos", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCos(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cos %a, %b"},
		{"csgel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgel(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w csgel %a, %b"},
		{"csgel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgel(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l csgel %a, %b"},
		{"csgew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgew(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w csgew %a, %b"},
		{"csgew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgew(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l csgew %a, %b"},
		{"csgtl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgtl(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w csgtl %a, %b"},
		{"csgtl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgtl(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l csgtl %a, %b"},
		{"csgtw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgtw(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w csgtw %a, %b"},
		{"csgtw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsgtw(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l csgtw %a, %b"},
		{"cslel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCslel(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cslel %a, %b"},
		{"cslel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCslel(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cslel %a, %b"},
		{"cslew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCslew(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cslew %a, %b"},
		{"cslew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCslew(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cslew %a, %b"},
		{"csltl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsltl(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w csltl %a, %b"},
		{"csltl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsltl(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l csltl %a, %b"},
		{"csltw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsltw(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w csltw %a, %b"},
		{"csltw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCsltw(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l csltw %a, %b"},
		{"cugel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugel(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cugel %a, %b"},
		{"cugel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugel(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cugel %a, %b"},
		{"cugew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugew(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cugew %a, %b"},
		{"cugew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugew(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cugew %a, %b"},
		{"cugtl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugtl(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cugtl %a, %b"},
		{"cugtl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugtl(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cugtl %a, %b"},
		{"cugtw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugtw(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cugtw %a, %b"},
		{"cugtw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCugtw(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cugtw %a, %b"},
		{"culel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCulel(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w culel %a, %b"},
		{"culel", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCulel(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l culel %a, %b"},
		{"culew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCulew(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w culew %a, %b"},
		{"culew", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCulew(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l culew %a, %b"},
		{"cultl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCultl(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cultl %a, %b"},
		{"cultl", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCultl(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cultl %a, %b"},
		{"cultw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCultw(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cultw %a, %b"},
		{"cultw", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCultw(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cultw %a, %b"},
		{"cuod", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCuod(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cuod %a, %b"},
		{"cuod", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCuod(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cuod %a, %b"},
		{"cuos", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCuos(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a"), q.Temp("b"))
		}, "%r =w cuos %a, %b"},
		{"cuos", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCuos(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a"), q.Temp("b"))
		}, "%r =l cuos %a, %b"},
		{"dtosi", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrDtosi(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w dtosi %a"},
		{"dtosi", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrDtosi(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l dtosi %a"},
		{"dtoui", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrDtoui(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w dtoui %a"},
		{"dtoui", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrDtoui(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l dtoui %a"},
		{"exts", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExts(q.Temp("r"), q.Temp("a")) }, "%r =d exts %a"},
		{"extsb", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtsb(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w extsb %a"},
		{"extsb", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtsb(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l extsb %a"},
		{"extsh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtsh(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w extsh %a"},
		{"extsh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtsh(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l extsh %a"},
		{"extsw", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtsw(q.Temp("r"), q.Temp("a")) }, "%r =l extsw %a"},
		{"extub", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtub(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w extub %a"},
		{"extub", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtub(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l extub %a"},
		{"extuh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtuh(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w extuh %a"},
		{"extuh", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtuh(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l extuh %a"},
		{"extuw", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrExtuw(q.Temp("r"), q.Temp("a")) }, "%r =l extuw %a"},
		{"sltof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrSltof(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s sltof %a"},
		{"sltof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrSltof(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d sltof %a"},
		{"ultof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrUltof(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s ultof %a"},
		{"ultof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrUltof(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d ultof %a"},
		{"stosi", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStosi(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w stosi %a"},
		{"stosi", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStosi(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l stosi %a"},
		{"stoui", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStoui(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w stoui %a"},
		{"stoui", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrStoui(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l stoui %a"},
		{"swtof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrSwtof(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s swtof %a"},
		{"swtof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrSwtof(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d swtof %a"},
		{"uwtof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrUwtof(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s uwtof %a"},
		{"uwtof", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrUwtof(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d uwtof %a"},
		{"truncd", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrTruncd(q.Temp("r"), q.Temp("a")) }, "%r =s truncd %a"},
		{"cast", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCast(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w cast %a"},
		{"cast", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCast(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l cast %a"},
		{"cast", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCast(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s cast %a"},
		{"cast", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCast(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d cast %a"},
		{"copy", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCopy(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w copy %a"},
		{"copy", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCopy(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l copy %a"},
		{"copy", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCopy(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s copy %a"},
		{"copy", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCopy(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d copy %a"},
		{"vastart", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrVastart(q.Temp("a")) }, "vastart %a"},
		{"vaarg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrVaarg(q.Temp("r"), s.QBE_TYPE_WORD, q.Temp("a")) }, "%r =w vaarg %a"},
		{"vaarg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrVaarg(q.Temp("r"), s.QBE_TYPE_LONG, q.Temp("a")) }, "%r =l vaarg %a"},
		{"vaarg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrVaarg(q.Temp("r"), s.QBE_TYPE_SINGLE, q.Temp("a")) }, "%r =s vaarg %a"},
		{"vaarg", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrVaarg(q.Temp("r"), s.QBE_TYPE_DOUBLE, q.Temp("a")) }, "%r =d vaarg %a"},
		{"blit", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrBlit(q.Temp("a"), q.Temp("b"), 8) }, "blit %a, %b, 8"},
		{"call", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCall(q.Global("fflush"), q.Temp("r"), s.QBE_TYPE_WORD, q.Arg(s.QBE_TYPE_LONG, q.Const(0)))
		}, "%r =w call $fflush(l 0)"},
		{"call", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCall(q.Global("get"), q.Temp("r"), s.QBE_TYPE_UNSIGNED_BYTE)
		}, "%r =ub call $get()"},
		{"call", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCallIndirect(q.Temp("fn"), q.Temp("r"), s.AggregateType("pair"), q.EnvArg(q.Temp("ctx")), q.Arg(s.AggregateType("pair"), q.Temp("p")), q.VariadicMarker(), q.Arg(s.QBE_TYPE_WORD, q.Const(9)))
		}, "%r =:pair call %fn(env %ctx, :pair %p, ..., w 9)"},
		{"call", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrCallVoid(q.Global("noop")) }, "call $noop()"},
		{"call", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrCallIndirectVoid(q.Temp("fn"), q.Arg(s.QBE_TYPE_WORD, q.Const(1)))
		}, "call %fn(w 1)"},
		{"phi", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrPhi(q.Temp("r"), s.QBE_TYPE_WORD, q.Incoming(q.NewQbeBlockBuilder(nil, "a"), q.Const(0)), q.Incoming(q.Label("b"), q.Temp("x")))
		}, "%r =w phi @a 0, @b %x"},
		{"jmp", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrJmp(q.NewQbeBlockBuilder(nil, "next")) }, "jmp @next"},
		{"jnz", func(b *q.ObjBlock) *q.ObjBlock {
			return b.AddInstrJnz(q.Temp("cond"), q.Label("yes"), q.NewQbeBlockBuilder(nil, "no"))
		}, "jnz %cond, @yes, @no"},
		{"ret", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrRet(q.Temp("r")) }, "ret %r"},
		{"ret", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrRet() }, "ret"},
		{"hlt", func(b *q.ObjBlock) *q.ObjBlock { return b.AddInstrHlt() }, "hlt"},
	}
	covered := map[string]bool{}
	for _, c := range cases {
		t.Run(c.op, func(t *testing.T) {
			b := q.NewQbeBlockBuilder(nil, "entry")
			if c.add(b) != b {
				t.Fatal("not fluent: receiver was not returned")
			}
			if len(b.Instrs) != 1 {
				t.Fatalf("want one node, got %d", len(b.Instrs))
			}
			i, ok := b.Instrs[0].(*q.ObjQbeInstr)
			if !ok || string(i.Inst) != c.op {
				t.Fatalf("wrong instruction node: %#v", b.Instrs[0])
			}
			equal(t, b.Build(), "@entry\n    "+c.want+"\n")
			covered[c.op] = true
		})
	}
	src, err := os.ReadFile("statics/statics.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`QBE_INST_[A-Z0-9]+\s+T_QBE_INST\s*=\s*"([a-z0-9]+)"`)
	for _, m := range re.FindAllSubmatch(src, -1) {
		op := string(m[1])
		if !covered[op] {
			t.Errorf("missing fluent test for %s", op)
		}
		delete(covered, op)
	}
	if len(covered) != 0 {
		t.Errorf("unknown instructions: %v", covered)
	}
}

type fluentVisitor struct {
	q.VisQbeSsaGen
	seen []s.T_QBE_INST
}

func (v *fluentVisitor) VisitInstr(i *q.ObjQbeInstr) []byte {
	v.seen = append(v.seen, i.Inst)
	return v.VisQbeSsaGen.VisitInstr(i)
}

func TestFluentVisitorAndChaining(t *testing.T) {
	v := &fluentVisitor{}
	v.Delegate = v
	b := q.NewQbeBlockBuilder(v, "entry").
		AddInstrAnd("x", s.QBE_TYPE_WORD, q.Const(7), q.Const(3)).
		AddInstrCall("fflush", "status", s.QBE_TYPE_WORD, q.Arg(s.QBE_TYPE_LONG, q.Const(0))).
		AddInstrRet(q.Temp("x"))
	if len(v.seen) != 0 {
		t.Fatal("builder rendered before Build")
	}
	equal(t, b.Build(), "@entry\n    %x =w and 7, 3\n    %status =w call $fflush(l 0)\n    ret %x\n")
	if len(v.seen) != 3 || v.seen[0] != s.QBE_INST_AND || v.seen[1] != s.QBE_INST_CALL || v.seen[2] != s.QBE_INST_RET {
		t.Fatalf("visitor dispatch: %v", v.seen)
	}
}

func TestFluentLocalValidation(t *testing.T) {
	cases := []struct {
		name string
		add  func(*q.ObjBlock)
	}{
		{"floating and", func(b *q.ObjBlock) { b.AddInstrAnd("x", s.QBE_TYPE_DOUBLE, q.Const(1), q.Const(1)) }},
		{"empty result", func(b *q.ObjBlock) { b.AddInstrAlloc8("", q.Const(8)) }},
		{"invalid conversion result", func(b *q.ObjBlock) { b.AddInstrSwtof("x", s.QBE_TYPE_WORD, q.Const(1)) }},
		{"void typed call", func(b *q.ObjBlock) { b.AddInstrCall("f", "x", s.QBE_TYPE_VOID) }},
		{"invalid phi result", func(b *q.ObjBlock) { b.AddInstrPhi("x", s.QBE_TYPE_BYTE, q.Incoming("a", q.Const(1))) }},
		{"empty phi", func(b *q.ObjBlock) { b.AddInstrPhi("x", s.QBE_TYPE_WORD) }},
		{"multiple returns", func(b *q.ObjBlock) { b.AddInstrRet(q.Const(1), q.Const(2)) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := q.NewQbeBlockBuilder(nil, "entry")
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
				if len(b.Instrs) != 0 {
					t.Error("invalid operation mutated block")
				}
			}()
			c.add(b)
		})
	}
}
