package students

import "fmt"

type Robin struct {
	name       string
	age        int
	codeLines  int
	bugs       int
	studyHours int
}

func (r *Robin) WritesCode() {
	r.codeLines += 15
	fmt.Println("Lines of code:", r.codeLines)
}

func (r *Robin) Study() {
	r.studyHours += 2
	fmt.Println("Study hours:", r.studyHours)
}

func (r *Robin) SubmitProject() {
	if r.bugs == 0 {
		fmt.Printf("%s's project submitted successfully!\n", r.name)
	} else {
		fmt.Printf("%s fixed bugs before submitting!\n", r.name)
	}
}

func (r *Robin) FixBugs() {
	r.bugs = 0
	fmt.Printf("%s fixed all bugs.\n", r.name)
}

func NewRobin(name string, age int) *Robin {
	return &Robin{
		name: name,
		age:  age,
	}
}
