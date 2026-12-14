package skip

import (
	"context"
	"strings"
	"sync"
	"time"
	"unsafe"
)

type Order struct {
	ID       string
	Owner    string
	Status   string
	Lines    []string
	internal string
}

type small struct{ A, B, C int }

// Every function below also touches five members of other types, so the share of Order or of the other
// struct stays under max-affinity and the condition named above each function is what leaves it out.
type Tx struct{}

func (Tx) Begin()        {}
func (Tx) Insert(string) {}
func (Tx) Commit()       {}

func audit(string) {}
func flush()       {}

// Reads two fields.
func twoFields(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID + o.Owner)
	tx.Commit()
	audit("")
	flush()
	flush2()
	flush3()
	flush4()
}

func flush2() {}
func flush3() {}
func flush4() {}

// Passes the whole value.
func passed(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID + describe(o))
	tx.Commit()
	audit("")
	flush()
}

func describe(o Order) string { return o.ID + o.Owner }

// Returns the whole value.
func returned(o Order) Order {
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("")
	flush()
	return o
}

func (o Order) Key() string { return o.ID + o.Owner }

// Calls a method on the value.
func method(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.Key())
	tx.Commit()
	audit("")
	flush()
}

// Writes a field by assignment.
func written(o Order) {
	o.Status = "done"
	var tx Tx
	tx.Begin()
	tx.Insert("")
	tx.Commit()
	audit("")
	flush()
}

// Writes a field as a range variable.
func rangeWrite(o Order, xs []string) {
	for _, o.Status = range xs {
	}
	var tx Tx
	tx.Begin()
	tx.Insert("")
	tx.Commit()
	audit("")
	flush()
}

type counter struct{ n int }

func (c *counter) inc() { c.n++ }

type Holder struct {
	C    counter
	A, B int
	D    string
}

// Calls a pointer method on a field.
func pointerMethod(h Holder) {
	h.C.inc()
	var tx Tx
	tx.Begin()
	tx.Insert("")
	tx.Commit()
	audit("")
	flush()
}

type Buffer struct {
	Buf  [4]byte
	A, B int
	C    string
}

// Slices an array field.
func fill(b Buffer, src []byte) {
	copy(b.Buf[:], src)
	var tx Tx
	tx.Begin()
	tx.Insert("")
	tx.Commit()
	audit("")
	flush()
}

// Passes a field to unsafe.Offsetof.
func offset(o Order) uintptr {
	var tx Tx
	tx.Begin()
	tx.Insert("")
	tx.Commit()
	audit("")
	flush()
	return unsafe.Offsetof(o.Status)
}

// Reads an unexported field.
func hidden(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.internal)
	tx.Commit()
	audit("")
	flush()
}

// A struct with fewer than min-fields fields.
func smallStruct(s small) {
	var tx Tx
	tx.Begin()
	tx.Insert(string(rune(s.A)))
	tx.Commit()
	audit("")
	flush()
}

// An exported function.
func Exported(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("")
	flush()
}

// Passed as a value: the receiving parameter fixes the signature.
func asValue(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("")
	flush()
}

func each(fn func(Order)) { fn(Order{}) }

func useAsValue() { each(asValue) }

type namer interface{ name(o Order) }

type impl struct{}

// Implements an interface.
func (impl) name(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("")
	flush()
}

var _ namer = impl{}

// A pointer: narrowing it moves the read to the caller.
func pointer(o *Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.Owner)
	tx.Commit()
	audit("")
	flush()
}

type Conf struct{ A, B, C, D string }

// Another build of platform, in skip_other.go, may use the value whole.
func platform(c Conf) {
	var tx Tx
	tx.Begin()
	tx.Insert(c.A)
	tx.Commit()
	audit("")
	flush()
}

// Exactly at max-affinity: one of four members is the Order's.
func atThreshold(o Order) {
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
}

// Besides the Order, only the standard library: the Order is all the function is about.
func onlyStandard(ctx context.Context, o Order) bool {
	select {
	case <-ctx.Done():
		return false
	default:
	}
	return time.Now().Format(time.RFC3339) != "" && strings.HasPrefix(o.ID, "x")
}

type store struct{ sync.Mutex }

// The promoted Lock and Unlock belong to sync.Mutex, which is not counted, so one of the four members
// counted is the Order's.
func (s *store) put(o Order) {
	s.Lock()
	defer s.Unlock()
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
}
