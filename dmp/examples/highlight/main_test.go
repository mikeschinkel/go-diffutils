package main

// Example runs the program and checks everything it prints, so a change to
// dmp that alters what this example shows fails go test here.
func Example() {
	main()
	// Output:
	// Default colors (red deleted, green inserted):
	//   old: "hello \x1b[31mworld\x1b[0m"
	//   new: "hello \x1b[32mthere\x1b[0m"
	//   old: "\tfmt.Println(\"hello\")"
	//   new: "\tfmt.Println(\"hello\x1b[32m, world\x1b[0m\")"
	// Custom colors (bright red deleted, bright green inserted):
	//   old: "hello \x1b[91mworld\x1b[0m"
	//   new: "hello \x1b[92mthere\x1b[0m"
}
