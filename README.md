## TDD

### Unit Test FIRST principle

- Fast
- Isolated/Independent
- Repeatable
- Self-validating
- Thorough

### rules

1. write test before code
2. tests failed
3. do not delete existing tests
4. write 1 case at a time
5. can refactor tests
6. commit every time

### Go test command
```sh
go test -v -race -cover
```

## Pointer

use as parameter when want to change the state

## Packages

## Programming paradigm

- partly functional, object-oriented

## Method

- functions to newly declared types
- with receiver front of the name
- call using the variable.method

### Pointer Receiver

- when to use?
- receivers act as a function parameter.
- if not pointer, it's not the same as the received one
- don't try to use pointer of data objects
- if using a pointer in a function chain, beware of not releasing it
 
## interface

- a ref type
- any: behind the scene: check every types with reflect, low performance
- defines a set of method signatures
- interfaces are implemented implicitly (same methods = implement no need to explicitly declare)
- 
