package piscine

// ListLast returns the data of the last element in the list.
// If the list is empty, it returns nil.
func ListLast(l *List) interface{} {
	if l.Head == nil { // if list is empty
		return nil
	}
	current := l.Head
	for current.Next != nil { // move to the last node
		current = current.Next
	}
	return current.Data
}
