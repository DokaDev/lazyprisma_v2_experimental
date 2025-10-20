package main

// import (
// 	"bufio"
// 	"fmt"
// 	"log"
// 	"os"
// 	"strings"

// 	"lazyprisma/pkg/command/prisma"
// 	"lazyprisma/pkg/tui"
// )

// func main() {
// 	// Check Prisma status
// 	status := prisma.GetStatus()

// 	if !status.CLIAvailable {
// 		fmt.Println("Prisma CLI is not available!")
// 		fmt.Println("Please install Prisma first:")
// 		fmt.Println("  npm install -D prisma")
// 		os.Exit(1)
// 	}

// 	if !status.SchemaExists {
// 		if askForInit() {
// 			fmt.Println("\nInitializing Prisma...")
// 			initCmd := prisma.NewInitCommand()

// 			// Simple execution without context for init
// 			output, err := executePrismaCommand(initCmd)
// 			if err != nil {
// 				fmt.Printf("Error: %v\n", err)
// 				fmt.Println(output)
// 				os.Exit(1)
// 			}

// 			fmt.Println("Prisma initialized successfully!")
// 			fmt.Println(output)
// 			fmt.Println("\nPress Enter to continue...")
// 			bufio.NewReader(os.Stdin).ReadBytes('\n')

// 			// Recheck status
// 			status = prisma.GetStatus()
// 		} else {
// 			fmt.Println("\nSkipping Prisma initialization.")
// 			fmt.Println("You can initialize Prisma later by running: npx prisma init")
// 			os.Exit(0)
// 		}
// 	}

// 	// Start TUI
// 	app, err := tui.NewApp()
// 	if err != nil {
// 		log.Fatal(err)
// 	}

// 	// Get screen size for initial bounds calculation
// 	width, height := 80, 24 // Default fallback

// 	// Create and add screen
// 	screen := tui.NewScreen()
// 	screen.AddToApp(app, width, height)

// 	// Run TUI
// 	if err := app.Run(); err != nil {
// 		log.Fatal(err)
// 	}
// }

// func executePrismaCommand(cmd interface{}) (string, error) {
// 	// Simple command execution for init
// 	// This is a placeholder - implement actual execution
// 	return "Prisma initialized", nil
// }

// func askForInit() bool {
// 	fmt.Println("No Prisma schema detected.")
// 	fmt.Println("")
// 	fmt.Println("Would you like to initialize Prisma now?")
// 	fmt.Println("This will:")
// 	fmt.Println("  - Create prisma/schema.prisma")
// 	fmt.Println("  - Generate .env file with DATABASE_URL")
// 	fmt.Println("")
// 	fmt.Print("Initialize Prisma? [Y/n]: ")

// 	reader := bufio.NewReader(os.Stdin)
// 	input, err := reader.ReadString('\n')
// 	if err != nil {
// 		return false
// 	}

// 	input = strings.TrimSpace(strings.ToLower(input))
// 	return input == "" || input == "y" || input == "yes"
// }
