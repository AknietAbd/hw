package students

import "fmt"

type Tedd struct {
	name       string
	age        int
	course     string
	codeLines  int
	studyHours int
}

func (t *Tedd) WritesCode() {
	t.codeLines += 5
	fmt.Println("Lines of code:", t.codeLines)
}

func (t *Tedd) Study() {
	t.studyHours += 2
	fmt.Println("Study hours:", t.studyHours)
}

func (t *Tedd) TakeExam() {
	fmt.Printf("%s passed the exam!\n", t.name)
}

func (t *Tedd) GetCertificate() {
	fmt.Printf("%s received a certificate by %s course!\n", t.name, t.course)
}

func NewTedd(name string, age int) *Tedd {
	return &Tedd{
		name: name,
		age:  age,
	}
}
