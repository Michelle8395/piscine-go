package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushFront(l *List, data interface{}) {
	newNode := &NodeL{Data: data}

	if l.Head == nil {

		l.Head = newNode
		l.Tail = newNode
	} else {

		newNode.Next = l.Head
		l.Head = newNode
	}
}
