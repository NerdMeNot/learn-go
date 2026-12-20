# Idea 1: values are copied

Page: https://learninggo.nerdmenot.in/ideas/values-are-copied/

Status: **backed by references.** Every output below is a real run of the program in
`examples/<name>/main.go` on Go 1.27.4 in the `learngo-runner:dev` image. The full text of each run is
in `outputs/<name>.txt`. Regenerate them all with `sh mentor/scripts/run-examples.sh`. Docs are quoted
word for word, with the link to read them in place.

If something you want to say is not on this page, do not state it as fact. Say less, or run it.

## The idea in one sentence

Assignment, passing an argument and `range` give you a copy of the value. A pointer is the way to
share one.

## The facts

**1. Everything is passed by value.** From the Go FAQ,
[When are function parameters passed by value?](https://go.dev/doc/faq#pass_by_value):

> As in all languages in the C family, everything in Go is passed by value.
> That is, a function always gets a copy of the
> thing being passed, as if there were an assignment statement assigning the
> value to the parameter.  For instance, passing an int value
> to a function makes a copy of the int, and passing a pointer
> value makes a copy of the pointer, but not the data it points to.

The spec says the same thing in its [Calls](https://go.dev/ref/spec#Calls) section:

> Then, the arguments of the call are passed to the function,
> which means that they are assigned
> to their corresponding function parameters,
> and the called function begins execution.

Run: `examples/01-assignment-copies`, `examples/02-arguments-copy`.

```
a: {1 2} b: {99 2}
a: {7 2} *p: {7 2}
```
```
after moveRight:    {1 2}
after moveRightPtr: {11 2}
```

The first line of each pair is a struct copy (nothing changed in `a`). The second shows a pointer copy: `q`
is a copy of the pointer, but both pointers lead to the same `Point`.

**2. A method receiver is just another parameter.** From the Go FAQ,
[Should I define methods on values or pointers?](https://go.dev/doc/faq#methods_on_values_or_pointers):

> When defining a method on a type, the receiver (s in the above
> examples) behaves exactly as if it were an argument to the method.

> First, and most important, does the method need to modify the
> receiver?
> If it does, the receiver must be a pointer.

> valueMethod
> is called with a copy of the caller’s argument (that’s the definition
> of passing a value), so changes it makes will be invisible to the caller.

The Go wiki's [Code Review Comments, Receiver Type](https://go.dev/wiki/CodeReviewComments#receiver-type):

> If the method needs to mutate the receiver, the receiver must be a pointer.

> Don’t mix receiver types. Choose either pointers or struct types for all available methods.

Effective Go, [Pointers vs. Values](https://go.dev/doc/effective_go#pointers_vs_values):

> This rule arises because pointer methods can modify the receiver; invoking
> them on a value would cause the method to receive a copy of the value, so
> any modifications would be discarded.

**3. Arrays are values too.** Effective Go, [Arrays](https://go.dev/doc/effective_go#arrays):

> Arrays are values. Assigning one array to another copies all the elements.

> In particular, if you pass an array to a function, it
> will receive a copy of the array, not a pointer to it.

**4. Maps and slices are small descriptors, and the descriptor is what gets copied.** Go FAQ, same
answer as fact 1:

> Map and slice values behave like pointers: they are descriptors that
> contain pointers to the underlying map or slice data.  Copying a map or
> slice value doesn’t copy the data it points to.  Copying an interface value
> makes a copy of the thing stored in the interface value.  If the interface
> value holds a struct, copying the interface value makes a copy of the
> struct.  If the interface value holds a pointer, copying the interface value
> makes a copy of the pointer, but again not the data it points to.

So a struct holding a slice or map is copied one level deep: the copy has its own `Name`, but its slice and
map lead to the same data.

**5. `range` assigns to its variables like an assignment does.** The spec,
[For statements with range clause](https://go.dev/ref/spec#For_range):

> For each entry it assigns iteration values
> to corresponding iteration variables if present and then executes the block.

> The range expression x is evaluated before beginning the loop,
> with one exception: if at most one iteration variable is present and x or
> len(x) is constant,
> the range expression is not evaluated.

So `for _, it := range items` hands you `it`, a copy of each element. Changing `it` does not change
`items`. (Since Go 1.22 each iteration also has its own `it`; that is about closures, not about this.)

**6. A map entry is not addressable.** The spec,
[Assignment statements](https://go.dev/ref/spec#Assignment_statements):

> Each left-hand side operand must be addressable,
> a map index expression, or (for = assignments only) the
> blank identifier.

`users["ada"] = u` is allowed (a map index expression). `users["ada"].Logins = 1` is not: it would assign
to a field of a copy that the map hands out. The spec's
[Address operators](https://go.dev/ref/spec#Address_operators) says what is addressable:

> The operand must be addressable,
> that is, either a variable, pointer indirection, or slice indexing
> operation; or a field selector of an addressable struct operand;
> or an array indexing operation of an addressable array.

A map element is not on that list. A slice element is. That is why `items[i].Stock++` works and
`users["ada"].Logins++` does not.

**7. A method value saves a copy of the receiver at the moment you write it.** The spec,
[Method values](https://go.dev/ref/spec#Method_values):

> The expression x is evaluated and saved during the evaluation of the
> method value; the saved copy is then used as the receiver in any calls,
> which may be executed later.

This also means `defer c.Show()` with a value receiver prints the value from the `defer` line, not from
when the function returns.

**8. Do not copy a `sync.Mutex`.** From [package sync](https://pkg.go.dev/sync#Mutex):

> A Mutex must not be copied after first use.

and from the package overview:

> Values containing the types defined in this package should not be copied.

A value receiver on a struct that has a mutex copies the mutex on every call. `go vet` catches this.

## The gotchas, with the real runs

### Gotcha A: a value receiver that changes nothing (the silent one)

`examples/03-value-receiver-todo` (run: `go vet . ; go run .`):

```
go vet exit status: 0
after MarkDone: false
after Complete: true
```

`MarkDone` has the receiver `(t Todo)`, so it sets `Done` on a copy. It compiles, `go vet` says nothing
(exit status 0), and nothing happens. This is the one to avoid before you write it.

Do this: give a method that changes its receiver a pointer receiver (`func (t *Todo) Complete()`).
Then keep the other methods of that type on pointer receivers too (Code Review Comments: don't mix).
Callers do not need to change: `t.Complete()` on a variable works, because the compiler takes the
address for you (spec, [Method values](https://go.dev/ref/spec#Method_values): "t.Mp is equivalent to
(&t).Mp" for an addressable `t`).

### Gotcha B: a range loop that edits a copy

`examples/04-range-copies-element` (run: `go vet . ; go run .`):

```
go vet exit status: 0
range value:   [{apple 1} {pear 2}]
index:         [{apple 11} {pear 12}]
range pointers: {apple 11} {pear 12}
```

`for _, it := range items { it.Stock += 10 }` compiles and changes nothing. Index the slice
(`items[i].Stock += 10`) or range over a slice of pointers. `go vet` says nothing about this (exit status 0 above).

### Gotcha C: a struct in a map cannot be changed in place

`examples/05-map-struct-field-error`:

```
# example
./main.go:12:2: cannot assign to struct field users["ada"].Logins in map
```

This one is loud: the compiler stops you. Two real fixes, run in `examples/06-map-struct-fixes`:

```
copy out, store back: 1
map of pointers:     1
new key:             { 1}
```

- Copy out, change the copy, store it back (`u := users[k]; u.Logins++; users[k] = u`). Good for small
  values. A missing key gives the zero value, so the first bump also works (the last line).
- Keep pointers in the map (`map[string]*User`). Then `users[k].Logins++` works, because what the map hands
  out is a copy of the pointer. Check for `nil` if the key may be missing: a missing key gives a nil pointer.

A pointer method on a map element fails the same way, `examples/07-map-pointer-method-error`:

```
# example
./main.go:14:15: cannot call pointer method Login on User
```

### Gotcha D: copying a struct copies one level, not everything

`examples/08-containers-inside-copies`:

```
a: {red [zed bo] map[bo:5]}
b: {blue [zed bo] map[bo:5]}
after addScore: map[ada:10 bo:5]
arrays: [1 2 3] [100 2 3]
```

`b := a` gave `b` its own `Name` (`a` is still `red`), but `b.Members[0] = "zed"` and `b.Scores["bo"] = 5`
changed what `a` sees too, because the slice and map inside were copied as descriptors. Passing a map to a
function shares the map. An array is copied whole (the last line).

### Gotcha E: a method value or `defer` fixes the receiver early

`examples/09-method-value-saves-copy`:

```
N is 1
N is 2
N is 1
```

`f := c.Show` (value receiver) saved a copy of `c` when `N` was 1 and printed 1 after `c.N = 2`.
`g := c.ShowP` (pointer receiver) saved `&c`, so it printed 2. The deferred `c.Show()` printed 1 too.

### Gotcha F: `range` over an array walks a copy

`examples/10-range-array-copy`:

```
1 2 3 | array is now [1 2 100]
1 2 100 | slice is now [1 2 100]
```

Writing to `arr[2]` inside the loop did not change what `range` printed for the array. It did for the slice.
(The spec quote in fact 5 says the range expression is evaluated before the loop; the run shows what that
means for an array.) This one is rare. Mention it only if the code really depends on it.

### Gotcha G: an interface holds a copy of the struct

`examples/11-interface-holds-copy`:

```
interface: 4 variable: 100
```

After `var a Areaer = sq`, changing `sq` does not change what `a` holds. Store a pointer (`&sq`) if the
interface value should see later changes. (This is the interface rule in the Go FAQ quote of fact 4.)

### Gotcha H: a value receiver on a struct with a mutex

`examples/12-copying-a-mutex` (run: `go vet . ; go run .`):

```
main.go:14:9: Hit passes lock by value: example.Stats contains sync.Mutex
go vet exit status: 1
hits: 0
```

The program builds and runs, and the counter stays 0. `go vet` is the tool that tells you. Use a pointer
receiver.

## When a pointer is not the answer

Do not turn every value into a pointer. The Code Review Comments say a value receiver is fine for "a
small array or struct that is naturally a value type (for instance, something like the time.Time type),
with no mutable fields and no pointers, or is just a simple basic type such as int or string". If a method
only reads, a value receiver is right, and so is a function that takes and returns a value. Return the
changed value when that reads more clearly: `func (t Todo) WithDone() Todo`.

## What to say, and when

Say something only when the code you just wrote or changed depends on the idea and a newcomer is likely to
miss it. These are the cases that qualify (all others: stay silent):

| You just wrote | Worth a line? |
| --- | --- |
| a method that changes its receiver, with a pointer receiver | yes: why the `*` is there (gotcha A) |
| a loop that changes elements, using the index or pointers | yes: why not `for _, x := range` (gotcha B) |
| a change to a struct inside a map, via copy-and-store-back or a map of pointers | yes (gotcha C) |
| a struct with a mutex, using pointer receivers | yes, once (gotcha H) |
| a function that only reads its arguments | no |
| `x := y` on an int, string or a small struct that nobody changes | no |
| a method that only reads, with a value receiver | no |

Good lines (two short lines at most, the link last; one idea; no "Note:" or "Remember"):

```
Go idea: `MarkDone` has a pointer receiver (`*Todo`). A value receiver would get a copy, so `Done` would stay false.
https://learninggo.nerdmenot.in/ideas/values-are-copied/
```

```
Go idea: `range` hands you a copy of each element, so I index the slice (`items[i].Stock++`) to change the real one.
https://learninggo.nerdmenot.in/ideas/values-are-copied/
```

```
Go idea: a struct stored in a map can't be changed in place, so I copy it out, change it and store it back.
https://learninggo.nerdmenot.in/ideas/values-are-copied/
```

Say only what you did. Do not warn about things the code does not do.

## "Teach me" for this idea

Use one program from `examples/` (they are short on purpose), or write a smaller one. Show the program, say
what it prints (the real output is in `outputs/`; if you made a new one, run it, or say you have not run it),
then show the fix and the one sentence from fact 1 or 2. Run `go run` for any new program so the output is
real. Keep it under about 20 lines of code.
