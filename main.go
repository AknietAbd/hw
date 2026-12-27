package main

import (
	"fmt"
	"hw/students"
)

func main() {
	robin := students.NewRobin("Robin", 26)
	tedd := students.NewTedd("Tedd", 27)
	barney := students.NewBarney("Barney", 29, true)

	var student []students.Students = []students.Students{
		robin,
		tedd,
		barney,
	}

	for _, s := range student {
		s.WritesCode()
		s.Study()
		fmt.Println()
	}
	robin.SubmitProject()
	robin.FixBugs()
	tedd.TakeExam()
	tedd.GetCertificate()
	barney.SkipLesson()
	barney.AskMentor()
}
