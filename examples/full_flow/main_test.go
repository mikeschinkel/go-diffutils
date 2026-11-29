package main

// Example runs the program and checks everything it prints, so a change to
// sgdiff, go-diffutils or dmp that alters what this example shows fails go
// test here.
func Example() {
	main()
	// Output:
	// config.yaml
	//   deleted, 2 lines
	//     "  host: localhost"
	//     "  port: 8080"
	//   added, 3 lines
	//     "  host: example.com"
	//     "  port: 8443"
	//     "  tls: true"
	//   Highlighted replacements:
	//     - "  host: \x1b[31mlocalhost\x1b[0m"
	//     + "  host: \x1b[32mexample.com\x1b[0m"
	//     - "  port: 8\x1b[31m080\x1b[0m"
	//     + "  port: 8\x1b[32m443\x1b[0m"
}
