package listops

// IntList is an abstraction of a list of integers which we can define methods on
type IntList []int

func (s IntList) Foldl(fn func(int, int) int, initial int) int {
	for _, elem := range s {
		initial = fn(initial, elem)
	}
	return initial
}

func (s IntList) Foldr(fn func(int, int) int, initial int) int {
	for i := s.Length()-1; i >= 0; i-- {
		initial = fn(s[i], initial)
	}
	return initial
}

func (s IntList) Filter(fn func(int) bool) IntList {
	res := make(IntList, s.Length())
	idx := 0
	for _, elem := range s {
		if fn(elem){
			res[idx] = elem
			idx+=1
		}
	}
	return res[:idx]
}

func (s IntList) Length() int {
	count := 0
	for range s {
		count+=1
	}
	return count
}

func (s IntList) Map(fn func(int) int) IntList {
	res := make(IntList, s.Length())
	for i, elem := range s {
		res[i] = fn(elem)
	}
	return res
}

func (s IntList) Reverse() IntList {
	length := s.Length()
	res := make(IntList, length)
	for i, elem := range s {
		res[length-i-1] = elem
	}
	return res
}

func (s IntList) Append(lst IntList) IntList {
	total := s.Length()+lst.Length()
	result := make(IntList, total, total)
	
	for i, elem := range s {
		result[i] = elem
	}
	for i, elem := range lst {
		result[s.Length()+i] = elem
	}
	return result
}

func (s IntList) Concat(lists []IntList) IntList {
	res := make(IntList, 0)
	for _, lst := range lists {
		res = res.Append(lst)
	}
	return res
}
