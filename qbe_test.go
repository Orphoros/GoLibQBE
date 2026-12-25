package golibqbe_test

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	s "github.com/Orphoros/GoLibQBE/statics"

	q "github.com/Orphoros/GoLibQBE"
)

func equal(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
}
func TestValues(t *testing.T) {
	type named int64
	cases := []struct {
		value *q.ObjQbeValue
		want  string
	}{
		{q.Const(12), "12"}, {q.Const(named(-1)), "-1"}, {q.Const(uint64(math.MaxUint64)), "18446744073709551615"},
		{q.Const(float32(1.25)), "s_1.25"}, {q.Const(-1.5), "d_-1.5"}, {q.Const(math.Copysign(0, -1)), "d_-0"},
		{q.Const(math.Inf(1)), "9218868437227405312"}, {q.Const(math.Float32frombits(0x7fc00000)), "2143289344"},
		{q.Temp("x"), "%x"}, {q.Global("x"), "$x"}, {q.Label("x"), "@x"},
		{q.Global("x").SetThreaded(), "thread $x"}, {q.Global("x").SetExtern(), "extern $x"},
		{q.Global("x").SetThreaded().SetExtern(), "extern thread $x"},
		{q.NewQbeValueBuilder2(nil).SetIdent("old"), "$old"},
		{q.Global("x").SetThreaded().SetExtern().SetConstant(3), "3"},
		{q.Const(3).SetTemporary("x"), "%x"},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) { equal(t, c.value.Build(), c.want) })
	}
}
func TestDefinitions(t *testing.T) {
	m := q.NewQbeModuleBuilder(nil).
		AddComment("line one\nline two").
		AddType(q.NewQbeTypeBuilder(nil, "pair").SetAlign(8).AddMember(s.QBE_TYPE_WORD, 2)).
		AddType(q.NewQbeTypeBuilder(nil, "union").AddAlternative(q.Member(s.QBE_TYPE_BYTE)).AddAlternative(q.Member(s.AggregateType("pair")), q.Member(s.QBE_TYPE_DOUBLE))).
		AddType(q.NewQbeTypeBuilder(nil, "opaque").SetAlign(16).SetOpaque(32)).
		AddData(q.NewQbeDataBuilder(nil, "tls").SetExported().SetThreaded().SetAlign(8).AddZero(16)).
		AddData(q.NewQbeDataBuilder(nil, "init").SetSection(".custom", "aw").AddValues(s.QBE_TYPE_WORD, q.Const(1), q.Const(-1)).AddField(s.QBE_TYPE_LONG, q.DataSymbol("init", 8)).AddCString("a\n\"\\\x00é")).
		AddFunction(q.NewQbeFunctionBuilder(nil, "f", s.QBE_TYPE_SIGNED_BYTE).SetExported().SetSection(".text").AddEnvParam("env").AddParam(s.AggregateType("pair"), "p").AddParam(s.QBE_TYPE_UNSIGNED_HALF, "n").SetVariadic().AddBlock(q.NewQbeBlockBuilder(nil, "start").AddComment("a\nb").Return(q.Const(1)))).
		AddFunction(q.NewQbeFunctionBuilder(nil, "noop", s.QBE_TYPE_VOID).AddBlock(q.NewQbeBlockBuilder(nil, "entry").Return()))
	want := `# line one
# line two

type :pair = align 8 { w 2 }

type :union = { { b } { :pair, d } }

type :opaque = align 16 { 32 }

export thread data $tls = align 8 { z 16 }

section ".custom" "aw" data $init = { w 1 -1, l $init + 8, b "a\n\"\\\000\303\251" 0 }

export section ".text" function sb $f(env %env, :pair %p, uh %n, ...) {
@start
    # a
    # b
    ret 1
}

function $noop() {
@entry
    ret
}
`
	equal(t, m.Build(), want)
	equal(t, m.Build(), want) // reusable, deterministic visitor
}
func TestSpecialInstructions(t *testing.T) {
	w, l := s.QBE_TYPE_WORD, s.QBE_TYPE_LONG
	cases := []struct {
		node q.IQbeModBuilder
		want string
	}{
		{q.NewQbeCallBuilder(nil, q.Temp("callee")).Assign("r", s.AggregateType("pair")).AddEnvArg(q.Temp("ctx")).AddCallArg(s.QBE_TYPE_UNSIGNED_BYTE, q.Const(7)).AddCallArg(s.AggregateType("pair"), q.Temp("p")).AddVariadicMarker().AddCallArg(l, q.Const(9)), "%r =:pair call %callee(env %ctx, ub 7, :pair %p, ..., l 9)"},
		{q.NewQbeCallBuilder(nil, q.Global("void")), "call $void()"},
		{q.NewQbePhiBuilder(nil, "x", w).AddIncoming("a", q.Const(0)).AddIncoming("b", q.Temp("y")), "%x =w phi @a 0, @b %y"},
		{q.NewQbeBlockBuilder(nil, "start").Jump("a"), "@start\n    jmp @a\n"},
		{q.NewQbeBlockBuilder(nil, "a").Branch(q.Temp("x"), "b", "c"), "@a\n    jnz %x, @b, @c\n"},
		{q.NewQbeBlockBuilder(nil, "b").Halt(), "@b\n    hlt\n"},
	}
	for _, c := range cases {
		equal(t, c.node.Build(), c.want)
	}
}

// Check every opcode declared in the original statics package. This is a
// serializer test; QBE's own type checker is separate.
func TestInstructionIndex(t *testing.T) {
	src, err := os.ReadFile("statics/statics.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`QBE_INST_[A-Z0-9]+\s+T_QBE_INST\s*=\s*"([a-z0-9]+)"`)
	declared := map[string]bool{}
	for _, m := range re.FindAllSubmatch(src, -1) {
		declared[string(m[1])] = true
	}
	groups := []struct {
		ops      string
		typ      s.T_QBE_TYPE
		operands []q.QbeElement
		expected string
	}{
		{"add and div mul or rem sar shl shr sub udiv urem xor", s.QBE_TYPE_WORD, []q.QbeElement{q.Temp("a"), q.Temp("b")}, "%a, %b"},
		{"neg copy extsb extsh extub extuh", s.QBE_TYPE_WORD, []q.QbeElement{q.Temp("a")}, "%a"},
		{"alloc4 alloc8 alloc16", s.QBE_TYPE_LONG, []q.QbeElement{q.Const(16)}, "16"},
		{"blit", "", []q.QbeElement{q.Temp("a"), q.Temp("b"), q.Const(8)}, "%a, %b, 8"},
		{"loadd", s.QBE_TYPE_DOUBLE, []q.QbeElement{q.Temp("p")}, "%p"},
		{"loads", s.QBE_TYPE_SINGLE, []q.QbeElement{q.Temp("p")}, "%p"},
		{"loadl loadsb loadsh loadsw loadub loaduh loaduw", s.QBE_TYPE_LONG, []q.QbeElement{q.Temp("p")}, "%p"},
		{"loadw", s.QBE_TYPE_WORD, []q.QbeElement{q.Temp("p")}, "%p"},
		{"storeb stored storeh storel stores storew", "", []q.QbeElement{q.Temp("a"), q.Temp("p")}, "%a, %p"},
		{"ceqd ceql ceqs ceqw cged cges cgtd cgts cled cles cltd clts cned cnel cnes cnew cod cos csgel csgew csgtl csgtw cslel cslew csltl csltw cugel cugew cugtl cugtw culel culew cultl cultw cuod cuos", s.QBE_TYPE_WORD, []q.QbeElement{q.Temp("a"), q.Temp("b")}, "%a, %b"},
		{"dtosi dtoui stosi stoui cast", s.QBE_TYPE_WORD, []q.QbeElement{q.Temp("a")}, "%a"},
		{"extsw extuw", s.QBE_TYPE_LONG, []q.QbeElement{q.Temp("a")}, "%a"},
		{"exts", s.QBE_TYPE_DOUBLE, []q.QbeElement{q.Temp("a")}, "%a"},
		{"sltof ultof swtof uwtof truncd", s.QBE_TYPE_SINGLE, []q.QbeElement{q.Temp("a")}, "%a"},
		{"vastart", "", []q.QbeElement{q.Temp("p")}, "%p"},
		{"vaarg", s.QBE_TYPE_WORD, []q.QbeElement{q.Temp("p")}, "%p"},
	}
	for _, g := range groups {
		for _, op := range strings.Fields(g.ops) {
			t.Run(op, func(t *testing.T) {
				if !declared[op] {
					t.Errorf("opcode %s absent from statics", op)
				}
				delete(declared, op)
				i := q.NewQbeInstrBuilder(nil, s.T_QBE_INST(op)).AddArgs(g.operands...)
				want := op + " " + g.expected
				if g.typ != "" {
					i.Assign("r", g.typ)
					want = fmt.Sprintf("%%r =%s %s", g.typ, want)
				}
				equal(t, i.Build(), want)
			})
		}
	}
	for _, op := range []string{"call", "phi", "jmp", "jnz", "ret", "hlt"} {
		if !declared[op] {
			t.Errorf("missing special opcode %s", op)
		}
		delete(declared, op)
	}
	if len(declared) != 0 {
		t.Errorf("untested instructions: %v", declared)
	}
}

type trackingVisitor struct {
	q.VisQbeSsaGen
	values int
}

func (v *trackingVisitor) VisitValue(s *q.ObjQbeValue) []byte {
	v.values++
	return v.VisQbeSsaGen.VisitValue(s)
}
func TestVisitorDispatch(t *testing.T) {
	v := &trackingVisitor{}
	v.Delegate = v
	m := q.NewQbeModuleBuilder(v).AddData(q.NewQbeDataBuilder(nil, "x").AddValues(s.QBE_TYPE_WORD, q.Const(1))).AddFunction(q.NewQbeFunctionBuilder(nil, "f", s.QBE_TYPE_WORD).AddBlock(q.NewQbeBlockBuilder(nil, "start").Return(q.Const(2))))
	first := m.Build()
	if v.values != 2 {
		t.Fatalf("visited %d values, want 2", v.values)
	}
	if !bytes.Equal(first, m.Accept(&q.VisQbeSsaGen{})) {
		t.Fatal("visitor output differed")
	}
}

// Compile a representative module through real QBE when available.
func TestQBENativeFeatures(t *testing.T) {
	qbe, err := exec.LookPath("qbe")
	if err != nil {
		if os.Getenv("REQUIRE_QBE") == "1" {
			t.Fatal(err)
		}
		t.Skip("qbe not installed")
	}
	w, l := s.QBE_TYPE_WORD, s.QBE_TYPE_LONG

	m := q.NewQbeModuleBuilder(nil).
		AddType(q.NewQbeTypeBuilder(nil, "pair").AddMember(w, 2)).
		AddType(q.NewQbeTypeBuilder(nil, "union").AddAlternative(q.Member(w)).AddAlternative(q.Member(l))).
		AddType(q.NewQbeTypeBuilder(nil, "opaque").SetAlign(8).SetOpaque(24)).
		AddData(q.NewQbeDataBuilder(nil, "bytes").AddCString("line\n\"\\")).
		AddData(q.NewQbeDataBuilder(nil, "ptr").AddField(l, q.DataSymbol("bytes", 1))).
		AddFunction(q.NewQbeFunctionBuilder(nil, "identity", s.AggregateType("pair")).AddParam(s.AggregateType("pair"), "p").AddBlock(q.NewQbeBlockBuilder(nil, "start").Return(q.Temp("p")))).
		AddFunction(q.NewQbeFunctionBuilder(nil, "var", w).AddParam(w, "first").SetVariadic().AddBlock(q.NewQbeBlockBuilder(nil, "start").
			AddInstrAlloc8("ap", q.Const(32)).
			AddInstrVastart(q.Temp("ap")).
			AddInstrVaarg("next", w, q.Temp("ap")).Return(q.Temp("next")))).
		AddFunction(q.NewQbeFunctionBuilder(nil, "features", w).SetExported().AddBlock(q.NewQbeBlockBuilder(nil, "start").
			AddInstrAlloc8("a", q.Const(8)).
			AddInstrAlloc8("b", q.Const(8)).
			AddInstrStorel(q.Const(5), q.Temp("a")).
			AddInstrBlit(q.Temp("a"), q.Temp("b"), 8).
			AddInstrLoadw("x", q.Temp("b")).
			AddInstrSwtof("f", s.QBE_TYPE_SINGLE, q.Temp("x")).
			AddInstrStosi("n", w, q.Temp("f")).
			AddInstrCall("identity", "p", s.AggregateType("pair"), q.Arg(s.AggregateType("pair"), q.Temp("b"))).
			AddInstrCall("var", "r", w, q.Arg(w, q.Const(0)), q.VariadicMarker(), q.Arg(w, q.Temp("n"))).Return(q.Temp("r"))))
	dir := t.TempDir()
	path := filepath.Join(dir, "features.ssa")
	if err := os.WriteFile(path, m.Build(), 0600); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(qbe, "-o", filepath.Join(dir, "features.s"), path).CombinedOutput(); err != nil {
		t.Fatalf("QBE: %v\n%s\nIL:\n%s", err, out, m.Build())
	}
}
