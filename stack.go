package main

type Stack struct {
	array []int
}

func NewStack() Stack {
	return Stack{}
}

func (s *Stack) Push(value int) {
	s.array = append(s.array, value)
}

func (s *Stack) Pop() {
	if len(s.array) == 0 {
		return
	}

	s.array = s.array[:len(s.array)-1]
}

func (s *Stack) Top() (int, bool) {
	if len(s.array) == 0 {
		return 0, false
	}

	return s.array[len(s.array)-1], true
}

func (s *Stack) Size() int {
	return len(s.array)
}
