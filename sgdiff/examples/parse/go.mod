module example/parse

go 1.27.0

replace (
	github.com/mikeschinkel/go-diffutils => ../../..
	github.com/mikeschinkel/go-diffutils/sgdiff => ../..
)

require github.com/mikeschinkel/go-diffutils/sgdiff v0.1.0

require (
	github.com/mikeschinkel/go-diffutils v0.2.0 // indirect
	github.com/sourcegraph/go-diff v0.7.0 // indirect
)
