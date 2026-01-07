package notetakingapp

import (
	"bufio"
	// "errors"
	"fmt"
	"os"
	"strings"

	"learngo/projects/notetakingapp/structnotes"
)

func Notes() {
	title:= getValues("Enter the note title: ")
	

	body := getValues("Enter the note: ")

	note, err := structnotes.New(title, body)
	if err != nil {
		printError(err)
		return
	}
    structnotes.Display(note.Title,note.Notes)
	err = note.Save()
	if err !=nil{
		return
	}
	
}

func getValues(prompt string) (string) {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin)
	text,err := reader.ReadString('\n')


	if err != nil {
		return ""

	}
	text = strings.TrimSuffix(text,"\n")
	text = strings.TrimSuffix(text,"\r")
	return text
}

func printError(err error) {
	fmt.Println(err)
	fmt.Println("Program stopped")
}

func printValues(note structnotes.Notes) {
	fmt.Printf("Title : %s\n", note.Title)
	fmt.Printf("Note  : %s\n", note.Notes)
}
