.PHONY: build-internal-gen
build-internal-gen:
	@ cd internal/gen && go build

.PHONY: gen
gen: build-internal-gen
	@ ./internal/gen/gen

.PHONY: clear
clear:
	@ rm -f internal/gen/gen
	@ rm -f ceramics/*.gen.go
	@ rm -f composites/*.gen.go
	@ rm -f metals/*.gen.go
	@ rm -f other/*.gen.go
	@ rm -f polymers/*.gen.go
