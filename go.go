package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Employee struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Role   string  `json:"role"`
	Salary float64 `json:"salary"`
}

const fileName = "employees.json"

func loadEmployees() []Employee {
	file, err := os.ReadFile(fileName)
	if err != nil {
		return []Employee{}
	}
	var employees []Employee
	json.Unmarshal(file, &employees)
	return employees
}

func saveEmployees(employees []Employee) {
	data, _ := json.MarshalIndent(employees, "", "  ")
	os.WriteFile(fileName, data, 0644)
}

func addEmployee(employees *[]Employee) {
	var emp Employee
	fmt.Print("ID: ")
	fmt.Scan(&emp.ID)
	fmt.Print("Name: ")
	fmt.Scan(&emp.Name)
	fmt.Print("Role: ")
	fmt.Scan(&emp.Role)
	fmt.Print("Salary: ")
	fmt.Scan(&emp.Salary)

	*employees = append(*employees, emp)
	saveEmployees(*employees)
	fmt.Println("✅ Employee Added")
}

func viewEmployees(employees []Employee) {
	if len(employees) == 0 {
		fmt.Println("No employees found.")
		return
	}
	for _, e := range employees {
		fmt.Printf("%s | %s | %s | ₹%.2f\n", e.ID, e.Name, e.Role, e.Salary)
	}
}

func searchEmployee(employees []Employee) {
	var id string
	fmt.Print("Enter ID: ")
	fmt.Scan(&id)

	for _, e := range employees {
		if e.ID == id {
			fmt.Println(e)
			return
		}
	}
	fmt.Println("❌ Employee Not Found")
}

func updateEmployee(employees *[]Employee) {
	var id string
	fmt.Print("Enter ID to Update: ")
	fmt.Scan(&id)

	for i, e := range *employees {
		if e.ID == id {
			fmt.Print("New Name: ")
			fmt.Scan(&(*employees)[i].Name)
			fmt.Print("New Role: ")
			fmt.Scan(&(*employees)[i].Role)
			fmt.Print("New Salary: ")
			fmt.Scan(&(*employees)[i].Salary)

			saveEmployees(*employees)
			fmt.Println("🔁 Employee Updated")
			return
		}
	}
	fmt.Println("❌ Employee Not Found")
}

func deleteEmployee(employees *[]Employee) {
	var id string
	fmt.Print("Enter ID to Delete: ")
	fmt.Scan(&id)

	for i, e := range *employees {
		if e.ID == id {
			*employees = append((*employees)[:i], (*employees)[i+1:]...)
			saveEmployees(*employees)
			fmt.Println("🗑️ Employee Deleted")
			return
		}
	}
	fmt.Println("❌ Employee Not Found")
}

func main() {
	employees := loadEmployees()

	for {
		fmt.Println("\n--- Employee Management System (Go) ---")
		fmt.Println("1. Add Employee")
		fmt.Println("2. View Employees")
		fmt.Println("3. Search Employee")
		fmt.Println("4. Update Employee")
		fmt.Println("5. Delete Employee")
		fmt.Println("6. Exit")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			addEmployee(&employees)
		case 2:
			viewEmployees(employees)
		case 3:
			searchEmployee(employees)
		case 4:
			updateEmployee(&employees)
		case 5:
			deleteEmployee(&employees)
		case 6:
			fmt.Println("👋 Bye brother!")
			return
		default:
			fmt.Println("Invalid choice!")
		}
	}
}
