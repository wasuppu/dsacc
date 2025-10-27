package disjsets

const NumSets = 128

type DisjSet [NumSets + 1]int

func New() *DisjSet {
	return &DisjSet{}
}

/*
// SlowAlg
func (s *DisjSet) SetUnion(root1, root2 int) {
	s[root2] = root1
}

func (s *DisjSet) Find(x int) int {
	if s[x] <= 0 {
		return x
	} else {
		return s.Find(s[x])
	}
}
*/

func (s *DisjSet) SetUnion(root1, root2 int) {
	if s[root2] < s[root1] {
		s[root1] = s[root2]
	} else {
		if s[root1] == s[root2] {
			s[root1]--
		}
		s[root2] = root1
	}
}

func (s *DisjSet) Find(x int) int {
	if s[x] <= 0 {
		return x
	} else {
		s[x] = s.Find(s[x])
		return s[x]
	}
}
