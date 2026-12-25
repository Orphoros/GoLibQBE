# GoLibQbe

A dependency-free Go library for generating [QBE intermediate language (IL)](https://c9x.me/compile/doc/il.html) using fluent builders, object-based references and the visitor pattern.

LibQBE is designed to be imported into other Go programs, such as compilers and code generators. It constructs QBE modules, functions, data definitions, types, blocks and instructions, then serializes them into textual QBE IL.

## Requirements

- Go 1.23 or later.
- [QBE](https://c9x.me/compile/releases.html) (1.3 or later recommended) for native integration tests or compiling generated IL. QBE is not required to generate IL.
- A C compiler/linker (`cc`) if you want to link generated assembly into an executable.
- Make for development commands; `golangci-lint` and `gosec` for the corresponding quality checks.

## Use from another Go program

For local development in another module, use a replace directive (adjust the path):

```sh
go mod edit -require=golibqbe@v0.0.0
go mod edit -replace=golibqbe=/absolute/path/to/libqbe
```

The module currently declares `golibqbe` in `go.mod`. To support installation from a remote repository with `go get`, use the repository's actual Go module path in `go.mod` and update its imports accordingly.

```go
package main

import (
    "fmt"
    q "github.com/Orphoros/GoLibQBE"
    s "github.com/Orphoros/GoLibQBE/statics"
)

func main() {
    v := &q.VisQbeSsaGen{}
    x := q.Temp("x")
    module := q.NewQbeModuleBuilder(v).
        AddFunction(q.NewQbeFunctionBuilder(v, "main", s.QBE_TYPE_WORD).
            SetExported().
            AddBlock(q.NewQbeBlockBuilder(v, "start").
                AddInstrAdd(x, s.QBE_TYPE_WORD, q.Const(12), q.Const(32)).
                AddInstrRet(x)))
    fmt.Print(string(module.Build()))
}
```

This produces:

```qbe
export function w $main() {
@start
    %x =w add 12, 32
    ret %x
}
```

Save the example as `main.go` in your own Go application (a separate module from the library), then run:

```sh
go run . > example.ssa
```

To compile the generated IL into a native executable on a supported target:

```sh
qbe -o example.s example.ssa
cc example.s -o example
./example
echo $?
```

This example returns `44` as its process exit status; it does not print that number to stdout. The library itself does not contain a runnable entry point.

Pass `nil` instead of a visitor to use the default text visitor. All buildable nodes have public `Build() []byte` and `Accept(QbeVisitor) []byte` methods. Builders mutate their receiver and return it for chaining. Definition, block, instruction, and operand order is preserved. Declare each name once, without its sigil (`main`, not `$main`), then reuse the corresponding object throughout your program.

## Coverage of the documented IL

| Feature | API |
| --- | --- |
| Modules | `NewQbeModuleBuilder`, `AddDefinition`, `AddType`, `AddData`, `AddFunction`, `AddComment` |
| Constants and values | `Const`, `Temp`, `Global`, `Label`, `NewQbeValueBuilder`, `SetThreaded`, `SetExtern` |
| Types | base, extended, ABI sub-word, and named aggregate types (`statics.AggregateType`) |
| Aggregate definitions | `NewQbeTypeBuilder`, `AddMember` (optional count), `AddAlternative` (union), `SetOpaque`, `SetAlign` |
| Data | `NewQbeDataBuilder`, `AddField`, `AddValues`, `DataValue`, `DataSymbol` (optional offset), `DataString`, `AddString`, `AddCString`, `AddZero`, `SetAlign` |
| Linkage | `SetExported`, `SetThreaded` (data), `SetSection` (optional flags), dynamic extern/thread symbol values |
| Functions | `NewQbeFunctionBuilder`, `AddParam`, `AddEnvParam`, `SetVariadic`, `AddBlock`, void or ABI return type |
| Blocks and control flow | `NewQbeBlockBuilder`, `AddInstrJmp`, `AddInstrJnz`, `AddInstrRet`, `AddInstrHlt`, implicit fallthrough |
| Regular instructions | A dedicated `AddInstr<Opcode>` method for each opcode, with fixed operand arity and explicit types only where needed |
| Calls | `AddInstrCall`, `AddInstrCallVoid`, `AddInstrCallIndirect`, `AddInstrCallIndirectVoid`, `Arg`, `EnvArg`, `VariadicMarker` |
| Variadic access | `AddInstrVastart`, `AddInstrVaarg` |
| Phi nodes | `AddInstrPhi`, `Incoming` |

The 96 original opcode constants are all retained (including `loadw`), with ABI-only type constants added. Every mnemonic has a dedicated method on `ObjBlock`; these append the same `ObjQbeInstr` nodes and are serialized by the existing visitor. The generic builders remain available as a low-level escape hatch. For data strings, Go string bytes are escaped for assembler-compatible QBE syntax; `AddCString` appends a NUL explicitly. Use `Const(uint32(bits))` or `Const(uint64(bits))` for exact floating-point bit payloads; finite Go floating-point values normally render with `s_` or `d_`, and non-finite values render as integer bit patterns.

## Object references: declare once, reuse everywhere

Reference positions now accept the actual QBE object, not just its name. For
example, an allocation destination and its later uses can share one temporary:

```go
ptr := q.Temp("ptr")
value := q.Temp("value")
entry := q.NewQbeBlockBuilder(nil, "entry").
    AddInstrAlloc8(ptr, q.Const(8)).
    AddInstrStorew(q.Const(42), ptr).
    AddInstrLoadw(value, ptr).
    AddInstrRet(value)
```

Control-flow targets can be `*ObjBlock` objects or explicit `q.Label(...)`
values. Declare all needed blocks before wiring forward edges. Their contents
can be filled in afterwards, even when blocks refer back to each other:

```go
block := func(name string) *q.ObjBlock { return q.NewQbeBlockBuilder(nil, name) }
w := s.QBE_TYPE_WORD
loop, step, end := block("loop"), block("step"), block("end")
start := block("start").AddInstrJmp(loop)
i, next, done := q.Temp("i"), q.Temp("next"), q.Temp("done")

loop.AddInstrPhi(i, w, q.Incoming(start, q.Const(0)), q.Incoming(step, next)).
    AddInstrCeqw(done, w, i, q.Const(15)).
    AddInstrJnz(done, end, step)
step.AddInstrAdd(next, w, i, q.Const(1)).AddInstrJmp(loop)
end.AddInstrRet(i)

fn := q.NewQbeFunctionBuilder(nil, "count", w).
    AddBlock(start).AddBlock(loop).AddBlock(step).AddBlock(end)
```

Only references are rendered at use sites: `@loop`, `%i`, `$fn`, `:pair`,
not the entire referred definition. The visitor still emits each definition
only where it was added. The order of `AddBlock` and `AddDefinition` calls
controls the output order, not the order of object creation. You can have
recursive calls and cyclic control flow without recursive visitor traversal.

| Reference position | Accepted forms |
| --- | --- |
| Instruction destination, `Assign`, `AddParam`, `AddEnvParam` | `Temp`, `Param` / `*Param`, result-bearing `*ObjQbeInstr`, or plain name string (`TemporaryRef`) |
| `AddInstrJmp`, `AddInstrJnz`, `Incoming`, `AddIncoming`, `Jump`, `Branch` | `*ObjBlock`, `Label`, or plain label string (`BlockRef`) |
| `AddInstrCall`, `AddInstrCallVoid`, `NewQbeCallBuilder` (and indirect aliases) | `*ObjQbeFunction`, `Global`, function pointer `Temp` / `Param` / result instruction, other valid address values, or plain global name string (`CalleeRef`) |
| Regular operands, call arguments, return values, phi values | `Const`, `Temp`, `Global`, `*ObjQbeData`, `*ObjQbeFunction`, `Param`, result-bearing `*ObjQbeInstr`, or a custom `QbeElement` |
| `DataSymbol` | Data or function object, unmodified `Global`, or global name string (`GlobalRef`) |
| `DataValue`, `AddValues` | `Const`, static global symbol, data/function object (not dynamic symbols or temporaries) |
| Aggregate members, function return and parameter ABI types, call return and argument ABI types | Existing `statics.T_QBE_TYPE`, or `*ObjQbeType` for aggregates (`TypeRef`) |

Names are still strings when first declaring a definition, or when constructing
`Temp`, `Global` and `Label`. For numeric values use `Const(...)`; the existing
`QbeElement` operand API is preserved, rather than interpreting arbitrary
strings as operands. Ordinary result types remain the concrete
`statics.T_QBE_TYPE` because aggregates are not legal ordinary result types.

The named reference aliases (`TemporaryRef`, `BlockRef`, `CalleeRef`,
`GlobalRef`, `TypeRef`) accept `any` and use centralized Go type switches and
sigil checks. This is intentional: Go methods cannot overload a parameter
with both a built-in `string` and object types. Legacy string-based calls still
work, but object-kind matching is runtime validation, not a compile-time
union type. Invalid combinations (e.g. a block as a destination, a temporary
as a jump target, a result-less instruction used as a value, or a typed nil)
panic before the fluent instruction is appended. The default visitor checks
reference kinds again when rendering. Custom `QbeElement` implementations
remain an escape hatch for operands. This is not full QBE type/SSA validation.

### Live references and renaming

Objects are kept by reference, not converted to detached name strings when
instructions are added. For example:

```go
ptr := q.Temp("ptr")
next := q.NewQbeBlockBuilder(nil, "next")
entry := q.NewQbeBlockBuilder(nil, "entry").
    AddInstrAlloc8(ptr, q.Const(8)).AddInstrJmp(next)
ptr.SetTemporary("buffer")
next.Label = "finish"
// entry.Build() now emits %buffer =l alloc8 8 and jmp @finish.
```

Rename temporaries and explicit labels with `SetTemporary` / `SetLabel`,
blocks via `Label`, and data, functions and aggregate types via `Name`.
Every reference to the same object follows the new name. Separately-created
objects with the same spelling are not interned or merged. Legacy string
references intentionally remain independent of object renames. Do not change
a reference's symbol kind after building, and avoid concurrent mutation
while visiting. Definition scopes and name collisions are still checked by QBE.

### Referencing functions, data and aggregate types

```go
pair := q.NewQbeTypeBuilder(nil, "pair").AddMember(s.QBE_TYPE_WORD, 2)
arg := q.Temp("arg")
identity := q.NewQbeFunctionBuilder(nil, "identity", pair).
    AddParam(pair, arg).
    AddBlock(q.NewQbeBlockBuilder(nil, "entry").Return(arg))
message := q.NewQbeDataBuilder(nil, "message").AddCString("hello")
address := q.NewQbeDataBuilder(nil, "address").
    AddField(s.QBE_TYPE_LONG, q.DataSymbol(message))
// Aggregate parameters are passed by pointer in QBE.
ptr, result := q.Temp("ptr"), q.Temp("result")
entry := q.NewQbeBlockBuilder(nil, "entry").
    AddInstrAlloc8(ptr, q.Const(8)).
    AddInstrStorel(q.Const(0), ptr).
    AddInstrCall(identity, result, pair, q.Arg(pair, ptr)).
    AddInstrRet(q.Const(0))
```

External functions need no definitions: create `printf := q.Global("printf")`
or keep the string form. Data definitions with `SetThreaded()` automatically
emit `thread $name` when used as function-body operands; thread-local and
extern symbols cannot be used as static initializers. A call still needs its
explicit ABI type and ordered typed arguments (including the variadic marker).

## Fluent instruction API

`block_instructions.go` implements 96 mnemonic-specific methods and three additional call variants. Every method returns `*ObjBlock`, so operations can be chained. The names follow `AddInstr` plus the mnemonic with its first letter capitalized (for example `AddInstrCultl`, `AddInstrLoadub`, `AddInstrVaarg`). Run `go doc ObjBlock` for the complete method list, or see [the signatures](block_instructions.go) directly.

The argument order is destination, result type (only if selectable), operands. For a call, the function name or pointer comes first. The destination is a `TemporaryRef` (prefer a shared `Temp` object); operands use `Const`, `Temp`, `Global`, a definition object or another valid `QbeElement`. The methods accept exactly the number of operands required by ordinary instructions. The result type is checked against the instruction's permitted types; fixed results are inferred (`alloc*` assumes a 64-bit target; `loadw` uses a word result). For signed or unsigned extension to a long use `AddInstrLoadsw` or `AddInstrLoaduw` instead of `AddInstrLoadw`.

```go
w, l := s.QBE_TYPE_WORD, s.QBE_TYPE_LONG
ptr, masked := q.Temp("ptr"), q.Temp("masked")
loaded, ok := q.Temp("loaded"), q.Temp("ok")
fflush, status := q.Global("fflush"), q.Temp("status")
block := q.NewQbeBlockBuilder(nil, "start").
    AddInstrAlloc8(ptr, q.Const(8)).
    AddInstrAnd(masked, w, q.Const(15), q.Const(7)).
    AddInstrStorew(masked, ptr).
    AddInstrLoadw(loaded, ptr).
    AddInstrCultw(ok, w, loaded, q.Const(10)).
    AddInstrCall(fflush, status, w, q.Arg(l, q.Const(0))).
    AddInstrRet(ok)
```

This produces:

```qbe
@start
    %ptr =l alloc8 8
    %masked =w and 15, 7
    storew %masked, %ptr
    %loaded =w loadw %ptr
    %ok =w cultw %loaded, 10
    %status =w call $fflush(l 0)
    ret %ok
```

| Operation | Signature (illustrative) |
| --- | --- |
| Arithmetic | `AddInstrAdd(dest, typ, lhs, rhs)`, `AddInstrNeg(dest, typ, value)` |
| Shift | `AddInstrShl(dest, typ, value, shift)` |
| Comparison | `AddInstrCeqw(dest, typ, lhs, rhs)`; result type is `w` or `l` |
| Allocation and fixed-type load | `AddInstrAlloc8(dest, size)`, `AddInstrLoadl(dest, address)` |
| Extending load | `AddInstrLoadub(dest, typ, address)` |
| Store | `AddInstrStorew(value, address)` (no result) |
| Memory copy | `AddInstrBlit(src, dst, byteCount)` (`uint32` constant) |
| Conversion | `AddInstrExtsw(dest, value)`, `AddInstrSwtof(dest, typ, value)` |
| Variadic access | `AddInstrVastart(list)`, `AddInstrVaarg(dest, typ, list)` |
| Phi | `AddInstrPhi(dest, typ, incoming...)` (at least one incoming pair) |
| Control flow | `AddInstrJmp(label)`, `AddInstrJnz(cond, yes, no)`, `AddInstrRet([value])`, `AddInstrHlt()` |

### Calls and phi nodes

Non-void calls require a destination and ABI return type, even if the result is unused. Void calls have their own method. The callee may be a function definition object, global symbol/name or pointer value; direct and indirect methods share the same type-matching implementation. Arguments retain their own ABI types and order; `VariadicMarker()` must be placed at the fixed/variadic boundary, and `EnvArg()` is optional and must be first.

```go
block := q.NewQbeBlockBuilder(nil, "calls")
printf, printed := q.Global("printf"), q.Temp("printed")
format := q.NewQbeDataBuilder(nil, "format").AddCString("%d")
block.AddInstrCall(printf, printed, w,
    q.Arg(l, format),
    q.VariadicMarker(),
    q.Arg(w, q.Temp("value")))

// A function pointer, with an environment parameter:
block.AddInstrCallIndirect(q.Temp("fn"), "result", w,
    q.EnvArg(q.Temp("context")), q.Arg(w, q.Const(5)))

// Only use Void for functions with no return value:
block.AddInstrCallVoid("cleanup")
block.AddInstrCallIndirectVoid(q.Temp("callback"))

// Phi must come before regular instructions in its block:
start := q.NewQbeBlockBuilder(nil, "start")
step := q.NewQbeBlockBuilder(nil, "step")
i, nextI := q.Temp("i"), q.Temp("next_i")
loop := q.NewQbeBlockBuilder(nil, "loop").
    AddInstrPhi(i, w,
        q.Incoming(start, q.Const(0)),
        q.Incoming(step, nextI))
```

Normal calls to all original builders (`AddInstr`, `NewQbeInstrBuilder`, `NewQbeCallBuilder`, `NewQbePhiBuilder`, etc.) still work with their legacy string arguments; the reference-aware signatures do change the exact method types. `Jump`, `Branch`, `Return`, and `Halt` delegate to their new `AddInstr*` counterparts. These are useful for dynamically chosen opcodes or existing code. As before, the library is not a full IL type checker: it does not infer operand types, enforce block termination or verify SSA or call signatures. QBE remains the authority for semantic validation. Invalid result types, empty result names, empty phi lists, and multi-value returns panic in the new API.

Example: defining an aggregate, a union, and an opaque type:

```go
module.AddType(q.NewQbeTypeBuilder(nil, "pair").
    AddMember(s.QBE_TYPE_WORD, 2)).
    AddType(q.NewQbeTypeBuilder(nil, "number").
        AddAlternative(q.Member(s.QBE_TYPE_WORD)).
        AddAlternative(q.Member(s.QBE_TYPE_DOUBLE))).
    AddType(q.NewQbeTypeBuilder(nil, "buffer").
        SetAlign(16).SetOpaque(64))
```

## Visitor pattern

The object tree stores components; the `VisQbeSsaGen` visitor is responsible for emitting text. `Build()` starts at the receiver with its configured visitor (or the default visitor), and that visitor dispatches child nodes through their `Accept()` method. The serializer itself does not mutate the tree or accumulate output between builds. With object references the model is now a graph rather than a strict tree: `ObjQbeReference` is an edge whose `Accept` dispatches a resolved value to `VisitValue`, not to the definition's visitor method. The existing `QbeVisitor` interface is unchanged. For custom visitors, `ObjQbeReference.Source()` exposes the referenced object and `Resolve()` exposes its current value. Use `ObjQbeInstr.DestinationName()` and `ResultType()`, `PhiIncoming.PredecessorName()`, `Param.ParameterName()` and `ABIType()`, `CallArg.ABIType()`, `ObjQbeFunction.ABIType()` and `TypeMember.MemberType()` rather than the old name/type snapshot fields (`Ident`, `IdentExtty`, `Label`, `Name`, `Type`, etc.) when you need current object references. Direct composite-literal users should use keyed fields; new fields were added to several public structs. Existing method-value assignments that require an exact string-parameter function signature must also be updated.

A different visitor can traverse the same tree. For example, embed the default visitor and override a method to collect metrics while retaining default rendering:

```go
type CountingVisitor struct {
    q.VisQbeSsaGen
    Instructions int
}

func (v *CountingVisitor) VisitInstr(node *q.ObjQbeInstr) []byte {
    v.Instructions++
    return v.VisQbeSsaGen.VisitInstr(node)
}

// In a function:
v := &CountingVisitor{}
v.Delegate = v // nested dispatch must reach the outer visitor
// Build using v, or use module.Accept(v).
```

`VisQbeSsaGen` retains the name of the original visitor, but it does not transform arbitrary code into SSA. It renders exactly what you build. Do not mix multiple visitors on children expecting them to override the root visitor: during a traversal the root visitor is deliberately used consistently.

## Development

Run `make` or `make help` from the repository root to list the available development commands.

| Command | Description |
| --- | --- |
| `make lint` | Run `golangci-lint` with a five-minute timeout. |
| `make sec-check` | Run static security analysis using `gosec`. |
| `make test` | Run all Go tests. |
| `make test-native` | Run all tests, requiring the native QBE integration test to execute. |
| `make docs` | Generate Markdown API documentation in `build/docs/API.md`. |
| `make help` | Display available commands. |

### Testing

```sh
make test
make test-native
```

The equivalent Go commands are:

```sh
go test ./...
go vet ./...
REQUIRE_QBE=1 go test -count=1 -v ./...
```

The library tests cover constants, symbols, string escaping, definitions and linkage, all 96 opcode spellings in both the original and fluent APIs, selectable result types, special instruction formatting, fluent chaining, reference-kind validation, invalid and nil inputs, forward/backward jumps and phi edges, live renaming, recursive calls, cycle-safe visitor traversal and deterministic emission.

The native integration test, `TestQBENativeFeatures`, generates a representative module and invokes QBE to compile it to assembly. It exercises aggregate types, data, memory operations, conversions and variadic calls. It does not link or execute a native binary. By default, the test is skipped when `qbe` is not installed; `REQUIRE_QBE=1` makes a missing QBE executable a test failure.

### API documentation

```sh
make docs
```

The documentation target uses Go's built-in `go doc -all` command to document all library packages, including `golibqbe` and `golibqbe/statics`. The generated Markdown file is available at `build/docs/API.md` and is also published with GitHub releases.

For quick reference, use `go doc ObjBlock` or `go doc -all .` from the repository root.

## Design notes and limitations

- This is a text-generation API, not a QBE parser, optimizer, native backend, or complete IL verifier. Use QBE to check instruction types, arity, control-flow validity, aggregate layout, symbol resolution, and SSA invariants. Builders perform some local misuse checks and may panic on invalid API use; they do not guarantee that all combinations of fields or operands generate valid QBE.
- Names must be legal QBE identifiers; names, custom opcode strings and public fields are trusted inputs, not sanitized user input. Experimental debug directives and implementation-only instructions outside the linked documented instruction index are not modeled.
- The original serializer incorrectly put a type prefix on integer constants, appended a colon to block labels, and allowed assigning to globals. Those are corrected. The original global assignment method is deprecated and panics; use `store*` with a global address or assign to a temporary. `SetIdent` still means a global; use `SetTemporary` for `%` operands.
- The root is an importable library package (`golibqbe`), not an executable. Create your own Go application to use the API. The minimum Go version declared in `go.mod` is 1.23.0.
