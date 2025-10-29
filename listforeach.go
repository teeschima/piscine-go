package piscine

func ListForEach(l *List, f func(interface{})) {
	for node := l.Head; node != nil; node = node.Next {
		f(node.Data)
	}
}
