package use

import (
	"fmt"
	"net/url"

	"example.com/mod/a"
	"example.com/mod/b"
	"example.com/mod/entity"
)

func label(o entity.Order) { // want `label reads only Order.ID of the 4 fields of Order`
	var tx Tx
	tx.Begin()
	tx.Insert(o.ID)
	tx.Commit()
	audit("x")
}

// A struct of another module, such as the standard library's, is not checked.
func host(u url.URL) string {
	return u.Host
}

// The narrowed type would be unexported, or in an internal package use cannot import.
func kindOf(i entity.Item) {
	var tx Tx
	tx.Begin()
	tx.Insert(fmt.Sprint(i.Kind))
	tx.Commit()
	audit("x")
}

func zOf(i entity.Item) {
	var tx Tx
	tx.Begin()
	tx.Insert(fmt.Sprint(i.Z.V))
	tx.Commit()
	audit("x")
}

func note(i entity.Item) { // want `note reads only Item.Note of the 4 fields of Item`
	var tx Tx
	tx.Begin()
	tx.Insert(i.Note)
	tx.Commit()
	audit("x")
}

type Tx struct{}

func (Tx) Begin()        {}
func (Tx) Insert(string) {}
func (Tx) Commit()       {}

func audit(string) {}

// Two types named Order: each is half of what the function touches.
func both(o a.Order, d b.Order) string { return o.ID + d.ID }
