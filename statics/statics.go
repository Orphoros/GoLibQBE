package statics

type T_QBE_IR string

type T_QBE_SIGIL T_QBE_IR

const (
	QBE_SIGIL_BLOCK_LABEL T_QBE_SIGIL = "@"
	QBE_SIGIL_FUNC_LABEL  T_QBE_SIGIL = "%"
	QBE_SIGIL_GLOBAL_VAR  T_QBE_SIGIL = "$"
	QBE_SIGIL_USER_DEF    T_QBE_SIGIL = ":"
)

type T_QBE_TYPE T_QBE_IR

const (
	QBE_TYPE_WORD   T_QBE_TYPE = "w"
	QBE_TYPE_LONG   T_QBE_TYPE = "l"
	QBE_TYPE_SINGLE T_QBE_TYPE = "s"
	QBE_TYPE_DOUBLE T_QBE_TYPE = "d"
	QBE_TYPE_BYTE   T_QBE_TYPE = "b"
	QBE_TYPE_HALF   T_QBE_TYPE = "h"
)

type T_QBE_LINKAGE T_QBE_IR

const (
	QBE_LINKAGE_EXPORT  T_QBE_LINKAGE = "export"
	QBE_LINKAGE_THREAD  T_QBE_LINKAGE = "thread"
	QBE_LINKAGE_SECTION T_QBE_LINKAGE = "section"
)

type T_QBE_DEFINITIONS T_QBE_IR

const (
	QBE_DEFINITIONS_TYPE  T_QBE_DEFINITIONS = "type"
	QBE_DEFINITIONS_ALIGN T_QBE_DEFINITIONS = "align"
	QBE_DEFINITIONS_DATA  T_QBE_DEFINITIONS = "data"
	QBE_DEFINITIONS_FUNC  T_QBE_DEFINITIONS = "function"
)

type T_QBE_INST T_QBE_IR

const (
	QBE_INST_ADD     T_QBE_INST = "add"
	QBE_INST_AND     T_QBE_INST = "and"
	QBE_INST_DIV     T_QBE_INST = "div"
	QBE_INST_MUL     T_QBE_INST = "mul"
	QBE_INST_NEG     T_QBE_INST = "neg"
	QBE_INST_OR      T_QBE_INST = "or"
	QBE_INST_REM     T_QBE_INST = "rem"
	QBE_INST_SAR     T_QBE_INST = "sar"
	QBE_INST_SHL     T_QBE_INST = "shl"
	QBE_INST_SHR     T_QBE_INST = "shr"
	QBE_INST_SUB     T_QBE_INST = "sub"
	QBE_INST_UDIV    T_QBE_INST = "udiv"
	QBE_INST_UREM    T_QBE_INST = "urem"
	QBE_INST_XOR     T_QBE_INST = "xor"
	QBE_INST_ALLOC16 T_QBE_INST = "alloc16"
	QBE_INST_ALLOC4  T_QBE_INST = "alloc4"
	QBE_INST_ALLOC8  T_QBE_INST = "alloc8"
	QBE_INST_BLIT    T_QBE_INST = "blit"
	QBE_INST_LOADD   T_QBE_INST = "loadd"
	QBE_INST_LOADL   T_QBE_INST = "loadl"
	QBE_INST_LOADS   T_QBE_INST = "loads"
	QBE_INST_LOADSB  T_QBE_INST = "loadsb"
	QBE_INST_LOADSH  T_QBE_INST = "loadsh"
	QBE_INST_LOADSW  T_QBE_INST = "loadsw"
	QBE_INST_LOADUB  T_QBE_INST = "loadub"
	QBE_INST_LOADUH  T_QBE_INST = "loaduh"
	QBE_INST_LOADUW  T_QBE_INST = "loaduw"
	QBE_INST_LOADW   T_QBE_INST = "loadw"
	QBE_INST_STOREB  T_QBE_INST = "storeb"
	QBE_INST_STORED  T_QBE_INST = "stored"
	QBE_INST_STOREH  T_QBE_INST = "storeh"
	QBE_INST_STOREL  T_QBE_INST = "storel"
	QBE_INST_STORES  T_QBE_INST = "stores"
	QBE_INST_STOREW  T_QBE_INST = "storew"
	QBE_INST_CEQD    T_QBE_INST = "ceqd"
	QBE_INST_CEQL    T_QBE_INST = "ceql"
	QBE_INST_CEQS    T_QBE_INST = "ceqs"
	QBE_INST_CEQW    T_QBE_INST = "ceqw"
	QBE_INST_CGED    T_QBE_INST = "cged"
	QBE_INST_CGES    T_QBE_INST = "cges"
	QBE_INST_CGTD    T_QBE_INST = "cgtd"
	QBE_INST_CGTS    T_QBE_INST = "cgts"
	QBE_INST_CLED    T_QBE_INST = "cled"
	QBE_INST_CLES    T_QBE_INST = "cles"
	QBE_INST_CLTD    T_QBE_INST = "cltd"
	QBE_INST_CLTS    T_QBE_INST = "clts"
	QBE_INST_CNED    T_QBE_INST = "cned"
	QBE_INST_CNEL    T_QBE_INST = "cnel"
	QBE_INST_CNES    T_QBE_INST = "cnes"
	QBE_INST_CNEW    T_QBE_INST = "cnew"
	QBE_INST_COD     T_QBE_INST = "cod"
	QBE_INST_COS     T_QBE_INST = "cos"
	QBE_INST_CSGEL   T_QBE_INST = "csgel"
	QBE_INST_CSGEW   T_QBE_INST = "csgew"
	QBE_INST_CSGTL   T_QBE_INST = "csgtl"
	QBE_INST_CSGTW   T_QBE_INST = "csgtw"
	QBE_INST_CSLEL   T_QBE_INST = "cslel"
	QBE_INST_CSLEW   T_QBE_INST = "cslew"
	QBE_INST_CSLTL   T_QBE_INST = "csltl"
	QBE_INST_CSLTW   T_QBE_INST = "csltw"
	QBE_INST_CUGEL   T_QBE_INST = "cugel"
	QBE_INST_CUGEW   T_QBE_INST = "cugew"
	QBE_INST_CUGTL   T_QBE_INST = "cugtl"
	QBE_INST_CUGTW   T_QBE_INST = "cugtw"
	QBE_INST_CULEL   T_QBE_INST = "culel"
	QBE_INST_CULEW   T_QBE_INST = "culew"
	QBE_INST_CULTL   T_QBE_INST = "cultl"
	QBE_INST_CULTW   T_QBE_INST = "cultw"
	QBE_INST_CUOD    T_QBE_INST = "cuod"
	QBE_INST_CUOS    T_QBE_INST = "cuos"
	QBE_INST_DTOSI   T_QBE_INST = "dtosi"
	QBE_INST_DTOUI   T_QBE_INST = "dtoui"
	QBE_INST_EXTS    T_QBE_INST = "exts"
	QBE_INST_EXTSB   T_QBE_INST = "extsb"
	QBE_INST_EXTSH   T_QBE_INST = "extsh"
	QBE_INST_EXTSW   T_QBE_INST = "extsw"
	QBE_INST_EXTUB   T_QBE_INST = "extub"
	QBE_INST_EXTUH   T_QBE_INST = "extuh"
	QBE_INST_EXTUW   T_QBE_INST = "extuw"
	QBE_INST_SLTOF   T_QBE_INST = "sltof"
	QBE_INST_ULTOF   T_QBE_INST = "ultof"
	QBE_INST_STOSI   T_QBE_INST = "stosi"
	QBE_INST_STOUI   T_QBE_INST = "stoui"
	QBE_INST_SWTOF   T_QBE_INST = "swtof"
	QBE_INST_UWTOF   T_QBE_INST = "uwtof"
	QBE_INST_TRUNCD  T_QBE_INST = "truncd"
	QBE_INST_CAST    T_QBE_INST = "cast"
	QBE_INST_COPY    T_QBE_INST = "copy"
	QBE_INST_CALL    T_QBE_INST = "call"
	QBE_INST_VASTART T_QBE_INST = "vastart"
	QBE_INST_VAARG   T_QBE_INST = "vaarg"
	QBE_INST_PHI     T_QBE_INST = "phi"
	QBE_INST_HLT     T_QBE_INST = "hlt"
	QBE_INST_JMP     T_QBE_INST = "jmp"
	QBE_INST_JNZ     T_QBE_INST = "jnz"
	QBE_INST_RET     T_QBE_INST = "ret"
)

// ABI-only types, plus the empty function return type and zero-fill data type.
const (
	QBE_TYPE_VOID          T_QBE_TYPE = ""
	QBE_TYPE_SIGNED_BYTE   T_QBE_TYPE = "sb"
	QBE_TYPE_UNSIGNED_BYTE T_QBE_TYPE = "ub"
	QBE_TYPE_SIGNED_HALF   T_QBE_TYPE = "sh"
	QBE_TYPE_UNSIGNED_HALF T_QBE_TYPE = "uh"
	QBE_TYPE_ENV           T_QBE_TYPE = "env"
	QBE_TYPE_ZERO          T_QBE_TYPE = "z"
)

const QBE_LINKAGE_EXTERN T_QBE_LINKAGE = "extern"

// AggregateType returns the ABI or member type for a named aggregate.
// Pass the name without its colon.
func AggregateType(name string) T_QBE_TYPE { return T_QBE_TYPE(":" + name) }
