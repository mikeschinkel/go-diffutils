package main

// Example runs the program and checks everything it prints, so a change to
// sgdiff that alters what this example shows fails go test here.
func Example() {
	main()
	// Output:
	// 2 files
	//
	// greet.go: 3 old lines, 3 new lines
	//   old file lines [1 2 3], new file lines [1 2 3]
	//   deleted: old 3+1, new 3+0
	//   added: old 4+0, new 3+1
	//
	// notes.txt: 2 old lines, 4 new lines
	//   old file lines [8 9], new file lines [8 9 10 11]
	//   added: old 2+0, new 2+2
}
