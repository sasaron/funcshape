package report

type list struct {
	head, tail *item
	n          int
}

type item struct{ next *item }

func (l *list) push(it *item) {
	if l.tail == nil { // want `^every branch of the if ends in the same statement; move it after the if$`
		l.head = it
		l.tail = it
	} else {
		l.tail.next = it
		l.tail = it
	}
}

func chain(l *list, n int) {
	if n < 0 { // want `every branch of the if ends in the same 2 statements; move them after the if`
		n = -n
		l.n += n
		done(l)
	} else if n == 0 {
		n = 1
		l.n += n
		done(l)
	} else {
		l.n += n
		done(l)
	}
}

func done(*list) {}

func expression(l *list, n int) {
	switch n { // want `^every branch of the switch ends in the same statement; move it after the switch$`
	case 0:
		l.head = nil
		l.n++
	case 1:
		for range n {
			break
		}
		l.n++
	default:
		l.n++
	}
}

func typed(l *list, v any) {
	switch v := v.(type) { // want `every branch of the switch ends in the same statement`
	case int:
		l.n = v
		done(l)
	default:
		l.n = 0
		done(l)
	}
}

func insideLiteral(l *list) func(bool) {
	return func(ok bool) {
		if ok { // want `every branch of the if ends in the same statement`
			l.n = 1
			done(l)
		} else {
			l.n = 2
			done(l)
		}
	}
}
