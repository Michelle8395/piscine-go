package piscine

func ListReverse(l *List) {
    var prev *NodeL = nil
    current := l.Head
    l.Tail = l.Head  

    for current != nil {
        nextNode := current.Next
        current.Next = prev
        prev = current
        current = nextNode
    }

    l.Head = prev  
}
