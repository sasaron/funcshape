package tests

type Order struct{ ID, Owner, Status, Note string }

type Tx struct{}

func (Tx) Begin()        {}
func (Tx) Insert(string) {}
func (Tx) Commit()       {}

func audit(string) {}
