package main

/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

type ListNode struct {
    Val int
    Next *ListNode
}

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    var dummy *ListNode
	var current *ListNode

	dummy = &ListNode{}
	current = dummy

	for list1 != nil && list2 != nil {
		if list1.Val < list2.Val {
			current.Next = list1
			list1 = list1.Next
		}else{
			current.Next = list2
			list2 = list2.Next
		}
		current = current.Next
	}

	if list1 != nil {
		current.Next = list1
	}

	if list2 != nil {
		current.Next = list2
	}

	return dummy.Next
}

func mergeTwoListsV2(list1 *ListNode, list2 *ListNode) *ListNode {
	if list1 == nil || list2 == nil {
		if list1 == nil {
			return list2
		}else{
			return list1
		}
	}

	if list2.Val < list1.Val {
		var tempNode *ListNode
		tempNode = list1
		list1 = list2 
		list2 = tempNode
	} 

	list1.Next = mergeTwoListsV2(list1.Next, list2)
	return list1
}

