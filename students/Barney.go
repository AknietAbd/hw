package students

import "fmt"

type Barney struct {
	name       string
	age        int
	isAbsent   bool
	codeLines  int
	studyHours int
}

func (b *Barney) WritesCode() {
	b.codeLines += 5
	fmt.Println("Lines of code:", b.codeLines)
}

func (b *Barney) Study() {
	b.studyHours += 2
	fmt.Println("Study hours:", b.studyHours)
}

func (b *Barney) SkipLesson() {
	if b.isAbsent == true {
		fmt.Printf("%s is skipped the lesson!\n", b.name)
	}
}

func (b *Barney) AskMentor() {
	fmt.Printf("%s asked the mentor for help.\n", b.name)
}

func NewBarney(name string, age int, isAbsent bool) *Barney {
	return &Barney{
		name:     name,
		age:      age,
		isAbsent: isAbsent,
	}
}
