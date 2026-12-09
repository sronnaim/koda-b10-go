package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/sronnaim/koda-b10-go/internal/minitask1"
	"github.com/sronnaim/koda-b10-go/internal/minitask10"
	"github.com/sronnaim/koda-b10-go/internal/minitask2"
	"github.com/sronnaim/koda-b10-go/internal/minitask3"
	"github.com/sronnaim/koda-b10-go/internal/minitask4"
	"github.com/sronnaim/koda-b10-go/internal/minitask5"
	"github.com/sronnaim/koda-b10-go/internal/minitask6"
	"github.com/sronnaim/koda-b10-go/internal/minitask7"
	"github.com/sronnaim/koda-b10-go/internal/minitask8"
	"github.com/sronnaim/koda-b10-go/internal/minitask9"
	"github.com/sronnaim/koda-b10-go/internal/utils"
)

func main() {
	s := bufio.NewScanner(os.Stdin)

	prompt := fmt.Sprintf("Available command:\n1 [Radius]\tPrints circle area and circumference\n2 [Level]\tPrints a triangle of n level\n3\t\tPrints scores\n4\t\tPrints profile\n5\t\tPrints search result\n6\t\tPrints ReadFile\n7\t\tPrints Person\n8\t\tPrints Payments\n9\t\tSimulate routine\n10\t\tSimulate whiteboard\nexit\t\tExits this program\nhelp\t\tPrints usage\n")

	for fmt.Printf(fmt.Sprintf("%s> ", prompt)); s.Scan(); fmt.Print("> ") {
		cmd, args := utils.ParseInput(s.Text())

		if cmd == "exit" {
			break
		}

		switch cmd {
		case "1":
			out, err := minitask1.HandleCircle(args)
			if err != nil {
				fmt.Println(err)
			}

			fmt.Println(out)
		case "2":
			out, err := minitask2.HandleTriangle(args)
			if err != nil {
				fmt.Println(err)
			}

			fmt.Println(out)
		case "3":
			minitask3.HandleInsert()
		case "4":
			minitask4.HandleProfile()
		case "5":
			minitask5.HandleSearch()
		case "6":
			minitask6.HandleReadFile()
		case "7":
			minitask7.HandlePerson()
		case "8":
			minitask8.HandlePayment()
		case "9":
			minitask9.HandleRoutine()
		case "10":
			minitask10.HandleWhiteboard()
		case "help":
			fmt.Printf(prompt)
		default:
			fmt.Println("Unkown command")
		}
	}

	fmt.Println("Exiting program...")
}
