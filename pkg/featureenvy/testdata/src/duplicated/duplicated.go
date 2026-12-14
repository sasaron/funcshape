// Package duplicated converts one type into others of its package, once or more than once.
package duplicated

// Line is a line of an order.
type Line struct {
	SKU      string
	Quantity int
	Price    int
	Gift     bool
	Note     string
}

// Item is the line once it is placed.
type Item struct {
	SKU      string
	Quantity int
	Price    int
	Gift     bool
	Note     string
	ID       int
}

// Row is a line of an export.
type Row struct {
	SKU      string
	Quantity int
	Price    int
	Gift     bool
	Note     string
}

// add builds an Item from the line, as split does again: reported with conversions off.
func add(items []Item, l Line) []Item { // want `add reads 5 fields of Line`
	return append(items, Item{SKU: l.SKU, Quantity: l.Quantity, Price: l.Price, Gift: l.Gift, Note: l.Note, ID: len(items)})
}

// split builds Items from the line too.
func split(l Line, n int) []Item { // want `split reads 5 fields of Line`
	out := make([]Item, 0, n)
	for i := range n {
		out = append(out, Item{SKU: l.SKU, Quantity: l.Quantity / n, Price: l.Price, Gift: l.Gift, Note: l.Note, ID: i})
	}
	return out
}

// export is the only conversion of a Line into a Row: skipped with conversions off.
func export(l Line) Row { // want `export reads 5 fields of Line`
	return Row{SKU: l.SKU, Quantity: l.Quantity, Price: l.Price, Gift: l.Gift, Note: l.Note}
}

// keys builds a key of its own type twice: a type declared in a function is not a conversion of the package.
func keys(lines []Line) map[string]bool { // want `keys reads 5 fields of Line`
	type key struct {
		sku, note string
		price     int
		gift      bool
	}
	seen := map[key]bool{}
	for _, l := range lines {
		seen[key{l.SKU, l.Note, l.Price, l.Gift}] = l.Quantity > 0
	}
	out := map[string]bool{}
	for _, l := range lines {
		if seen[key{l.SKU, l.Note, l.Price, l.Gift}] {
			out[l.SKU] = true
		}
	}
	return out
}
