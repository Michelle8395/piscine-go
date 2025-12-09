package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushBack(l *List, data interface{}) {
	newNode := &NodeL{Data: data}
	if l.Head == nil {
		l.Head = newNode
		l.Tail = newNode
		return
	}
	l.Tail.Next = newNode
	l.Tail = newNode
}

func ListRemoveIf(l *List, data_ref interface{}) {
	
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	
	if l.Head == nil {
		l.Tail = nil
		return
	}

	
	prev := l.Head
	current := l.Head.Next

	for current != nil {
		if current.Data == data_ref {
			prev.Next = current.Next
			if current.Next == nil {
				l.Tail = prev
			}
			current = prev.Next
		} else {
			prev = current
			current = current.Next
		}
	}
}
