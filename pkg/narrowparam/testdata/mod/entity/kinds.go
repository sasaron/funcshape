package entity

import "example.com/mod/entity/internal/z"

type kind int

type Item struct {
	ID   string
	Kind kind
	Z    z.T
	Note string
}
