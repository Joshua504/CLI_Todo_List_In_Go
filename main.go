package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
type todo struct{
	title string
	completed bool
}

func main(){
	reader := bufio.NewReader(os.Stdin)
	var todoSlice []todo
	todoSlice = loadTodo()

	for {
		fmt.Print("............. CHOOSE FUNCTIONALITY ............. \n1. Add todo \n2. Complete todo \n3. Delete todo \n4. List todos \n5. Exit \n")
		userChoice, err := (reader.ReadString('\n'))
		handleError(err, "ERROR: not a number")

		trimChoice := strings.TrimSpace(userChoice)

		if trimChoice == "exit"{
			fmt.Println("EXITING PROGRAM .......")
			break
		}
		
		toDigit, err := strconv.Atoi(trimChoice)
		handleError(err, "ERROR: not a number")


		switch toDigit {
		case 1:
			todoSlice = addTodo(todoSlice, reader)
			fmt.Println("<<<<<<<<<<<< TODO ADDED >>>>>>>>>>>>")
		case 2:
			todoSlice = completeTodo(todoSlice, reader)
			fmt.Println("<<<<<<<<<<<< TODO COMPLETED >>>>>>>>>>>>")
		case 3:
			todoSlice = deleteTodo(todoSlice, reader)
			fmt.Println("<<<<<<<<<<<< DELETING COMPLETE >>>>>>>>>>>>")
		case 4:
			listTodo(todoSlice)
			fmt.Println("<<<<<<<<<<<< YOUR TODO LIST >>>>>>>>>>>>")
		case 5:
			saveTodos(todoSlice)
    		return
		}
	}
}

func addTodo(todoSlice []todo, reader *bufio.Reader) []todo {
	fmt.Print("Enter your TODO: ")		
	todoInput, err := (reader.ReadString('\n'))
	handleError(err, "ERROR: no input")

	trimTodo := strings.TrimSpace(todoInput)
	if trimTodo == ""{
		fmt.Println("ENTER TODO")
	}

	todoSlice = append(todoSlice, todo{title: trimTodo, completed: false})

	return todoSlice
}

func completeTodo(todoSlice []todo, reader *bufio.Reader) []todo{
	fmt.Println(".............CHOOSE FROM OPTIONS BELOW.............")
	displayTodos(todoSlice)

	fmt.Print("PICK COMPLETED TODO: ")		
	completeInput, err := (reader.ReadString('\n'))
	handleError(err, "ERROR: no input")
	trimcomplete := strings.TrimSpace(completeInput)
	if trimcomplete == ""{
		fmt.Println("ENTER TODO")
	}
	toDigit, err := strconv.Atoi(trimcomplete)
	handleError(err, "ERROR: not a number")

	if toDigit < 1 || toDigit > len(todoSlice) {
    fmt.Println("INVALID choice")
    return todoSlice
	}

	todoSlice[toDigit - 1].completed = true
	fmt.Println(trimcomplete)

	return todoSlice
}

func deleteTodo(todoSlice []todo, reader *bufio.Reader) []todo{
	fmt.Println(".............CHOOSE FROM OPTIONS BELOW.............")
	displayTodos(todoSlice)

	fmt.Print("DELETE A TODO: ")		
	deleteInput, err := (reader.ReadString('\n'))
	handleError(err, "ERROR: no input")
	trimcomplete := strings.TrimSpace(deleteInput)
	if trimcomplete == ""{
		fmt.Println("ENTER TODO")
	}
	toDigit, err := strconv.Atoi(trimcomplete)
	handleError(err, "ERROR: not a number")

	if toDigit < 1 || toDigit > len(todoSlice) {
    fmt.Println("INVALID choice")
    return todoSlice
	}

	todoSlice = append(todoSlice[:toDigit-1], todoSlice[toDigit:]...)
	return todoSlice
}

func listTodo(todoSlice []todo){
	fmt.Println(".............YOUR TODO LIST.............")
	displayTodos(todoSlice)	
}

func displayTodos(todoSlice []todo) {
	var builder strings.Builder

	for index, i := range todoSlice {

		status := "[ ]"

		if i.completed {
			status = "[✓]"
		}
		line := fmt.Sprintf("%d. %v %s\n", index+1, status, i.title)
		builder.WriteString(line)
	}
	fmt.Println(builder.String())
}


func saveTodos(todoSlice []todo){
	var builder strings.Builder
	for _, i := range todoSlice {
		line := fmt.Sprintf("%s,%v\n", i.title, i.completed)
		builder.WriteString(line)
	}
	todoList := builder.String()

	os.WriteFile("Todo.txt", []byte(todoList), 0644)
}

func loadTodo() []todo{
	var todoSlice []todo
	storedTodos, err := os.ReadFile("Todo.txt")
	if err != nil {
    	return todoSlice 
	}
	lines := strings.Split(string(storedTodos), "\n")

	for _, line := range lines {
		if line == "" {
        	continue 
    	}
		parts := strings.Split(line, ",")
		convertToBool, err := strconv.ParseBool(parts[1])
		if err != nil {
			fmt.Println("ERROR: not a BOOLEAN")
    		return todoSlice  
		}
		todoSlice = append(todoSlice, todo{title: parts[0], completed: convertToBool})
	}
	return todoSlice
}

func handleError(err error, str string) {
	if err != nil{
		fmt.Println(str)
	}
}