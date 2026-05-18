package main 
import(
	"encoding/json"
	"fmt"
	"os"
)

type Student struct{
	ID int `json:"id"`
	Name string `json:"name"`
	Age int `json:"age"`
	Grade float64 `json:"grade"`
	Passed bool `json:"passed"`
}

func main(){
	file, err := os.ReadFile("students.json")
	if err != nil{
		fmt.Println("Error with open file", err)
		return
	}

	student := []Student{}
	err = json.Unmarshal(file, &student)
	if err != nil{
		fmt.Println("Error with deserialisation")
	}
	fmt.Println(student)
	fmt.Println(len(student))
	sum := 0.0
	for _, v := range student{
		sum += v.Grade
	}
	fmt.Println(sum/float64(len(student)))

	for _, v := range student{
		if v.Passed == true{
			fmt.Println(v.Name)
		}
	}

	newStudent := Student{
		ID: 3,
		Name: "Sardor",
		Age: 23,
		Grade: 98.8,
		Passed: true,
	}
	student = append(student, newStudent)
	// fmt.Println(student)

	new, err := json.MarshalIndent(student, "", " ")
	if err != nil{
		fmt.Println("Error with serialisation", err)
		return
	}

	// fmt.Print(new)
	err = os.WriteFile("students.json", new, 0644)
	if err != nil{
		fmt.Println("Error with writefile" ,err)
		return
	}

	fmt.Println("Done")
}