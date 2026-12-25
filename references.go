package golibqbe

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/Orphoros/GoLibQBE/statics"
)

// TemporaryRef accepts an unprefixed name, Temp(...), a parameter, or an instruction with
// a result. The builder checks the kind at runtime (including nil and sigil).
// Prefer a Temp object reused for its definition and all its uses.
type TemporaryRef = any

// BlockRef accepts a *ObjBlock, Label(...) or an unprefixed label string.
type BlockRef = any

// CalleeRef accepts a *ObjQbeFunction, a global/temporary value, a result
// instruction, a data address, a constant address, or a global name string.
type CalleeRef = any

// GlobalRef accepts a function, data definition, global value or global name.
type GlobalRef = any

// TypeRef accepts a statics.T_QBE_TYPE or an aggregate *ObjQbeType where
// aggregate types are permitted. An untyped string spelling also works.
type TypeRef = any

type refRole string

const (
	temporaryRole refRole = "temporary"
	blockRole     refRole = "block label"
	calleeRole    refRole = "callee"
	operandRole   refRole = "operand"
	globalRole    refRole = "static global"
	staticRole    refRole = "static initializer"
)

// ObjQbeReference is an edge, not a definition. A reference never traverses
// the target's body, which permits forward, backward and recursive references.
type ObjQbeReference struct {
	source any
	role   refRole
}

func (r *ObjQbeReference) Accept(v QbeVisitor) []byte { return r.Resolve().Accept(v) }

// Source returns the object referred to, for custom visitors and analyses.
func (r *ObjQbeReference) Source() any { return r.source }

// Resolve returns the value node representing this reference at this instant.
func (r *ObjQbeReference) Resolve() QbeElement { return resolveReference(r.source, r.role) }

func badRef(role refRole, source any) {
	if v, ok := source.(*ObjQbeValue); ok && v != nil {
		if v.Ident != nil {
			panic(fmt.Sprintf("golibqbe: expected %s reference, got value %s%s", role, v.Sigil, *v.Ident))
		}
		panic(fmt.Sprintf("golibqbe: expected %s reference, got constant or empty value", role))
	}
	panic(fmt.Sprintf("golibqbe: expected %s reference, got %T", role, source))
}
func requireNonNil(role refRole, source any) {
	if source == nil {
		badRef(role, source)
	}
	v := reflect.ValueOf(source)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Map, reflect.Slice, reflect.Func, reflect.Chan:
		if v.IsNil() {
			badRef(role, source)
		}
	}
}
func requireName(name string) string {
	if name == "" || strings.ContainsAny(name[:1], "%@$:") {
		panic("golibqbe: expected a nonempty identifier without a sigil")
	}
	return name
}

func resolveReference(source any, role refRole) QbeElement {
	return resolveReferencePath(source, role, nil)
}

// Track chains of result/parameter references independently of CFG edges.
// A control-flow cycle is fine; a temporary whose name depends on itself is not.
func resolveReferencePath(source any, role refRole, path map[any]bool) QbeElement {
	requireNonNil(role, source)
	switch source.(type) {
	case *ObjQbeInstr, *Param, *ObjQbeReference:
		if path == nil {
			path = make(map[any]bool)
		}
		if path[source] {
			panic("golibqbe: cyclic symbol reference")
		}
		path[source] = true
		defer delete(path, source)
	}
	var v *ObjQbeValue
	switch x := source.(type) {
	case string:
		switch role {
		case temporaryRole:
			v = Temp(x)
		case blockRole:
			v = Label(x)
		case calleeRole, globalRole:
			v = Global(x)
		default:
			badRef(role, source)
		}
	case *ObjQbeValue:
		v = x
	case *ObjBlock:
		v = Label(x.Label)
	case *ObjQbeFunction:
		v = Global(x.Name)
	case *ObjQbeData:
		v = Global(x.Name)
		if x.Linkage.ThreadLocal {
			v.SetThreaded()
		}
	case *ObjQbeInstr:
		if x.Destination != nil {
			v = resolveReferencePath(x.Destination, temporaryRole, path).(*ObjQbeValue)
		} else if x.Ident != nil {
			v = Temp(*x.Ident)
		} else {
			panic("golibqbe: instruction has no result temporary")
		}
	case Param:
		if x.Variadic {
			panic("golibqbe: variadic marker has no temporary")
		}
		if x.Temporary != nil {
			v = resolveReferencePath(x.Temporary, temporaryRole, path).(*ObjQbeValue)
		} else {
			v = Temp(x.Name)
		}
	case *Param:
		return resolveReferencePath(*x, role, path)
	case *ObjQbeReference:
		return resolveReferencePath(x.source, role, path)
	case *ObjQbeType, *ObjQbeModule, *ObjQbeComment:
		badRef(role, source)
	case QbeElement:
		// Custom operand nodes are supported as an explicit escape hatch.
		if role == operandRole || role == calleeRole || role == staticRole {
			return x
		}
		badRef(role, source)
	default:
		badRef(role, source)
	}
	if v == nil {
		badRef(role, source)
	}
	if v.Ident == nil {
		if v.Constant == nil || (role != operandRole && role != staticRole && role != calleeRole) {
			badRef(role, source)
		}
		return v
	}
	requireName(*v.Ident)
	sigil := v.Sigil
	if sigil == "" {
		sigil = statics.QBE_SIGIL_GLOBAL_VAR
	}
	temp := sigil == statics.QBE_SIGIL_FUNC_LABEL && !v.Threaded && !v.Extern
	label := sigil == statics.QBE_SIGIL_BLOCK_LABEL && !v.Threaded && !v.Extern
	global := sigil == statics.QBE_SIGIL_GLOBAL_VAR
	static := global && !v.Threaded && !v.Extern
	valid := false
	switch role {
	case temporaryRole:
		valid = temp
	case blockRole:
		valid = label
	case calleeRole, operandRole:
		valid = temp || global
	case globalRole, staticRole:
		valid = static
	}
	if !valid {
		badRef(role, source)
	}
	return v
}

func reference(source any, role refRole) QbeElement {
	resolved := resolveReference(source, role) // fail before appending nodes
	if _, ok := source.(string); ok {
		return resolved
	}
	if r, ok := source.(*ObjQbeReference); ok {
		return reference(r.source, role)
	}
	// Preserve direct custom operand nodes. Known nodes retain live identity.
	switch source.(type) {
	case *ObjBlock, *ObjQbeFunction, *ObjQbeData, *ObjQbeInstr, Param, *Param:
		return &ObjQbeReference{source, role}
	default:
		return resolved
	}
}
func referenceName(source any, role refRole) string {
	return *resolveReference(source, role).(*ObjQbeValue).Ident
}
func operand(source QbeElement) QbeElement { return reference(source, operandRole) }

func resolveType(source TypeRef) statics.T_QBE_TYPE {
	switch x := source.(type) {
	case statics.T_QBE_TYPE:
		return x
	case string:
		return statics.T_QBE_TYPE(x)
	case *ObjQbeType:
		if x != nil {
			return statics.AggregateType(requireName(x.Name))
		}
	}
	panic(fmt.Sprintf("golibqbe: expected QBE type or aggregate definition, got %T", source))
}
func typeSource(source TypeRef) *ObjQbeType {
	t, _ := source.(*ObjQbeType)
	return t
}
func currentType(fallback statics.T_QBE_TYPE, source *ObjQbeType) statics.T_QBE_TYPE {
	if source != nil {
		return resolveType(source)
	}
	return fallback
}

// Only ABI types can be used in calls and function signatures; env and void
// are permitted in their respective positions, not as ordinary values.
func requireABIType(source TypeRef, allowEnv, allowVoid bool) statics.T_QBE_TYPE {
	t := resolveType(source)
	if isCallABIType(t) || (allowEnv && t == statics.QBE_TYPE_ENV) || (allowVoid && t == statics.QBE_TYPE_VOID) {
		return t
	}
	panic("golibqbe: invalid ABI type: " + string(t))
}

func requireMemberType(source TypeRef) statics.T_QBE_TYPE {
	t := resolveType(source)
	if (len(t) == 1 && strings.Contains("wlsdbh", string(t))) || (len(t) > 1 && strings.HasPrefix(string(t), ":")) {
		return t
	}
	panic("golibqbe: invalid aggregate member type: " + string(t))
}
