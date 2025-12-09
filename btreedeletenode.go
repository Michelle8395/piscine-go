package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}
	if data < root.Data {
		if root.Left == nil {
			root.Left = &TreeNode{Data: data, Parent: root}
		} else {
			BTreeInsertData(root.Left, data)
		}
	} else {
		if root.Right == nil {
			root.Right = &TreeNode{Data: data, Parent: root}
		} else {
			BTreeInsertData(root.Right, data)
		}
	}
	return root
}

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return nil
	}
	if elem == root.Data {
		return root
	} else if elem < root.Data {
		return BTreeSearchItem(root.Left, elem)
	} else {
		return BTreeSearchItem(root.Right, elem)
	}
}

func BTreeApplyInorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	BTreeApplyInorder(root.Left, f)
	f(root.Data)
	BTreeApplyInorder(root.Right, f)
}

func BTreeApplyPreorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	f(root.Data)
	BTreeApplyPreorder(root.Left, f)
	BTreeApplyPreorder(root.Right, f)
}

func BTreeApplyPostorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	BTreeApplyPostorder(root.Left, f)
	BTreeApplyPostorder(root.Right, f)
	f(root.Data)
}

func BTreeLevelCount(root *TreeNode) int {
	if root == nil {
		return 0
	}
	leftLevel := BTreeLevelCount(root.Left)
	rightLevel := BTreeLevelCount(root.Right)
	if leftLevel > rightLevel {
		return leftLevel + 1
	}
	return rightLevel + 1
}

func BTreeIsBinary(root *TreeNode) bool {
	var check func(n *TreeNode, min, max *string) bool
	check = func(n *TreeNode, min, max *string) bool {
		if n == nil {
			return true
		}
		if min != nil && n.Data <= *min {
			return false
		}
		if max != nil && n.Data >= *max {
			return false
		}
		return check(n.Left, min, &n.Data) && check(n.Right, &n.Data, max)
	}
	return check(root, nil, nil)
}

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if root == nil || node == nil {
		return root
	}
	var findMin func(n *TreeNode) *TreeNode
	findMin = func(n *TreeNode) *TreeNode {
		for n.Left != nil {
			n = n.Left
		}
		return n
	}
	if node.Data < root.Data {
		root.Left = BTreeDeleteNode(root.Left, node)
		if root.Left != nil {
			root.Left.Parent = root
		}
	} else if node.Data > root.Data {
		root.Right = BTreeDeleteNode(root.Right, node)
		if root.Right != nil {
			root.Right.Parent = root
		}
	} else {
		if node.Left == nil && node.Right == nil {
			return nil
		} else if node.Left == nil {
			node.Right.Parent = node.Parent
			return node.Right
		} else if node.Right == nil {
			node.Left.Parent = node.Parent
			return node.Left
		} else {
			successor := findMin(node.Right)
			node.Data = successor.Data
			node.Right = BTreeDeleteNode(node.Right, successor)
			if node.Right != nil {
				node.Right.Parent = node
			}
		}
	}
	return root
}

 
 