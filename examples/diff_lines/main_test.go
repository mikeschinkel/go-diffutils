package main

// Example runs the program and checks everything it prints, so a change to
// go-diffutils that alters what this example shows fails go test here.
func Example() {
	main()
	// Output:
	// main.go: 3 change blocks
	//   added: old 3+0, new 3+2
	//   deleted: old 4+1, new 6+0
	//   added: old 5+0, new 6+1
	//
	// Summaries:
	// added, 2 lines
	//     "package main"
	//     ""
	//   > "import \"fmt\""
	//   > ""
	//     "func main() {"
	//     "\tfmt.Println(\"hello, world\")"
	// deleted, 1 lines
	//     ""
	//     "func main() {"
	//   > "\tfmt.Println(\"hello\")"
	//     "}"
	// added, 1 lines
	//     ""
	//     "func main() {"
	//   > "\tfmt.Println(\"hello, world\")"
	//     "}"
}
