package main

//	type Person struct {
//		Id   int
//		Name string
//	}
//
//	func (p Person) UpdateName(name string) {
//		fmt.Printf("Здесь мы оперируем с переменной %v, и типа %T\n", p.Name, p)
//	}
//
//	func main() {
//		fmt.Println("21")
//		lol := Person{21, "John"}
//		lol.UpdateName("HUHUHUHU")
//		fmt.Printf("Здесь мы работаем с %v и типом %T\n", lol.Name, lol)
//	}

type Stack struct {
	List []int
}

func (p *Stack) Pop() {
	p.List = p.List[0 : len(p.List)-1]
}

func (p *Stack) Push(x ...int) {
	p.List = append(p.List, x...)
}

func (p Stack) IsEmpty() bool {
	return len(p.List) == 0
}

func (p Stack) Size() int {
	return len(p.List)
}

func (p *Stack) Clear() {
	p.List = []int{}
}

func main() {

}
