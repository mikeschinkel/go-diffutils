module example/highlight

go 1.27.0

replace (
	github.com/mikeschinkel/go-diffutils => ../../..
	github.com/mikeschinkel/go-diffutils/dmp => ../..
)

require github.com/mikeschinkel/go-diffutils/dmp v0.1.0

require (
	github.com/mikeschinkel/go-diffutils v0.1.0 // indirect
	github.com/sergi/go-diff v1.3.1 // indirect
)
