package golibqbe_test

import (
	"strings"
	"testing"

	s "github.com/Orphoros/GoLibQBE/statics"

	q "github.com/Orphoros/GoLibQBE"
)

func TestObjectControlFlowAndTemporaries(t *testing.T) {
	block := func(name string) *q.ObjBlock { return q.NewQbeBlockBuilder(nil, name) }
	w := s.QBE_TYPE_WORD
	loop, step, end := block("loop"), block("step"), block("end")
	start := block("start").AddInstrJmp(loop)
	n, i, next, done := q.Temp("n"), q.Temp("i"), q.Temp("next"), q.Temp("done")
	loop.AddInstrPhi(i, w, q.Incoming(start, n), q.Incoming(step, next)).
		AddInstrCeqw(done, w, i, q.Const(0)).AddInstrJnz(done, end, step)
	step.AddInstrSub(next, w, i, q.Const(1)).Jump(loop)
	end.Return(i)
	f := q.NewQbeFunctionBuilder(nil, "countdown", w).AddParam(w, n).
		AddBlock(start).AddBlock(loop).AddBlock(step).AddBlock(end)
	want := `function w $countdown(w %n) {
@start
    jmp @loop
@loop
    %i =w phi @start %n, @step %next
    %done =w ceqw %i, 0
    jnz %done, @end, @step
@step
    %next =w sub %i, 1
    jmp @loop
@end
    ret %i
}
`
	equal(t, f.Build(), want)
	start.Label, loop.Label, step.Label, end.Label = "entry", "again", "advance", "exit"
	n.SetTemporary("number")
	i.SetTemporary("counter")
	next.SetTemporary("next_counter")
	done.SetTemporary("finished")
	want = strings.NewReplacer("@start", "@entry", "@loop", "@again", "@step", "@advance", "@end", "@exit", "%next", "%next_counter", "%n)", "%number)", "%n,", "%number,", "%i", "%counter", "%done", "%finished").Replace(want)
	equal(t, f.Build(), want)
	equal(t, f.Build(), want)

	// Explicit label values work alongside block objects and legacy strings.
	label := q.Label("target")
	jump := block("jump").Jump(label)
	label.SetLabel("renamed")
	equal(t, jump.Build(), "@jump\n    jmp @renamed\n")
	equal(t, block("branch").Branch(q.Const(1), end, q.Label("alternate")).Build(), "@branch\n    jnz 1, @exit, @alternate\n")
	equal(t, q.NewQbePhiBuilder(nil, i, w).AddIncoming(start, q.Const(1)).AddIncoming(q.Label("other"), next).Build(), "%counter =w phi @entry 1, @other %next_counter")
	equal(t, q.NewQbeInstrBuilder(nil, s.QBE_INST_JMP).AddArg(loop).Build(), "jmp @again")
}

func TestObjectCallsDataTypesAndResults(t *testing.T) {
	w, l := s.QBE_TYPE_WORD, s.QBE_TYPE_LONG
	pair := q.NewQbeTypeBuilder(nil, "pair").AddMember(w, 2)
	nested := q.NewQbeTypeBuilder(nil, "nested").AddMember(pair)
	union := q.NewQbeTypeBuilder(nil, "union").AddAlternative(q.Member(pair), q.Member(l))
	data := q.NewQbeDataBuilder(nil, "message").AddCString("hello")
	tls := q.NewQbeDataBuilder(nil, "tls").SetThreaded().AddZero(8)
	p := q.Temp("p")
	fn := q.NewQbeFunctionBuilder(nil, "identity", pair).AddParam(pair, p).
		AddBlock(q.NewQbeBlockBuilder(nil, "entry").Return(p))
	ptr := q.NewQbeDataBuilder(nil, "refs").AddField(l, q.DataSymbol(data, 1), q.DataSymbol(fn), q.DataValue(data), q.DataValue(fn))
	result := q.Temp("r")
	copy := q.NewQbeInstrBuilder(nil, s.QBE_INST_COPY).Assign(q.Temp("callback"), l).AddArg(fn)
	caller := q.NewQbeBlockBuilder(nil, "entry").AddInstr(copy).
		AddInstrCall(fn, result, pair, q.Arg(pair, data)).
		AddInstrCall(copy, q.Temp("indirect"), pair, q.Arg(pair, result)).
		AddInstrStorel(q.Const(0), tls).AddInstrRet(result)
	// The full definitions are not emitted where addresses or types are used.
	equal(t, nested.Build(), "type :nested = { :pair }\n")
	equal(t, union.Build(), "type :union = { { :pair, l } }\n")
	equal(t, ptr.Build(), "data $refs = { l $message + 1 $identity $message $identity }\n")
	equal(t, fn.Build(), "function :pair $identity(:pair %p) {\n@entry\n    ret %p\n}\n")
	equal(t, caller.Build(), "@entry\n    %callback =l copy $identity\n    %r =:pair call $identity(:pair $message)\n    %indirect =:pair call %callback(:pair %r)\n    storel 0, thread $tls\n    ret %r\n")
	pair.Name, data.Name, fn.Name = "tuple", "text", "id"
	p.SetTemporary("arg")
	result.SetTemporary("answer")
	copy.Destination.(*q.ObjQbeValue).SetTemporary("fnptr")
	equal(t, nested.Build(), "type :nested = { :tuple }\n")
	equal(t, union.Build(), "type :union = { { :tuple, l } }\n")
	equal(t, ptr.Build(), "data $refs = { l $text + 1 $id $text $id }\n")
	equal(t, fn.Build(), "function :tuple $id(:tuple %arg) {\n@entry\n    ret %arg\n}\n")
	equal(t, caller.Build(), "@entry\n    %fnptr =l copy $id\n    %answer =:tuple call $id(:tuple $text)\n    %indirect =:tuple call %fnptr(:tuple %answer)\n    storel 0, thread $tls\n    ret %answer\n")

	// Function parameters and existing result-bearing instruction objects are
	// also valid references. This is a serialization test, not SSA validation.
	equal(t, q.NewQbeBlockBuilder(nil, "b").AddInstrCopy(copy, l, &fn.Params[0]).Return(copy).Build(), "@b\n    %fnptr =l copy %arg\n    ret %fnptr\n")
	equal(t, q.NewQbeCallBuilder(nil, fn).Assign(result, pair).AddCallArg(pair, p).Build(), "%answer =:tuple call $id(:tuple %arg)")
	equal(t, q.NewQbeBlockBuilder(nil, "b").AddInstrCallVoid(q.Global("cleanup")).AddInstrCallIndirectVoid(copy).Build(), "@b\n    call $cleanup()\n    call %fnptr()\n")
}

func TestRejectMismatchedReferences(t *testing.T) {
	w := s.QBE_TYPE_WORD
	var nilBlock *q.ObjBlock
	var nilValue *q.ObjQbeValue
	var nilType *q.ObjQbeType
	block := q.NewQbeBlockBuilder(nil, "target")
	fn := q.NewQbeFunctionBuilder(nil, "f", w)
	tls := q.NewQbeDataBuilder(nil, "tls").SetThreaded()
	void := q.NewQbeInstrBuilder(nil, s.QBE_INST_HLT)
	cases := []struct {
		name   string
		action func(*q.ObjBlock)
	}{
		{"global destination", func(b *q.ObjBlock) { b.AddInstrAlloc8(q.Global("x"), q.Const(8)) }},
		{"constant destination", func(b *q.ObjBlock) { b.AddInstrAlloc8(q.Const(1), q.Const(8)) }},
		{"label destination", func(b *q.ObjBlock) { b.AddInstrAlloc8(q.Label("x"), q.Const(8)) }},
		{"block destination", func(b *q.ObjBlock) { b.AddInstrAlloc8(block, q.Const(8)) }},
		{"nil destination", func(b *q.ObjBlock) { b.AddInstrAlloc8(nil, q.Const(8)) }},
		{"typed nil destination", func(b *q.ObjBlock) { b.AddInstrAlloc8(nilValue, q.Const(8)) }},
		{"wrong Go type", func(b *q.ObjBlock) { b.AddInstrAlloc8(12, q.Const(8)) }},
		{"void destination", func(b *q.ObjBlock) { b.AddInstrAlloc8(void, q.Const(8)) }},
		{"temporary jump", func(b *q.ObjBlock) { b.Jump(q.Temp("x")) }},
		{"global jump", func(b *q.ObjBlock) { b.Jump(q.Global("x")) }},
		{"function jump", func(b *q.ObjBlock) { b.Jump(fn) }},
		{"nil block jump", func(b *q.ObjBlock) { b.Jump(nilBlock) }},
		{"invalid branch", func(b *q.ObjBlock) { b.Branch(q.Const(1), block, q.Temp("x")) }},
		{"block as arithmetic operand", func(b *q.ObjBlock) { b.AddInstrAdd(q.Temp("r"), w, block, q.Const(1)) }},
		{"label as return value", func(b *q.ObjBlock) { b.Return(q.Label("x")) }},
		{"block callee", func(b *q.ObjBlock) { b.AddInstrCall(block, q.Temp("x"), w) }},
		{"void instruction callee", func(b *q.ObjBlock) { b.AddInstrCallVoid(void) }},
		{"label as call argument", func(b *q.ObjBlock) { b.AddInstrCall(fn, q.Temp("r"), w, q.Arg(w, q.Label("x"))) }},
		{"invalid literal call arg", func(b *q.ObjBlock) { b.AddInstrCall(fn, q.Temp("r"), w, q.CallArg{Type: w, Value: block}) }},
		{"nil aggregate", func(b *q.ObjBlock) { b.AddInstrCall(fn, q.Temp("r"), nilType) }},
		{"invalid predecessor", func(b *q.ObjBlock) { b.AddInstrPhi(q.Temp("r"), w, q.Incoming(q.Temp("x"), q.Const(0))) }},
		{"invalid phi operand", func(b *q.ObjBlock) { b.AddInstrPhi(q.Temp("r"), w, q.Incoming(block, q.Label("x"))) }},
		{"invalid literal phi", func(b *q.ObjBlock) { b.AddInstrPhi(q.Temp("r"), w, q.PhiIncoming{Label: "", Value: q.Const(0)}) }},
		{"temporary static symbol", func(b *q.ObjBlock) { q.DataSymbol(q.Temp("x")) }},
		{"dynamic static symbol", func(b *q.ObjBlock) { q.DataSymbol(tls) }},
		{"temporary data initializer", func(b *q.ObjBlock) { q.DataValue(q.Temp("x")) }},
		{"block parameter", func(b *q.ObjBlock) { fn.AddParam(w, block) }},
		{"invalid ABI type", func(b *q.ObjBlock) { q.Arg(s.QBE_TYPE_BYTE, q.Const(0)) }},
		{"invalid member type", func(b *q.ObjBlock) { q.Member(s.QBE_TYPE_ENV) }},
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
			c.action(b)
		})
	}
}

func TestCyclicResultReferenceRejected(t *testing.T) {
	i := q.NewQbeInstrBuilder(nil, s.QBE_INST_COPY).Assign("x", s.QBE_TYPE_WORD).AddArg(q.Const(1))
	j := q.NewQbeInstrBuilder(nil, s.QBE_INST_COPY).Assign(i, s.QBE_TYPE_WORD).AddArg(q.Const(2))
	defer func() {
		if recover() == nil {
			t.Error("expected cycle rejection")
		}
		equal(t, i.Build(), "%x =w copy 1")
	}()
	i.Assign(j, s.QBE_TYPE_WORD)
}

type referenceVisitor struct {
	q.VisQbeSsaGen
	functions, blocks, values int
}

func (v *referenceVisitor) VisitFunction(f *q.ObjQbeFunction) []byte {
	v.functions++
	return v.VisQbeSsaGen.VisitFunction(f)
}
func (v *referenceVisitor) VisitBlock(b *q.ObjBlock) []byte {
	v.blocks++
	return v.VisQbeSsaGen.VisitBlock(b)
}
func (v *referenceVisitor) VisitValue(a *q.ObjQbeValue) []byte {
	v.values++
	return v.VisQbeSsaGen.VisitValue(a)
}
func TestReferencesDoNotTraverseDefinitions(t *testing.T) {
	v := &referenceVisitor{}
	v.Delegate = v
	f := q.NewQbeFunctionBuilder(v, "recursive", s.QBE_TYPE_VOID)
	a, b := q.NewQbeBlockBuilder(v, "a"), q.NewQbeBlockBuilder(v, "b")
	a.Jump(b)
	b.AddInstrCallVoid(f).Jump(b)
	f.AddBlock(a).AddBlock(b)
	if v.functions+v.blocks+v.values != 0 {
		t.Fatal("rendered during building")
	}
	equal(t, f.Build(), "function $recursive() {\n@a\n    jmp @b\n@b\n    call $recursive()\n    jmp @b\n}\n")
	if v.functions != 1 || v.blocks != 2 || v.values != 3 {
		t.Fatalf("unexpected traversal counts %d %d %d", v.functions, v.blocks, v.values)
	}
}
