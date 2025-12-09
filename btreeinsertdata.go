package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	if root == nil {
		return &TreeNode{Data: data}
	}

	curr := root

	for {
		if data < curr.Data {

			if curr.Left == nil {
				curr.Left = &TreeNode{
					Data:   data,
					Parent: curr,
				}
				return root
			}
			curr = curr.Left
		} else {

			if curr.Right == nil {
				curr.Right = &TreeNode{
					Data:   data,
					Parent: curr,
				}
				return root
			}
			curr = curr.Right
		}
	}
}
