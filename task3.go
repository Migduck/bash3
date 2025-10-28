package main

type Stuck struct {
	List []int
}

func (p *Stuck) Pop() {
	p.List = p.List[0 : len(p.List)-1]
}

func (p *Stuck) Push(x ...int) {
	p.List = append(p.List, x...)
}

func (p Stuck) IsEmpty() bool {
	return len(p.List) == 0
}

func (p Stuck) Size() int {
	return len(p.List)
}

func (p *Stuck) Clear() {
	p.List = []int{}
}

func main() {
	lol := Stuck{[]int{1, 2, 3}} // -> [1 2 3]
	lol.Push(4, 5, 6, 9)         // -> {[1 2 3 4 5 6 9]}
	lol.IsEmpty()                // -> false
	lol.Size()                   // -> 7
	lol.Clear()                  // -> Изменит изначальный стэк на пустой
}
