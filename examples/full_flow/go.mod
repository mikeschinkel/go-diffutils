module example/full_flow

go 1.27.0

replace (
	github.com/mikeschinkel/go-diffutils => ../..
	github.com/mikeschinkel/go-diffutils/dmp => ../../dmp
	github.com/mikeschinkel/go-diffutils/sgdiff => ../../sgdiff
)

require (
	github.com/mikeschinkel/go-diffutils v0.2.0
	github.com/mikeschinkel/go-diffutils/dmp v0.1.0
	github.com/mikeschinkel/go-diffutils/sgdiff v0.1.0
)

require (
	github.com/sergi/go-diff v1.3.1 // indirect
	github.com/sourcegraph/go-diff v0.7.0 // indirect
)
