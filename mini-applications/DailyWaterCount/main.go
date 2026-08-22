package main

import "fmt"
import "time"

var waterCount map[string]int;

func init() {
	waterCount = map[string]int{}
}

func registerGlass() {
	waterCount[time.Now().Format("2006-01-02")]++
	fmt.Println("Event Registered")
	fmt.Println()
}

func printWaterCount() {
	fmt.Println("Water consumption data .....")
	for key,value := range waterCount{
		fmt.Println("Date: ", key, ",","Glass of Water Consumed: ", value)
	}
	fmt.Println()
}

func main() {
	fmt.Println("Glass of Water Counting App has started..........")
	fmt.Println("Press 1 to register another glass of water into the app")
	fmt.Println("Press 2 to see consumption history")
	fmt.Println("Press 3 to exit the app")
	fmt.Println()
	
	var choice int;
	var running bool = true
	for running {
		fmt.Print("Action> ")
		fmt.Scan(&choice)
		switch choice {
		case 1:
		 registerGlass()
		case 2:
			printWaterCount()
		case 3:
			running = false
		default:
			fmt.Println("Invalid Selection !!. Try Again...\n")
		}
	}
	
	fmt.Println("Exiting....")
	fmt.Println("Applicaton ended")
}