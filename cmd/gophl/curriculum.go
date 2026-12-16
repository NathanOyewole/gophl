package main

import "time"

// stagePlan organizes the original curriculum into logical learning stages
// without changing Go by Example's published lesson order.
var stagePlan = []struct {
	Name string
	Dirs []string
}{
	{"Go fundamentals", []string{"hello-world"}},
	{"Variables and data types", []string{"values", "variables", "constants", "pointers", "strings-and-runes"}},
	{"Control flow", []string{"for", "if-else", "switch"}},
	{"Collections", []string{"arrays", "slices", "maps"}},
	{"Functions", []string{"functions", "multiple-return-values", "variadic-functions", "closures", "recursion", "range-over-built-in-types", "range-over-iterators"}},
	{"Structs and methods", []string{"structs", "methods", "enums", "struct-embedding"}},
	{"Interfaces", []string{"interfaces"}},
	{"Errors", []string{"errors", "custom-errors"}},
	{"Concurrency", []string{
		"goroutines", "channels", "channel-buffering", "channel-synchronization",
		"channel-directions", "select", "timeouts", "non-blocking-channel-operations",
		"closing-channels", "range-over-channels", "timers", "tickers", "worker-pools",
		"waitgroups", "rate-limiting", "atomic-counters", "mutexes", "stateful-goroutines",
	}},
	{"Advanced Go concepts", []string{
		"generics", "sorting", "sorting-by-functions", "panic", "defer", "recover",
		"string-functions", "string-formatting", "text-templates", "regular-expressions",
		"json", "xml", "time", "epoch", "time-formatting-parsing", "random-numbers",
		"number-parsing", "url-parsing", "sha256-hashes", "base64-encoding", "reading-files",
		"writing-files", "line-filters", "file-paths", "directories",
		"temporary-files-and-directories", "embed-directive", "testing-and-benchmarking",
		"command-line-arguments", "command-line-flags", "command-line-subcommands",
		"environment-variables", "logging", "http-client", "http-server", "tcp-server",
		"context", "spawning-processes", "execing-processes", "signals", "exit",
	}},
}

func buildStageMap() map[string]string {
	stages := make(map[string]string)
	for _, stage := range stagePlan {
		for _, dir := range stage.Dirs {
			stages[dir] = stage.Name
		}
	}
	return stages
}

var runSpecOverrides = map[string]RunSpec{
	"testing-and-benchmarking": {
		Kind: "test",
		Note: "gophl runs 'go test -v'. The source also contains a benchmark you can try with 'go test -bench=.'.",
	},
	"command-line-arguments": {
		Args: []string{"a", "b", "c", "d"},
		Note: "Runs with the arguments from the Go by Example script: a b c d.",
	},
	"command-line-flags": {
		Args: []string{"-word=opt", "-numb=7", "-fork", "-svar=flag"},
		Note: "Runs with flags from the script: -word=opt -numb=7 -fork -svar=flag.",
	},
	"command-line-subcommands": {
		Args: []string{"foo", "-enable", "-name=joe", "a1", "a2"},
		Note: "Runs the foo subcommand with -enable -name=joe a1 a2.",
	},
	"environment-variables": {
		Note: "Runs with your current environment. Set BAR=2 before launching gophl to see the second variant in the script.",
	},
	"line-filters": {
		Stdin: "hello\nfilter\n",
		Note:  "This example reads stdin, so gophl supplies two demo lines: hello and filter.",
	},
	"reading-files": {
		TempFixtures: map[string]string{"dat": "hello\ngo\n"},
		Note:         "gophl creates the input file (hello, go) inside an isolated temporary directory.",
	},
	"writing-files": {
		Note: "Files are written to an isolated temporary directory that is removed after the run.",
	},
	"embed-directive": {
		Note: "Supporting files in the folder/ directory are copied with the example. Go's built-in print() writes to stderr.",
	},
	"http-client": {
		NeedsNetwork: true,
		Timeout:      20 * time.Second,
		Note:         "This example makes a live HTTP request to https://gobyexample.com and needs internet access.",
	},
	"http-server": {
		Kind:         "manual",
		ManualReason: "This example starts an HTTP server on port 8090 and runs until stopped. It needs a client request from a second terminal (for example: curl localhost:8090/hello), so gophl does not launch it automatically. Save/run the source in your own terminal to try it.",
	},
	"tcp-server": {
		Kind:         "manual",
		ManualReason: "This example listens on TCP port 8090 until stopped and needs a separate client such as netcat, so gophl does not launch it automatically. Run the source in your own terminal and connect from a second terminal to try it.",
	},
	"context": {
		Kind:         "manual",
		ManualReason: "This example runs an HTTP server and demonstrates cancelling a slow request after a client connects and disconnects. It needs a separate client and Ctrl+C, so gophl does not launch it automatically.",
	},
	"signals": {
		InterruptAfter: 800 * time.Millisecond,
		Note:           "This example waits for a signal, so gophl sends an interrupt (like Ctrl+C) after a moment.",
	},
	"exit": {
		Note: "The program intentionally exits with status 3; 'go run' reports that non-zero status.",
	},
	"panic": {
		Note: "This example intentionally panics. The panic message, stack trace, and non-zero status are expected.",
	},
	"spawning-processes": {
		Note: "Uses system commands (date, grep, ls). Their output varies by operating system.",
	},
	"execing-processes": {
		Note: "Replaces the program with 'ls -a -l -h' and lists the isolated run directory.",
	},
}

var outputNotes = map[string]string{
	"random-numbers":                  "Sample output — generated numbers differ on each run.",
	"logging":                         "Sample output — timestamps depend on when the example runs.",
	"pointers":                        "Sample output — memory addresses vary on each run.",
	"temporary-files-and-directories": "Sample output — temporary file and directory names vary.",
	"goroutines":                      "Sample output — goroutine output may be interleaved differently.",
	"waitgroups":                      "Sample output — worker start and finish order varies.",
	"worker-pools":                    "Sample output — worker scheduling and timing vary.",
	"stateful-goroutines":             "Sample output — operation counts vary between runs.",
	"rate-limiting":                   "Sample output — timestamps and delays vary between runs.",
	"tickers":                         "Sample output — tick timestamps vary between runs.",
	"select":                          "Sample output — the reported real time varies.",
	"spawning-processes":              "Sample output — date and directory listings vary by system.",
	"execing-processes":               "Sample output — the listing reflects the isolated run directory.",
	"environment-variables":           "The list of environment variable names depends on your machine.",
	"panic":                           "Sample output — stack trace details and file paths vary.",
	"testing-and-benchmarking":        "Sample output — timings and the package path differ in gophl's isolated run.",
	"http-client":                     "Requires internet access; the live response page may change.",
	"file-paths":                      "Path separators depend on your operating system.",
	"embed-directive":                 "Output is written by Go's built-in print() to stderr rather than stdout.",
}

var metadataByDir = map[string]LessonMetadata{
	"hello-world": {
		Intro:    "Write, build, and run your very first Go program.",
		Concepts: []string{"package main", "import statements", "the main function", "fmt.Println()"},
		Explanation: []string{
			"Every standalone Go program lives in package main and starts at func main().",
			"The fmt package provides formatted input and output; Println prints values followed by a newline.",
			"Go runs source files directly with 'go run' or compiles them into a binary with 'go build'.",
		},
		Mistake: "Go is case-sensitive: 'fmt.println' does not exist; the function is 'fmt.Println'.",
		Exercise: Exercise{
			Prompt:       `Change the program so it prints "Hello, Bola!" instead of "hello world".`,
			Requirements: []string{"Use fmt.Println().", "Replace the original string with the new greeting.", "Run the program and check the output."},
			Hint:         "Edit the string inside the parentheses of fmt.Println and run the example again.",
		},
	},
	"values": {
		Intro:    "Explore Go's basic value types: strings, integers, floats, and booleans.",
		Concepts: []string{"string literals", "integer arithmetic", "floating-point division", "booleans"},
		Explanation: []string{
			"Values can be written directly as literals and combined with operators such as + and /.",
			"Go has distinct types for integers and floating-point numbers; integer division behaves differently from float division.",
			"Comparison operators like == and != produce boolean values.",
		},
		Mistake: "Adding an integer and a float without converting one of them is a compile error.",
		Exercise: Exercise{
			Prompt:       "Print the result of 9 divided by 2 as an integer, then as a floating-point value.",
			Requirements: []string{"Add two fmt.Println calls.", "Use 9/2 for the integer result and 9.0/2.0 for the float result.", "Run and compare the two outputs."},
			Hint:         "Integer division truncates the fractional part, while float division keeps it.",
		},
	},
	"variables": {
		Intro:    "Declare variables, let Go infer types, and update values.",
		Concepts: []string{"var declarations", "short declaration :=", "type inference", "zero values"},
		Explanation: []string{
			"Use 'var name type = value' for an explicit declaration or 'name := value' inside a function.",
			"When a variable is declared without a value, Go gives it a predictable zero value such as 0 or empty string.",
			"Variables must be used; Go reports an error for unused local variables.",
		},
		Mistake: "The ':=' operator can only be used inside a function, and at least one variable on the left must be new.",
		Exercise: Exercise{
			Prompt:       "Declare a variable called 'language' assigned to \"Go\" using a short declaration and print it.",
			Requirements: []string{"Use ':=' inside main().", "Print the value with fmt.Println().", "Run the example."},
			Hint:         "Add 'language := \"Go\"' before printing it.",
		},
	},
	"constants": {
		Intro:    "Define values that never change and let Go work with untyped numeric constants.",
		Concepts: []string{"const keyword", "typed vs untyped constants", "constant expressions", "math constants"},
		Explanation: []string{
			"Constants are declared with const and must be known at compile time.",
			"Untyped constants adapt to the context where they are used, which allows high-precision math.",
			"Constants cannot be reassigned with '=' after they are declared.",
		},
		Mistake: "Trying to assign a new value to a const causes a compile error.",
		Exercise: Exercise{
			Prompt:       "Declare a constant named 'hoursPerDay' with value 24 and print it.",
			Requirements: []string{"Use the const keyword.", "Use fmt.Println() to print the constant.", "Run the program."},
			Hint:         "Constants can be declared at package level or inside main().",
		},
	},
	"for": {
		Intro:    "Repeat work with Go's only loop construct: for.",
		Concepts: []string{"three-part for loop", "condition-only loop", "infinite loop with break", "range loop"},
		Explanation: []string{
			"The classic for loop has an initial statement, a condition, and a post statement separated by semicolons.",
			"Omitting the condition and initial/post parts creates an infinite loop, which you exit with break.",
			"Go has no 'while' keyword; a for with only a condition fills that role.",
		},
		Mistake: "Forgetting to update the loop variable or include a break can create an infinite loop.",
		Exercise: Exercise{
			Prompt:       "Print the even numbers from 0 to 10 using a for loop.",
			Requirements: []string{"Use one for loop.", "Print only even numbers.", "Run the program and check the result."},
			Hint:         "Increase the loop counter by 2 each time instead of 1.",
		},
	},
	"if-else": {
		Intro:    "Make decisions with if, else if, and else.",
		Concepts: []string{"if statements", "else if chains", "initializer statements", "no ternary operator"},
		Explanation: []string{
			"Conditions do not need parentheses, but the braces around each branch are required.",
			"An if statement can run a short initializer before the condition, such as assigning then testing a variable.",
			"Variables declared in an if initializer are scoped to that if/else chain.",
		},
		Mistake: "Go does not have a ternary operator, so use a full if/else statement for simple choices.",
		Exercise: Exercise{
			Prompt:       "Write an if/else that prints \"even\" when a variable n is divisible by 2 and \"odd\" otherwise.",
			Requirements: []string{"Set n to any integer.", "Use the remainder operator %.", "Run and test with an even and an odd value."},
			Hint:         "Check whether n%2 == 0.",
		},
	},
	"switch": {
		Intro:    "Choose between many cases with switch, including type switches.",
		Concepts: []string{"switch statements", "multiple case values", "tagless switch", "type switch"},
		Explanation: []string{
			"Go only runs the first matching case; you do not need a break at the end of each case.",
			"A switch without an expression works like a cleaner if/else-if chain.",
			"A type switch inspects the dynamic type stored in an interface value.",
		},
		Mistake: "Unlike C, Go switch cases do not fall through automatically.",
		Exercise: Exercise{
			Prompt:       "Write a switch that prints the day type for an integer 1-7: \"weekday\" for 1-5 and \"weekend\" for 6-7.",
			Requirements: []string{"Use a single switch statement.", "Group case values together where possible.", "Test with at least one weekday and one weekend value."},
			Hint:         "Separate multiple values in one case with commas, e.g. case 6, 7:.",
		},
	},
	"arrays": {
		Intro:    "Store a fixed number of values of the same type in an array.",
		Concepts: []string{"array declarations", "zero values", "indexing", "multi-dimensional arrays"},
		Explanation: []string{
			"An array's length is part of its type, so [5]int and [10]int are different types.",
			"Elements you do not set start at their zero value, which is 0 for int.",
			"Arrays are values: assigning one array to another copies its elements.",
		},
		Mistake: "Accessing an index outside the array's length panics at runtime.",
		Exercise: Exercise{
			Prompt:       "Create an array of 3 strings with your three favorite languages and print the middle one.",
			Requirements: []string{"Declare the array with a fixed length.", "Print only the element at index 1.", "Run the program."},
			Hint:         "Arrays are zero-indexed, so the middle element of a 3-element array is at index 1.",
		},
	},
	"slices": {
		Intro:    "Work with flexible, growable sequences using slices.",
		Concepts: []string{"slice literals", "append", "copy", "slicing with low:high"},
		Explanation: []string{
			"A slice is a view over an underlying array and tracks a length and capacity.",
			"append returns a new slice; always assign its result back to your slice variable.",
			"Slicing with s[low:high] includes low but excludes high.",
		},
		Mistake: "Ignoring the return value of append leaves your slice unchanged.",
		Exercise: Exercise{
			Prompt:       "Start with a slice of two numbers, append a third, and print the slice and its length.",
			Requirements: []string{"Use a slice literal and append().", "Assign the result of append.", "Print the slice and len(slice)."},
			Hint:         "Write s = append(s, 3) before printing.",
		},
	},
	"maps": {
		Intro:    "Store and look up key-value pairs with maps.",
		Concepts: []string{"map literals", "make(map)", "comma-ok lookup", "delete"},
		Explanation: []string{
			"Maps associate keys with values and offer fast lookups by key.",
			"Reading a missing key returns the zero value for the value type.",
			"Use the two-value form 'v, ok := m[key]' to distinguish a missing key from a stored zero value.",
		},
		Mistake: "Map iteration order is not guaranteed, so never rely on a particular order when printing a map.",
		Exercise: Exercise{
			Prompt:       "Create a map from country names to capitals with at least two entries and print the capital of one country.",
			Requirements: []string{"Use a map literal.", "Print one looked-up value.", "Check whether a missing key exists with the comma-ok form."},
			Hint:         "The comma-ok form returns the value and a boolean indicating presence.",
		},
	},
	"functions": {
		Intro:    "Package reusable logic into functions with parameters and return values.",
		Concepts: []string{"func declarations", "parameters", "multiple parameters", "return values"},
		Explanation: []string{
			"Functions declare parameter names followed by their types, and return types after the parameter list.",
			"Go functions can take multiple arguments and return one or more values.",
			"Functions are called by passing arguments that match the declared types.",
		},
		Mistake: "Parameter types apply per parameter; write 'a int, b int' rather than mixing names and types carelessly.",
		Exercise: Exercise{
			Prompt:       "Write a function called 'multiply' that takes two integers and returns their product, then print multiply(6, 7).",
			Requirements: []string{"Define multiply outside main().", "Return an int.", "Call it from main() and print the result."},
			Hint:         "The signature is func multiply(a int, b int) int { return a * b }.",
		},
	},
	"multiple-return-values": {
		Intro:    "Return more than one value from a function.",
		Concepts: []string{"multiple return types", "blank identifier _", "ignoring return values"},
		Explanation: []string{
			"List return types in parentheses, for example (int, int).",
			"Callers can unpack all returned values or ignore one with the blank identifier _.",
			"Multiple returns are commonly used to return a result together with an error.",
		},
		Mistake: "You cannot assign a two-value return to a single variable unless you discard one with _.",
		Exercise: Exercise{
			Prompt:       "Write a function that returns both the sum and product of two integers and print both results.",
			Requirements: []string{"Return two int values.", "Capture both values in main().", "Print them on separate lines."},
			Hint:         "Return the values as 'return a+b, a*b' and capture them with 'sum, product := ...'.",
		},
	},
	"variadic-functions": {
		Intro:    "Accept a variable number of arguments with variadic parameters.",
		Concepts: []string{"variadic parameter ...int", "slices as arguments", "fmt.Println variadics"},
		Explanation: []string{
			"A variadic parameter like 'nums ...int' accepts zero or more int arguments as a slice.",
			"You can pass an existing slice to a variadic function by adding '...' after it.",
			"The fmt package uses variadic functions such as Println to accept any number of values.",
		},
		Mistake: "A function can have at most one variadic parameter, and it must be the last parameter.",
		Exercise: Exercise{
			Prompt:       "Write a variadic function that returns the largest of the numbers passed to it.",
			Requirements: []string{"Accept 'nums ...int'.", "Return the largest value.", "Call it with at least three numbers and print the result."},
			Hint:         "Keep a 'best' variable and loop through nums, updating it when you find a larger value.",
		},
	},
	"closures": {
		Intro:    "Create functions that capture and update variables from their surrounding scope.",
		Concepts: []string{"function values", "anonymous functions", "captured variables", "state in closures"},
		Explanation: []string{
			"Go functions are values that can be assigned to variables and returned from other functions.",
			"A closure captures variables from the enclosing function and keeps them alive between calls.",
			"Each call to a function that creates a closure gets its own independent captured variable.",
		},
		Mistake: "A loop variable captured by a closure can behave differently than expected; pass it as a parameter when needed.",
		Exercise: Exercise{
			Prompt:       "Create a counter closure that returns 10, then 20, then 30 on successive calls.",
			Requirements: []string{"Start the internal counter at 10.", "Add 10 on each call.", "Call it three times and print each result."},
			Hint:         "Declare a local variable before returning the anonymous function, and modify it inside the closure.",
		},
	},
	"recursion": {
		Intro:    "Solve problems by having a function call itself.",
		Concepts: []string{"base cases", "recursive calls", "factorial", "Fibonacci"},
		Explanation: []string{
			"A recursive function calls itself with a smaller input until it reaches a base case.",
			"The base case stops the recursion and returns a direct answer.",
			"Recursive functions need a clear path toward the base case to avoid infinite recursion.",
		},
		Mistake: "Forgetting the base case causes runaway recursion and a stack overflow.",
		Exercise: Exercise{
			Prompt:       "Write a recursive function that computes the sum of all integers from 1 to n.",
			Requirements: []string{"Include a base case for n <= 1.", "Call the function recursively with n-1.", "Print the result for n=5 (expected 15)."},
			Hint:         "The recursive step is n + sum(n-1).",
		},
	},
	"range-over-built-in-types": {
		Intro:    "Use range to iterate over slices, maps, strings, and integers.",
		Concepts: []string{"range over slices", "range over maps", "runes and indices", "range over integers"},
		Explanation: []string{
			"Range over a slice gives the index and a copy of the element.",
			"Range over a string yields byte indices and rune values, not individual bytes.",
			"Range over an integer visits values from 0 up to n-1.",
		},
		Mistake: "In 'for i, v := range slice', v is a copy; modifying v does not change the slice element.",
		Exercise: Exercise{
			Prompt:       "Use range to print each fruit in a slice with its index, like \"0: apple\".",
			Requirements: []string{"Create a slice with at least three fruits.", "Use range with two variables.", "Print index and value with fmt.Printf or fmt.Println."},
			Hint:         "Use fmt.Printf(\"%d: %s\\n\", i, fruit).",
		},
	},
	"pointers": {
		Intro:    "Pass references to values so functions can modify the original.",
		Concepts: []string{"address operator &", "dereference operator *", "pointer parameters", "value vs pointer semantics"},
		Explanation: []string{
			"The & operator gives you the memory address of a variable as a pointer.",
			"The * operator reads or writes the value stored at a pointer.",
			"Passing a pointer to a function lets that function modify the caller's variable.",
		},
		Mistake: "Dereferencing a nil pointer causes a runtime panic; make sure a pointer points to a valid value first.",
		Exercise: Exercise{
			Prompt:       "Write a function that takes an *int and doubles the value it points to.",
			Requirements: []string{"Call the function with &number.", "Modify the value through the pointer.", "Print number after the call to confirm it changed."},
			Hint:         "Inside the function use '*p = *p * 2'.",
		},
	},
	"strings-and-runes": {
		Intro:    "Understand the difference between bytes, runes, and characters in Go strings.",
		Concepts: []string{"UTF-8 bytes", "runes", "range over strings", "utf8 package"},
		Explanation: []string{
			"Strings are read-only slices of bytes, usually encoded as UTF-8.",
			"A rune is a Unicode code point; multi-byte characters like Thai letters span several bytes.",
			"Range over a string decodes UTF-8 and gives each rune with its starting byte index.",
		},
		Mistake: "Using len(s) gives the byte length, not the number of characters; use utf8.RuneCountInString for character count.",
		Exercise: Exercise{
			Prompt:       "Print the number of bytes and the number of runes in the string \"Go\" and in a short non-English word.",
			Requirements: []string{"Use len() and utf8.RuneCountInString().", "Print both counts for each string.", "Run the program and compare them."},
			Hint:         "Import unicode/utf8 to access RuneCountInString.",
		},
	},
	"structs": {
		Intro:    "Group related fields into your own composite type.",
		Concepts: []string{"struct types", "struct literals", "field access", "pointers to structs"},
		Explanation: []string{
			"Structs collect named fields of possibly different types into one value.",
			"You can create struct values with field names or positional values in a literal.",
			"Go automatically dereferences pointers to structs when accessing fields with a dot.",
		},
		Mistake: "Exported fields must start with a capital letter to be accessible from other packages.",
		Exercise: Exercise{
			Prompt:       "Define a struct called Book with Title and Pages fields, create one, and print both fields.",
			Requirements: []string{"Use field names in the struct literal.", "Print Title and Pages.", "Run the program."},
			Hint:         "Create it with Book{Title: \"Go\", Pages: 250}.",
		},
	},
	"methods": {
		Intro:    "Attach functions to your own types using methods.",
		Concepts: []string{"method receivers", "value receivers", "pointer receivers", "calling methods"},
		Explanation: []string{
			"A method is a function with a receiver declared between func and the method name.",
			"Value receivers work on a copy of the value; pointer receivers can modify the original.",
			"Go automatically takes the address of an addressable value when calling a pointer-receiver method.",
		},
		Mistake: "If you need a method to change the receiver, use a pointer receiver (*T), not a value receiver (T).",
		Exercise: Exercise{
			Prompt:       "Add a method called 'Area' to a Rectangle struct that returns width * height.",
			Requirements: []string{"Use a value receiver.", "Return an int.", "Print the area of a rectangle with width 4 and height 5."},
			Hint:         "Define func (r Rectangle) Area() int { return r.width * r.height }.",
		},
	},
	"interfaces": {
		Intro:    "Write flexible code by depending on behavior instead of concrete types.",
		Concepts: []string{"interface types", "method sets", "implicit implementation", "interface values"},
		Explanation: []string{
			"An interface defines a set of method signatures that a type must have.",
			"Go types implement interfaces implicitly; no 'implements' keyword is needed.",
			"An interface value stores a concrete type and value, so the same function can work with many types.",
		},
		Mistake: "A type only satisfies an interface if it implements every method with the exact signature.",
		Exercise: Exercise{
			Prompt:       "Define a Speaker interface with a Speak() string method and two types that satisfy it, then print their output.",
			Requirements: []string{"Define Speaker with Speak() string.", "Create two types with Speak methods.", "Pass each to a function that accepts Speaker."},
			Hint:         "A function like 'func announce(s Speaker) { fmt.Println(s.Speak()) }' works with any implementation.",
		},
	},
	"enums": {
		Intro:    "Represent a fixed set of named values with constants and iota.",
		Concepts: []string{"const blocks", "iota", "typed constants", "String() method"},
		Explanation: []string{
			"Go does not have a dedicated enum keyword; typed constants are the idiomatic substitute.",
			"iota starts at 0 in a const block and increments for each line.",
			"Adding a String() method lets a type print a readable name in fmt output.",
		},
		Mistake: "Without an explicit type or String() method, enum-like constants print as plain numbers.",
		Exercise: Exercise{
			Prompt:       "Define a Status type with constants Pending, Active, and Done using iota, then print each one.",
			Requirements: []string{"Use a typed const block with iota.", "Give Status a String() method.", "Print all three values."},
			Hint:         "In String(), switch on the Status value and return a human-readable label.",
		},
	},
	"struct-embedding": {
		Intro:    "Reuse struct fields and methods by embedding one type in another.",
		Concepts: []string{"embedded structs", "promoted fields", "promoted methods", "composition"},
		Explanation: []string{
			"Embedding a type as an unnamed field lets the outer struct access its fields and methods directly.",
			"Promoted fields and methods are called as if they belonged to the outer struct.",
			"Embedding favors composition over inheritance while still sharing behavior.",
		},
		Mistake: "Embedding is not inheritance; the outer type is still a distinct type and can override promoted methods.",
		Exercise: Exercise{
			Prompt:       "Embed a Person struct in an Employee struct, add a Salary field, and print the employee's name and salary.",
			Requirements: []string{"Use an embedded Person field.", "Access the name field directly through Employee.", "Print with fmt.Println."},
			Hint:         "Declare Employee as struct { Person; Salary int } and set fields in a literal.",
		},
	},
	"generics": {
		Intro:    "Write reusable functions that work with multiple types using type parameters.",
		Concepts: []string{"type parameters", "type constraints", "comparable", "generic functions"},
		Explanation: []string{
			"Type parameters are declared in square brackets after the function name, such as [T comparable].",
			"Constraints describe which operations are allowed on a type parameter.",
			"Generics let one implementation work across many types while staying type-safe.",
		},
		Mistake: "You cannot use arbitrary operators on a generic value unless its constraint permits them.",
		Exercise: Exercise{
			Prompt:       "Write a generic function that returns the first element of a slice of any type.",
			Requirements: []string{"Declare a type parameter [T any].", "Accept a slice of T and return T.", "Call it with a []string and a []int."},
			Hint:         "The signature is func first[T any](items []T) T { return items[0] }.",
		},
	},
	"range-over-iterators": {
		Intro:    "Create custom sequences that work with range using iterator functions.",
		Concepts: []string{"iter.Seq", "range over functions", "yield callbacks", "slices.Collect"},
		Explanation: []string{
			"Range can iterate over iterator functions that pass values to a yield callback.",
			"An iterator returns true from yield to request the next value, or false to stop.",
			"slices and maps packages include helpers for collecting iterator values into slices.",
		},
		Mistake: "If the callback returns false, the iterator must stop rather than continue yielding values.",
		Exercise: Exercise{
			Prompt:       "Write an iterator that yields the numbers 1 through 3 and print them with a range loop.",
			Requirements: []string{"Return an iter.Seq[int].", "Call yield for each number and stop if it returns false.", "Range over the iterator in main()."},
			Hint:         "Follow the pattern func seq(yield func(int) bool).",
		},
	},
	"errors": {
		Intro:    "Handle failures explicitly by returning error values.",
		Concepts: []string{"error interface", "returning errors", "errors.Is", "nil error means success"},
		Explanation: []string{
			"Go functions return an error value instead of throwing exceptions; a nil error means success.",
			"Callers check 'if err != nil' before using a result.",
			"errors.Is compares an error against a sentinel or wrapped error for inspection.",
		},
		Mistake: "Ignoring the returned error or using the result before checking err can hide failures.",
		Exercise: Exercise{
			Prompt:       "Write a function that returns an error when given a negative number and prints the error in main().",
			Requirements: []string{"Return (int, error).", "Use errors.New to create the error.", "Check err and print it before printing the value."},
			Hint:         "Return early with 'return 0, errors.New(\"negative number\")'.",
		},
	},
	"custom-errors": {
		Intro:    "Define your own error types to carry structured context.",
		Concepts: []string{"custom error types", "Error() string method", "errors.As", "type assertions"},
		Explanation: []string{
			"Any type with an Error() string method satisfies the error interface.",
			"Custom error structs can carry fields such as the invalid value or a code.",
			"Use errors.As to extract a specific custom error type from an error chain.",
		},
		Mistake: "Error() should return a clear message; calling it should never panic or modify state.",
		Exercise: Exercise{
			Prompt:       "Create a custom ValidationError struct storing a Field name and implement Error() for it.",
			Requirements: []string{"Define ValidationError with a Field string.", "Implement Error() string.", "Return and print the error from a function."},
			Hint:         "Format the message with fmt.Sprintf in Error(), such as \"invalid field: %s\".",
		},
	},
	"goroutines": {
		Intro:    "Run functions concurrently with lightweight goroutines.",
		Concepts: []string{"go keyword", "concurrent execution", "synchronization", "function calls as goroutines"},
		Explanation: []string{
			"Prefixing a function call with 'go' starts it in a new goroutine.",
			"The main function does not wait for goroutines; it must synchronize with them when needed.",
			"Goroutines are cheap, so Go programs commonly run many at once.",
		},
		Mistake: "If main returns before goroutines finish, their work is lost; coordinate with channels or WaitGroups.",
		Exercise: Exercise{
			Prompt:       "Launch three goroutines that each print a message and wait for them before main exits.",
			Requirements: []string{"Use the go keyword.", "Use a sync.WaitGroup or channel to wait.", "Run the program several times to observe ordering."},
			Hint:         "Call wg.Add(1) before each goroutine and wg.Done() at the end of it.",
		},
	},
	"channels": {
		Intro:    "Send values safely between goroutines using channels.",
		Concepts: []string{"make(chan T)", "sending with <-", "receiving from channels", "blocking behavior"},
		Explanation: []string{
			"Channels are typed conduits that let goroutines communicate and synchronize.",
			"Sending and receiving on an unbuffered channel blocks until both sides are ready.",
			"Closing a channel signals that no more values will be sent.",
		},
		Mistake: "Sending to an unbuffered channel with no receiver ready blocks forever (a deadlock).",
		Exercise: Exercise{
			Prompt:       "Create a channel, send the string \"done\" from a goroutine, and receive it in main().",
			Requirements: []string{"Use make(chan string).", "Send from a goroutine.", "Receive and print the value in main()."},
			Hint:         "The receive can be 'msg := <-ch'; deadlocks are avoided because the send runs in a goroutine.",
		},
	},
	"channel-buffering": {
		Intro:    "Let channels hold a limited number of values using buffers.",
		Concepts: []string{"buffered channels", "capacity", "non-blocking sends while space remains"},
		Explanation: []string{
			makeBufferedExplanation(),
			"A buffered channel allows sends to complete without a receiver until the buffer is full.",
		},
		Mistake: "Sending more values than the buffer capacity without a receiver will block.",
		Exercise: Exercise{
			Prompt:       "Create a buffered channel with capacity 2, send two values, then receive and print both.",
			Requirements: []string{"Use make(chan int, 2).", "Send values before receiving.", "Print both received values."},
			Hint:         "Because the buffer holds two items, both sends succeed before any receive happens.",
		},
	},
	"channel-synchronization": {
		Intro:    "Use channels to wait for a goroutine to finish its work.",
		Concepts: []string{"signalling with channels", "blocking receive", "done channels"},
		Explanation: []string{
			"A receive from a channel blocks until a value is sent, which makes channels useful for waiting.",
			"Having a worker send on a done channel tells main that the work is complete.",
			"This pattern is simple for one-off synchronization; WaitGroups scale better for many workers.",
		},
		Mistake: "If the worker never sends on the done channel, the receiver blocks forever.",
		Exercise: Exercise{
			Prompt:       "Start a goroutine that prints \"working...\" and then signals a done channel; wait for it in main.",
			Requirements: []string{"Use a done channel of type chan bool or chan struct{}.", "Send after printing.", "Receive in main() before exiting."},
			Hint:         "Using chan struct{} and sending struct{}{} is a common idiom for signals.",
		},
	},
	"channel-directions": {
		Intro:    "Restrict channels to send-only or receive-only parameters for safer APIs.",
		Concepts: []string{"send-only chan<-", "receive-only <-chan", "channel conversion"},
		Explanation: []string{
			"A function parameter can specify a send-only channel (chan<- T) or a receive-only channel (<-chan T).",
			"Directional channels document intent and prevent accidental misuse inside a function.",
			"Go converts a bidirectional channel to a directional one automatically when passing it.",
		},
		Mistake: "Trying to receive from a send-only channel is a compile error.",
		Exercise: Exercise{
			Prompt:       "Write a function that accepts a send-only string channel, sends \"ping\", and call it from main.",
			Requirements: []string{"Use the parameter type chan<- string.", "Send \"ping\" inside the function.", "Receive and print it in main()."},
			Hint:         "Create a normal chan string in main and pass it to the function.",
		},
	},
	"select": {
		Intro:    "Wait on multiple channel operations at once with select.",
		Concepts: []string{"select statement", "multiple channel cases", "time.After", "default case"},
		Explanation: []string{
			"select waits until one of its channel cases is ready and then runs that case.",
			"If multiple cases are ready, Go chooses one at random.",
			"Combining select with time.After is a common way to add timeouts.",
		},
		Mistake: "A select with no ready case and no default blocks until one becomes ready.",
		Exercise: Exercise{
			Prompt:       "Use select to wait for either a value on a channel or a 200ms timeout, and print which happened.",
			Requirements: []string{"Create a channel and a goroutine that sends after 100ms or never sends.", "Use select with two cases.", "Print the chosen case."},
			Hint:         "One case receives from the channel; the other receives from time.After(200 * time.Millisecond).",
		},
	},
	"timeouts": {
		Intro:    "Limit how long you wait for work with timeouts.",
		Concepts: []string{"time.After", "select timeouts", "resilient waiting"},
		Explanation: []string{
			"A timeout is implemented by selecting between the operation's result channel and time.After.",
			"If the timeout fires first, the program can move on instead of waiting forever.",
			"Timeouts are essential when talking to external systems that may be slow or unavailable.",
		},
		Mistake: "A timeout does not automatically stop the other goroutine; it only stops waiting for its result.",
		Exercise: Exercise{
			Prompt:       "Simulate a slow operation taking 300ms and wrap it in a 100ms timeout so the timeout case is printed.",
			Requirements: []string{"Send a result from a goroutine after a sleep.", "Use select with time.After(100 * time.Millisecond).", "Print \"timeout\" when the timeout wins."},
			Hint:         "Swap the timeout to a larger value to see the result case instead.",
		},
	},
	"non-blocking-channel-operations": {
		Intro:    "Try channel operations without waiting using select with default.",
		Concepts: []string{"default case", "non-blocking send", "non-blocking receive"},
		Explanation: []string{
			"Adding a default case to select makes the select non-blocking when no channel is ready.",
			"This is useful for polling, dropping work, or checking whether a channel has a value.",
			"Use it carefully: a busy loop of non-blocking checks can waste CPU.",
		},
		Mistake: "Forgetting the default case turns a non-blocking check into a blocking wait.",
		Exercise: Exercise{
			Prompt:       "Create an empty buffered channel and check non-blockingly whether it has a message.",
			Requirements: []string{"Use select with a receive case and a default case.", "Print \"no message\" in default.", "Run the program."},
			Hint:         "An empty channel's receive case is not ready, so default runs immediately.",
		},
	},
	"closing-channels": {
		Intro:    "Signal that no more values will be sent by closing a channel.",
		Concepts: []string{"close(ch)", "two-value receive", "range over closed channels"},
		Explanation: []string{
			"close tells receivers that no more values will arrive on a channel.",
			"A receive from a closed channel immediately returns the zero value; the second return value is false.",
			"Only the sender should close a channel, and sending on a closed channel panics.",
		},
		Mistake: "Closing a channel from the receiver side or closing it twice causes a panic.",
		Exercise: Exercise{
			Prompt:       "Send two jobs on a channel, close it, and use a two-value receive to detect when it is drained.",
			Requirements: []string{"Send jobs in a goroutine and close the channel there.", "Loop receiving with 'v, ok := <-ch'.", "Print when no more jobs remain."},
			Hint:         "Stop the loop when ok is false.",
		},
	},
	"range-over-channels": {
		Intro:    "Read values from a channel until it is closed using range.",
		Concepts: []string{"range over channels", "automatic close detection", "draining channels"},
		Explanation: []string{
			"Ranging over a channel receives values until the channel is closed and drained.",
			"The loop ends automatically when close is called and no buffered values remain.",
			"The sender is responsible for closing the channel when it is finished.",
		},
		Mistake: "Ranging over a channel that is never closed blocks forever.",
		Exercise: Exercise{
			Prompt:       "Send \"one\" and \"two\" on a channel, close it in the sender, and range over it in main to print each value.",
			Requirements: []string{"Send both values in a goroutine.", "Close the channel after sending.", "Use a range loop to print the values."},
			Hint:         "Remember to close the channel after the sends, not before.",
		},
	},
	"timers": {
		Intro:    "Schedule a single future event with a timer.",
		Concepts: []string{"time.NewTimer", "timer.C channel", "timer.Stop"},
		Explanation: []string{
			"time.NewTimer sends the current time on its C channel after the requested duration.",
			"Calling Stop prevents a timer from firing if it has not fired yet.",
			"Timers are useful for one-shot delays and deadlines.",
		},
		Mistake: "Stopping a timer that already fired returns false and does not drain its channel; check the return value when needed.",
		Exercise: Exercise{
			Prompt:       "Create a timer for 100ms, wait for it, and print \"timer fired\".",
			Requirements: []string{"Use time.NewTimer.", "Receive from timer.C.", "Print a message after it fires."},
			Hint:         "Reading from timer.C blocks until the duration has passed.",
		},
	},
	"tickers": {
		Intro:    "Run code repeatedly at regular intervals with a ticker.",
		Concepts: []string{"time.NewTicker", "ticker.C", "ticker.Stop"},
		Explanation: []string{
			"A ticker sends the current time on its C channel at fixed intervals.",
			"Tickers repeat until you stop them with Stop, which releases resources.",
			"Use a counter or another condition to decide when to stop ticking.",
		},
		Mistake: "Forgetting to call ticker.Stop leaks the ticker and its goroutine.",
		Exercise: Exercise{
			Prompt:       "Print a tick three times at 100ms intervals using a ticker, then stop it.",
			Requirements: []string{"Use time.NewTicker(100 * time.Millisecond).", "Stop the ticker with defer.", "Range over ticker.C and break after three ticks."},
			Hint:         "Keep a counter and break out of the loop when it reaches 3.",
		},
	},
	"worker-pools": {
		Intro:    "Process many jobs concurrently with a fixed pool of workers.",
		Concepts: []string{"worker goroutines", "jobs channel", "results channel", "closing channels"},
		Explanation: []string{
			"A worker pool starts a fixed number of goroutines that all read jobs from the same channel.",
			"The jobs channel distributes work, and a results channel collects the outcomes.",
			"Closing the jobs channel tells workers there is no more work.",
		},
		Mistake: "Forgetting to close the jobs channel leaves workers waiting forever, so the results collector never finishes.",
		Exercise: Exercise{
			Prompt:       "Create a pool of two workers that process numbers 1-4 from a jobs channel and print each result.",
			Requirements: []string{"Use one jobs channel and one results channel.", "Start two worker goroutines.", "Close the jobs channel after sending all jobs."},
			Hint:         "Use a WaitGroup or close the results channel after workers finish to signal the collector.",
		},
	},
	"waitgroups": {
		Intro:    "Wait for a group of goroutines to finish with sync.WaitGroup.",
		Concepts: []string{"sync.WaitGroup", "Add and Done", "Wait"},
		Explanation: []string{
			"wg.Add(n) records how many goroutines to wait for.",
			"Each goroutine calls wg.Done() when it finishes, and wg.Wait() blocks until the counter reaches zero.",
			"WaitGroups are ideal when you do not need results back from the goroutines.",
		},
		Mistake: "Calling wg.Add inside the goroutine can race with wg.Wait; call Add before launching the goroutine.",
		Exercise: Exercise{
			Prompt:       "Launch three goroutines that each sleep briefly and print their number, then wait for all of them.",
			Requirements: []string{"Use sync.WaitGroup.", "Call Add before starting each goroutine.", "Call Done inside and Wait in main."},
			Hint:         "Pass the worker number as an argument to the goroutine function to avoid capturing a loop variable.",
		},
	},
	"rate-limiting": {
		Intro:    "Control how frequently work happens using tickers and rate limiters.",
		Concepts: []string{"time.Ticker", "rate limiting", "bursts", "time.Tick"},
		Explanation: []string{
			"Receiving from a ticker channel before each request spaces requests evenly over time.",
			"Bursts allow several requests immediately when spare capacity exists.",
			"Rate limiting protects services from being overwhelmed and keeps resource use predictable.",
		},
		Mistake: "Creating a new ticker per request instead of reusing one defeats steady rate limiting.",
		Exercise: Exercise{
			Prompt:       "Print five requests at 100ms intervals using a ticker.",
			Requirements: []string{"Create one ticker before the loop.", "Wait for a tick before each request.", "Stop the ticker when done."},
			Hint:         "Loop five times, receive from ticker.C, then print the request number.",
		},
	},
	"atomic-counters": {
		Intro:    "Update shared counters safely with the sync/atomic package.",
		Concepts: []string{"atomic.Int64", "Add", "Load", "concurrent increments"},
		Explanation: []string{
			"Atomic operations update values indivisible from the perspective of other goroutines.",
			"atomic.Int64 provides Add and Load methods that are safe for concurrent use.",
			"Without atomics, concurrent increments can race and lose updates.",
		},
		Mistake: "Mixing atomic and non-atomic access to the same variable is still a data race.",
		Exercise: Exercise{
			Prompt:       "Increment an atomic counter from two goroutines 100 times each and print the final value.",
			Requirements: []string{"Use atomic.Int64.", "Wait for both goroutines with a WaitGroup.", "Print the value with Load()."},
			Hint:         "The expected total is 200.",
		},
	},
	"mutexes": {
		Intro:    "Protect shared maps and state with sync.Mutex.",
		Concepts: []string{"sync.Mutex", "Lock and Unlock", "critical sections", "defer Unlock"},
		Explanation: []string{
			"A mutex ensures only one goroutine enters a critical section at a time.",
			"Lock before reading or writing shared state and Unlock as soon as you are done.",
			"Using 'defer mu.Unlock()' helps avoid forgetting to unlock on every path.",
		},
		Mistake: "Copying a mutex or forgetting to unlock causes deadlocks or data races.",
		Exercise: Exercise{
			Prompt:       "Protect a map with a mutex while two goroutines add 50 keys each, then print the map length.",
			Requirements: []string{"Use sync.Mutex.", "Lock around every map write.", "Wait for goroutines and print len(m)."},
			Hint:         "Use unique key names per goroutine, such as fmt.Sprintf(\"a%d\", i).",
		},
	},
	"stateful-goroutines": {
		Intro:    "Own shared state in a single goroutine and communicate through channels.",
		Concepts: []string{"state ownership", "request channels", "select loop", "channels vs mutexes"},
		Explanation: []string{
			"Instead of locking shared data, one goroutine owns the state and handles requests over channels.",
			"Read and write requests carry a reply channel so the caller can receive the answer.",
			"A select loop processes whichever request arrives while keeping state access serialized.",
		},
		Mistake: "Forgetting to send a reply on the response channel makes the requesting goroutine block forever.",
		Exercise: Exercise{
			Prompt:       "Build a goroutine that owns an integer counter and handles increment requests over a channel.",
			Requirements: []string{"Use a request channel.", "Process requests in a select or receive loop.", "Read the final value via a reply channel."},
			Hint:         "A request struct can hold a reply chan int so the caller gets the new counter value.",
		},
	},
	"sorting": {
		Intro:    "Sort slices of built-in types using the sort package.",
		Concepts: []string{"sort.Strings", "sort.Ints", "sort.Float64s", "sort.IsSorted"},
		Explanation: []string{
			"The sort package sorts common slices in place with helpers like sort.Strings and sort.Ints.",
			"sort.IsSorted checks whether a slice is already in ascending order.",
			"Sorting mutates the original slice rather than returning a new one.",
		},
		Mistake: "Expecting the original order after sorting in place; make a copy first if you need the original.",
		Exercise: Exercise{
			Prompt:       "Sort a slice of floats and check with sort.Float64sAreSorted whether it is sorted.",
			Requirements: []string{"Use sort.Float64s.", "Use sort.Float64sAreSorted.", "Print the sorted slice and the boolean result."},
			Hint:         "Import the sort package and pass a []float64 to both functions.",
		},
	},
	"sorting-by-functions": {
		Intro:    "Sort custom data by providing a comparison function.",
		Concepts: []string{"sort.Slice", "less function", "struct slices", "custom ordering"},
		Explanation: []string{
			"sort.Slice sorts any slice using a less function that reports whether element i comes before j.",
			"The less function receives indices, so it can compare fields of structs.",
			"You can sort by length, age, name, or any custom rule.",
		},
		Mistake: "Off-by-one or inconsistent less functions produce unpredictable ordering.",
		Exercise: Exercise{
			Prompt:       "Sort a slice of names by their length using sort.Slice.",
			Requirements: []string{"Use sort.Slice.", "Compare len(names[i]) < len(names[j]).", "Print the sorted names."},
			Hint:         "Longer or shorter ties keep their relative order only if your less function is strict.",
		},
	},
	"panic": {
		Intro:    "Understand when Go panics and why they stop normal execution.",
		Concepts: []string{"panic()", "stack traces", "unrecoverable errors", "error values vs panics"},
		Explanation: []string{
			"Calling panic stops normal execution immediately and starts unwinding the stack.",
			"Go prints a stack trace and exits with a non-zero status unless a deferred function recovers.",
			"Idiomatic Go prefers returning errors for expected failures and reserves panics for programmer bugs.",
		},
		Mistake: "Using panic for ordinary error handling makes programs harder to control and test.",
		Exercise: Exercise{
			Prompt:       "Add a check that panics if a variable is negative, then test it with -1 and with 5.",
			Requirements: []string{"Use panic() inside an if statement.", "Run once with -1 to see the panic.", "Run with 5 to see normal completion."},
			Hint:         "A panic message like \"negative value\" appears at the top of the stack trace.",
		},
	},
	"defer": {
		Intro:    "Schedule cleanup work to run when a function returns.",
		Concepts: []string{"defer keyword", "LIFO execution order", "resource cleanup", "deferred calls"},
		Explanation: []string{
			"Deferred function calls run when the surrounding function returns, even if it returns early.",
			"Multiple defers run in last-in-first-out order.",
			"Defer is commonly used to close files, unlock mutexes, and flush buffers.",
		},
		Mistake: "Defer runs at function return, not block exit; placing it inside a loop can delay cleanup longer than expected.",
		Exercise: Exercise{
			Prompt:       "Use two deferred calls that print \"first\" and \"second\", then observe their order.",
			Requirements: []string{"Use defer twice in main().", "Run the program.", "Explain why the output is reversed."},
			Hint:         "Defers execute in LIFO order, so the last deferred call runs first.",
		},
	},
	"recover": {
		Intro:    "Catch a panic in a deferred function so the program can keep running.",
		Concepts: []string{"recover()", "deferred functions", "panic recovery", "error conversion"},
		Explanation: []string{
			"recover stops a panic only when called directly from a deferred function.",
			"It returns the value passed to panic, or nil if no panic occurred.",
			"Recovery is useful at program boundaries such as servers or workers, but should not hide bugs silently.",
		},
		Mistake: "Calling recover outside a deferred function returns nil and does not stop the panic.",
		Exercise: Exercise{
			Prompt:       "Write a function that panics and a deferred function that recovers and prints the panic value.",
			Requirements: []string{"Use defer with an anonymous function.", "Call recover() inside it.", "Print the recovered value."},
			Hint:         "If r := recover(); r != nil { fmt.Println(\"recovered:\", r) }.",
		},
	},
	"string-functions": {
		Intro:    "Manipulate strings with the standard strings package.",
		Concepts: []string{"strings.Contains", "strings.Split", "strings.Join", "strings.Replace"},
		Explanation: []string{
			"The strings package provides simple functions for searching, splitting, joining, and changing case.",
			"Most string functions return new strings because Go strings are immutable.",
			"Strings count bytes and runes; functions like len and strings.Count reflect that.",
		},
		Mistake: "strings are immutable, so a function that returns a new string must be assigned to a variable to keep the change.",
		Exercise: Exercise{
			Prompt:       "Take the sentence \"go is fun\" and print it in uppercase with spaces replaced by hyphens.",
			Requirements: []string{"Use strings.ToUpper and strings.ReplaceAll.", "Print the final string.", "Run the program."},
			Hint:         "strings.ReplaceAll(s, \" \", \"-\") replaces every space.",
		},
	},
	"string-formatting": {
		Intro:    "Format values precisely with fmt.Printf verbs and width controls.",
		Concepts: []string{"format verbs %v %+v %#v", "width and precision", "%q and %x", "fmt.Sprintf"},
		Explanation: []string{
			"Format verbs control how values are printed: %v is the default, %+v includes field names, and %#v shows Go syntax.",
			"Width and precision specifiers align columns and round floats.",
			"fmt.Sprintf builds a formatted string instead of printing it directly.",
		},
		Mistake: "Passing the wrong type for a verb produces weird output such as %!d(string=...).",
		Exercise: Exercise{
			Prompt:       "Print a float rounded to two decimal places and a string padded to width 8 using fmt.Printf.",
			Requirements: []string{"Use %.2f for the float.", "Use %8s for right-aligned string padding.", "Run and inspect the alignment."},
			Hint:         "fmt.Printf(\"%.2f|%8s|\\n\", 3.14159, \"go\") shows both effects.",
		},
	},
	"text-templates": {
		Intro:    "Generate text dynamically with Go's text/template package.",
		Concepts: []string{"template.New", "Parse and Execute", "{{.Field}} actions", "control structures"},
		Explanation: []string{
			"Templates separate fixed text from dynamic values using {{ }} actions.",
			"Parse a template once, then Execute it with different data values.",
			"Templates support conditionals and loops, making them useful for reports and generated files.",
		},
		Mistake: "Template placeholders are case-sensitive and must match exported struct fields or map keys exactly.",
		Exercise: Exercise{
			Prompt:       "Create a template that prints \"Hello, {{.Name}}!\" and execute it with your name.",
			Requirements: []string{"Parse the template with template.Must.", "Execute it to os.Stdout.", "Run the program."},
			Hint:         "Use template.New(\"greeting\").Parse(\"Hello, {{.Name}}!\") and pass map[string]string{\"Name\": \"Bola\"}.",
		},
	},
	"regular-expressions": {
		Intro:    "Match and extract patterns with the regexp package.",
		Concepts: []string{"regexp.MustCompile", "MatchString", "FindString", "FindStringSubmatch"},
		Explanation: []string{
			"regexp compiles a pattern into a Regexp value that can be reused for matching.",
			"Find methods return matched text or indices; submatches expose capture groups.",
			"Compile patterns once rather than inside loops for better performance.",
		},
		Mistake: "The regexp package uses RE2 syntax, which does not support backtracking features like lookahead.",
		Exercise: Exercise{
			Prompt:       "Write a regexp that extracts the digits from \"order-42\" and print the match.",
			Requirements: []string{"Use regexp.MustCompile with a digit pattern.", "Use FindString.", "Print the extracted digits."},
			Hint:         "The pattern \"[0-9]+\" matches one or more digits.",
		},
	},
	"json": {
		Intro:    "Encode and decode JSON with the encoding/json package.",
		Concepts: []string{"json.Marshal", "json.Unmarshal", "struct tags", "maps and slices"},
		Explanation: []string{
			"json.Marshal converts Go values into JSON bytes; json.Unmarshal parses JSON back into Go values.",
			"Struct tags like `json:\"name\"` control the JSON key names.",
			"Numbers decoded into interface{} become float64, so typed structs are often clearer.",
		},
		Mistake: "Only exported struct fields (capitalized) are included when marshaling to JSON.",
		Exercise: Exercise{
			Prompt:       "Define a struct with a json tag, marshal it to JSON, and print the result.",
			Requirements: []string{"Use an exported field with a json tag.", "Call json.Marshal and handle the error.", "Print the JSON string."},
			Hint:         "Use a field like Name string `json:\"name\"` and fmt.Println(string(data)).",
		},
	},
	"xml": {
		Intro:    "Read and write XML using encoding/xml struct tags.",
		Concepts: []string{"xml.Unmarshal", "xml.MarshalIndent", "XML struct tags", "nested elements"},
		Explanation: []string{
			"encoding/xml maps XML elements to struct fields using tags like `xml:\"name\"`.",
			"xml.Unmarshal parses XML bytes into typed structs; xml.MarshalIndent produces readable XML.",
			"Attributes and nested elements are described with tag options and nested structs or slices.",
		},
		Mistake: "Unmarshal only fills exported fields, and mismatched tag names silently leave fields empty.",
		Exercise: Exercise{
			Prompt:       "Create a struct representing an XML <book id=\"1\"><title>Go</title></book> and marshal it.",
			Requirements: []string{"Add xml tags for the element and attribute.", "Use xml.MarshalIndent.", "Print the XML with the header."},
			Hint:         "Use XMLName xml.Name `xml:\"book\"` and an ID attribute tag `xml:\"id,attr\"`.",
		},
	},
	"time": {
		Intro:    "Work with dates, durations, and time zones using the time package.",
		Concepts: []string{"time.Now", "time.Date", "durations", "extracting date components"},
		Explanation: []string{
			"time.Time represents an instant; methods like Year(), Month(), and Weekday() extract components.",
			"time.Duration represents elapsed time and supports arithmetic with hours, minutes, and seconds.",
			"Time values are comparable and know their location, such as UTC.",
		},
		Mistake: "Formatting time with time.Format uses Go's reference layout, not strftime-style codes.",
		Exercise: Exercise{
			Prompt:       "Print the current year and weekday using time.Now().",
			Requirements: []string{"Store time.Now() in a variable.", "Print now.Year() and now.Weekday().", "Run the program."},
			Hint:         "fmt.Println(now.Year(), now.Weekday()) prints both values.",
		},
	},
	"epoch": {
		Intro:    "Convert between time values and Unix timestamps.",
		Concepts: []string{"Unix seconds", "UnixMilli", "UnixNano", "time.Unix"},
		Explanation: []string{
			"Unix time counts seconds (or milliseconds/nanoseconds) since January 1, 1970 UTC.",
			"Methods like Unix(), UnixMilli(), and UnixNano() convert a time.Time to an integer timestamp.",
			"time.Unix(sec, nsec) constructs a time.Time from epoch seconds and nanoseconds.",
		},
		Mistake: "Unix() truncates sub-second precision; use UnixMilli or UnixNano when you need finer resolution.",
		Exercise: Exercise{
			Prompt:       "Convert the current time to Unix seconds and back to a time.Time, then print both.",
			Requirements: []string{"Use time.Now().Unix().", "Use time.Unix(sec, 0).", "Print both the timestamp and converted time."},
			Hint:         "The converted time is in your local location; call .UTC() if you want UTC output.",
		},
	},
	"time-formatting-parsing": {
		Intro:    "Format and parse time strings using Go's reference layout.",
		Concepts: []string{"time.Format", "time.Parse", "reference layout 2006-01-02", "custom layouts"},
		Explanation: []string{
			"Go layouts use the specific reference time Mon Jan 2 15:04:05 MST 2006 instead of letter codes.",
			"time.Format converts a Time to a string according to the layout.",
			"time.Parse reads a string using the same layout concept and returns an error on mismatch.",
		},
		Mistake: "Using the wrong layout characters (for example 12-hour vs 24-hour) causes parsing errors or unexpected values.",
		Exercise: Exercise{
			Prompt:       "Format a fixed time as \"2006-01-02\" and parse it back.",
			Requirements: []string{"Create a time with time.Date.", "Format it with the layout \"2006-01-02\".", "Parse the formatted string and print the result."},
			Hint:         "Use parsed, err := time.Parse(\"2006-01-02\", s) and check err.",
		},
	},
	"random-numbers": {
		Intro:    "Generate pseudo-random numbers with math/rand/v2.",
		Concepts: []string{"rand.IntN", "rand.Float64", "seeding and randomness", "non-cryptographic randomness"},
		Explanation: []string{
			"math/rand/v2 provides functions like rand.IntN for random integers and rand.Float64 for floats.",
			"Modern Go seeds the global generator automatically, so results differ between runs.",
			"Pseudo-random numbers are suitable for simulations and games, not for cryptography.",
		},
		Mistake: "Using math/rand for security tokens is unsafe; use crypto/rand for cryptographic randomness.",
		Exercise: Exercise{
			Prompt:       "Generate and print five random integers between 1 and 10.",
			Requirements: []string{"Use rand.IntN(10) + 1.", "Loop five times.", "Print each number."},
			Hint:         "Import math/rand/v2 and call rand.IntN(10) + 1 inside the loop.",
		},
	},
	"number-parsing": {
		Intro:    "Convert strings to numbers safely with the strconv package.",
		Concepts: []string{"strconv.ParseFloat", "strconv.ParseInt", "strconv.Atoi", "handling parse errors"},
		Explanation: []string{
			"strconv.ParseFloat and ParseInt turn strings into numeric values and return an error when the text is invalid.",
			"Always check the error before relying on the parsed value.",
			"ParseInt lets you choose the base and bit size of the result.",
		},
		Mistake: "Ignoring the parse error leaves the value at its zero value even when the input was invalid.",
		Exercise: Exercise{
			Prompt:       "Parse the string \"3.14\" as a float and print the value multiplied by 2.",
			Requirements: []string{"Use strconv.ParseFloat with bitSize 64.", "Handle the error.", "Print the doubled value."},
			Hint:         "ParseFloat returns (float64, error), so check err before doing math.",
		},
	},
	"url-parsing": {
		Intro:    "Break URLs into their components with net/url.",
		Concepts: []string{"url.Parse", "scheme and host", "path and query", "url.Values"},
		Explanation: []string{
			"url.Parse splits a URL string into structured fields such as Scheme, Host, and Path.",
			"Query parameters are accessible through u.Query() as url.Values.",
			"ParseRequestURI is a stricter variant for request targets.",
		},
		Mistake: "url.Parse is lenient and may accept malformed URLs; validate the fields you depend on.",
		Exercise: Exercise{
			Prompt:       "Parse https://example.com:8080/docs?lang=go and print the host, path, and lang query value.",
			Requirements: []string{"Use url.Parse and check the error.", "Print u.Hostname() and u.Path.", "Print u.Query().Get(\"lang\")."},
			Hint:         "u.Query().Get returns the first value for a key.",
		},
	},
	"sha256-hashes": {
		Intro:    "Compute SHA-256 hashes with crypto/sha256.",
		Concepts: []string{"sha256.Sum256", "sha256.New", "fmt %x formatting", "hashing vs encryption"},
		Explanation: []string{
			"sha256.Sum256 returns a fixed-size 32-byte hash of the input bytes.",
			"Formatting the hash with %x produces a readable hexadecimal string.",
			"Hashing is one-way; it verifies integrity but cannot be reversed to recover the input.",
		},
		Mistake: "Hashing is not encryption and should not be used alone for password storage without a salt and slow KDF.",
		Exercise: Exercise{
			Prompt:       "Hash the string \"gophl\" with sha256.Sum256 and print it in hex.",
			Requirements: []string{"Use sha256.Sum256([]byte(\"gophl\")).", "Print with fmt.Printf(\"%x\\n\", sum).", "Run the program."},
			Hint:         "Sum256 returns an array [32]byte, which %x formats as 64 hex characters.",
		},
	},
	"base64-encoding": {
		Intro:    "Encode and decode binary data as text using base64.",
		Concepts: []string{"base64.StdEncoding", "URL encoding", "EncodeToString", "DecodeString"},
		Explanation: []string{
			"base64 encodes arbitrary bytes using a 64-character alphabet so data can travel safely as text.",
			"StdEncoding uses + and /, while URLEncoding uses - and _ for URL-safe output.",
			"DecodeString reverses the process and returns an error for malformed input.",
		},
		Mistake: "Base64 is encoding, not encryption; anyone can decode it.",
		Exercise: Exercise{
			Prompt:       "Encode the string \"go\" with base64.StdEncoding and decode it back.",
			Requirements: []string{"Use EncodeToString([]byte(\"go\")).", "Decode the result with DecodeString.", "Print the encoded and decoded strings."},
			Hint:         "The encoded form of \"go\" is \"Z28=\".",
		},
	},
	"reading-files": {
		Intro:    "Read files using os.ReadFile, os.Open, and buffered I/O.",
		Concepts: []string{"os.ReadFile", "os.Open", "io.Reader", "seeking and scanning"},
		Explanation: []string{
			"os.ReadFile loads an entire file into memory when the file is small.",
			"os.Open gives a File you can read in chunks, seek within, or wrap in a buffered scanner.",
			"Always check errors after opening and reading files, and close files when done.",
		},
		Mistake: "Forgetting to handle read errors or close opened files can cause panics and resource leaks.",
		Exercise: Exercise{
			Prompt:       "Read the provided temp/dat file and print its number of lines instead of its contents.",
			Requirements: []string{"Open the file returned by a helper path.", "Count newline characters or use bufio.Scanner.", "Print the line count."},
			Hint:         "bufio.NewScanner increments a counter each time Scan returns true.",
		},
	},
	"writing-files": {
		Intro:    "Write text and bytes to files with os.WriteFile and buffered writers.",
		Concepts: []string{"os.WriteFile", "os.Create", "bufio.Writer", "Flush and Sync"},
		Explanation: []string{
			"os.WriteFile writes a complete byte slice to a file in one call, creating or truncating it.",
			"For incremental writes, use os.Create and methods like Write and WriteString.",
			"Buffered writers collect data in memory until Flush is called.",
		},
		Mistake: "Forgetting to Flush a bufio.Writer can leave data unwritten even though no error was reported.",
		Exercise: Exercise{
			Prompt:       "Write the line \"gophl\" to a file named notes.txt and then read it back to verify.",
			Requirements: []string{"Use os.WriteFile with []byte(\"gophl\\n\").", "Read it back with os.ReadFile.", "Print the contents."},
			Hint:         "Check the error on both operations and use a path in the current directory.",
		},
	},
	"line-filters": {
		Intro:    "Build a simple stdin-to-stdout filter that processes input line by line.",
		Concepts: []string{"bufio.Scanner", "os.Stdin", "scanner.Scan", "error checking"},
		Explanation: []string{
			"bufio.NewScanner(os.Stdin) reads input line by line with Scan().",
			"scanner.Text() returns the current line without the trailing newline.",
			"After the loop, check scanner.Err() to catch input errors.",
		},
		Mistake: "Scanner has a maximum token size; very long lines require a larger buffer or different reader.",
		Exercise: Exercise{
			Prompt:       "Modify the filter to print only lines that contain the word \"go\" (case-insensitive).",
			Requirements: []string{"Use strings.Contains(strings.ToLower(line), \"go\").", "Skip non-matching lines.", "Test with mixed-case input."},
			Hint:         "Wrap the existing uppercase conversion in an if statement.",
		},
	},
	"file-paths": {
		Intro:    "Build and inspect portable file paths with path/filepath.",
		Concepts: []string{"filepath.Join", "Dir and Base", "Ext", "filepath.Rel"},
		Explanation: []string{
			"filepath.Join builds paths using the operating system's separator and cleans up extra separators.",
			"Dir and Base split a path, while Ext extracts the filename extension.",
			"Rel computes a relative path between two paths, which is handy for portable projects.",
		},
		Mistake: "Hardcoding / or \\ instead of using filepath breaks on other operating systems.",
		Exercise: Exercise{
			Prompt:       "Use filepath.Join to build \"data\" + \"notes\" + \"today.txt\" and print the base name and extension.",
			Requirements: []string{"Use filepath.Join.", "Print filepath.Base and filepath.Ext of the result.", "Run the program."},
			Hint:         "The base name is today.txt and the extension is .txt.",
		},
	},
	"directories": {
		Intro:    "Create, list, and walk directories with the os and filepath packages.",
		Concepts: []string{"os.MkdirAll", "os.ReadDir", "filepath.WalkDir", "defer os.RemoveAll"},
		Explanation: []string{
			"os.MkdirAll creates a directory and any missing parents.",
			"os.ReadDir returns directory entries sorted by filename.",
			"filepath.WalkDir visits every file and directory under a root, including nested ones.",
		},
		Mistake: "Directory listings are filesystem-dependent; do not assume unsorted creation order.",
		Exercise: Exercise{
			Prompt:       "Create a directory called practice with two empty files inside and list it.",
			Requirements: []string{"Use os.MkdirAll and os.WriteFile.", "Read it with os.ReadDir.", "Print each entry name."},
			Hint:         "Clean up with defer os.RemoveAll(\"practice\") after creating it.",
		},
	},
	"temporary-files-and-directories": {
		Intro:    "Create temporary files and directories that clean up after themselves.",
		Concepts: []string{"os.CreateTemp", "os.MkdirTemp", "defer os.Remove", "filepath.Join"},
		Explanation: []string{
			"os.CreateTemp creates and opens a uniquely named temporary file with a prefix.",
			"os.MkdirTemp creates a unique temporary directory whose path you can share.",
			"Deferred Remove and RemoveAll calls clean up temporary resources when the function ends.",
		},
		Mistake: "Forgetting to remove temporary files leaves clutter on disk over time.",
		Exercise: Exercise{
			Prompt:       "Create a temporary file, write \"temp\" to it, then remove it with defer.",
			Requirements: []string{"Use os.CreateTemp(\"\", \"gophl\").", "Write bytes to it.", "Call defer os.Remove(f.Name())."},
			Hint:         "Remember to close the file before removing it for clarity, especially on Windows.",
		},
	},
	"embed-directive": {
		Intro:    "Bake files and folders into your Go binary at compile time.",
		Concepts: []string{"//go:embed directive", "string and []byte embedding", "embed.FS", "blank embed import"},
		Explanation: []string{
			"The //go:embed directive includes files matched relative to the Go source file in the compiled binary.",
			"You can embed into a string, []byte, or embed.FS for multiple files and directories.",
			"The embed package must be imported, even if only with a blank import, when using embed.FS.",
		},
		Mistake: "Embed paths cannot contain . or .. components, and the directive must be immediately above the variable it fills.",
		Exercise: Exercise{
			Prompt:       "Add a new text file in the embedded folder and read it with folder.ReadFile in the example.",
			Requirements: []string{"Add the file under folder/.", "Update the //go:embed pattern to include it.", "Print its contents and run the program."},
			Hint:         "If the directive uses folder/*, any file inside folder is included, but verify the embed.FS path prefix.",
		},
	},
	"testing-and-benchmarking": {
		Intro:    "Write unit tests and benchmarks using Go's testing package.",
		Concepts: []string{"Test functions", "table-driven tests", "t.Run subtests", "Benchmark functions"},
		Explanation: []string{
			"Tests are functions named TestXxx that take *testing.T and live in *_test.go files.",
			"Table-driven tests list inputs and expected outputs in a slice and loop over them.",
			"Benchmarks are named BenchmarkXxx, take *testing.B, and measure repeated work with b.Loop().",
		},
		Mistake: "Test files only run with 'go test', not when you run the package's main function directly.",
		Exercise: Exercise{
			Prompt:       "Add a table-driven test case for IntMin(3, 5) and confirm all tests pass.",
			Requirements: []string{"Add {3, 5, 3} to the tests slice.", "Run the test example again.", "Verify the new subtest passes."},
			Hint:         "Each table entry is {a, b, want}; for a=3, b=5 the minimum is 3.",
		},
	},
	"command-line-arguments": {
		Intro:    "Read raw command-line arguments from os.Args.",
		Concepts: []string{"os.Args", "program name at index 0", "positional arguments", "indexing"},
		Explanation: []string{
			"os.Args is a slice where index 0 is the program path and later elements are the arguments.",
			"os.Args[1:] gives just the arguments without the program name.",
			"Check len(os.Args) before indexing to avoid a panic when too few arguments are supplied.",
		},
		Mistake: "Indexing os.Args without checking its length panics when the user supplies fewer arguments than expected.",
		Exercise: Exercise{
			Prompt:       "Print the number of arguments passed (excluding the program name) and then print the first one if present.",
			Requirements: []string{"Use len(os.Args)-1.", "Guard against zero arguments.", "Run with a few test arguments."},
			Hint:         "Check if len(os.Args) > 1 before accessing os.Args[1].",
		},
	},
	"command-line-flags": {
		Intro:    "Parse named options with the flag package.",
		Concepts: []string{"flag.String", "flag.Int", "flag.Bool", "flag.Parse"},
		Explanation: []string{
			"flag declarations return pointers, so dereference them after flag.Parse() to read values.",
			"Flags can be written as -name=value or -name value depending on the flag type.",
			"Calling flag.Parse() processes os.Args and leaves positional arguments in flag.Args().",
		},
		Mistake: "Flags placed after positional arguments are treated as positional arguments, not flags.",
		Exercise: Exercise{
			Prompt:       "Add a flag named -loud that defaults to false and prints a louder greeting when set.",
			Requirements: []string{"Declare the flag with flag.Bool.", "Call flag.Parse().", "Branch on the boolean value."},
			Hint:         "Use loud := flag.Bool(\"loud\", false, \"print loudly\") and test *loud.",
		},
	},
	"command-line-subcommands": {
		Intro:    "Support multiple subcommands, each with its own flag set.",
		Concepts: []string{"flag.NewFlagSet", "subcommand dispatch", "os.Args[1]", "per-command flags"},
		Explanation: []string{
			"flag.NewFlagSet creates an independent set of flags for each subcommand.",
			"The first positional argument selects the subcommand, and the remaining arguments are parsed by that subcommand.",
			"Each subcommand can define and validate its own options.",
		},
		Mistake: "Using the global flag set for subcommands makes their flags conflict; use NewFlagSet instead.",
		Exercise: Exercise{
			Prompt:       "Add a third subcommand named baz that prints \"baz\" and any trailing arguments.",
			Requirements: []string{"Create a new FlagSet for baz.", "Add a case in the switch on os.Args[1].", "Print its arguments."},
			Hint:         "Handle baz similarly to foo, even if it has no flags of its own.",
		},
	},
	"environment-variables": {
		Intro:    "Read, set, and list environment variables with the os package.",
		Concepts: []string{"os.Getenv", "os.Setenv", "os.Environ", "process environment"},
		Explanation: []string{
			"os.Getenv returns the value of a variable or an empty string if it is not set.",
			"os.Setenv changes the environment for the current process and its children.",
			"os.Environ returns all KEY=value pairs, which can be split and inspected.",
		},
		Mistake: "os.Getenv cannot distinguish between an unset variable and one set to an empty string; use os.LookupEnv when that matters.",
		Exercise: Exercise{
			Prompt:       "Read an environment variable named GOPHL_DEMO and print its value, defaulting to \"none\" when unset.",
			Requirements: []string{"Use os.LookupEnv.", "Print \"none\" if the variable is missing.", "Run once with and once without the variable."},
			Hint:         "value, ok := os.LookupEnv(\"GOPHL_DEMO\") and branch on ok.",
		},
	},
	"logging": {
		Intro:    "Emit structured and formatted log messages with the log package.",
		Concepts: []string{"log.Println", "log.New", "log flags", "structured logging via log/slog"},
		Explanation: []string{
			"log messages include a timestamp by default, making them useful for tracking events over time.",
			"log.New creates a custom logger with its own prefix, flags, and output writer.",
			"Go's log/slog package adds structured key-value logging for larger applications.",
		},
		Mistake: "Using fmt.Println for diagnostics in long-running programs loses timestamps and consistent formatting.",
		Exercise: Exercise{
			Prompt:       "Create a logger with the prefix \"gophl: \" and no timestamps, then log a message.",
			Requirements: []string{"Use log.New(os.Stdout, \"gophl: \", 0).", "Call Println on the logger.", "Run the program."},
			Hint:         "Passing 0 as the flag value removes the default date and time.",
		},
	},
	"http-client": {
		Intro:    "Make HTTP requests with the net/http package and read responses.",
		Concepts: []string{"http.Get", "response body", "defer resp.Body.Close", "bufio.Scanner on responses"},
		Explanation: []string{
			"http.Get sends a GET request and returns an HTTP response or an error.",
			"You must close resp.Body when finished so network resources are released.",
			"Reading the body with a scanner lets you process response lines one at a time.",
		},
		Mistake: "Forgetting to close the response body leaks connections and eventually blocks new requests.",
		Exercise: Exercise{
			Prompt:       "Request https://example.com and print only the HTTP status code.",
			Requirements: []string{"Use http.Get and close the body.", "Print resp.StatusCode.", "Handle request errors gracefully."},
			Hint:         "resp.StatusCode is an int; use fmt.Println(resp.StatusCode).",
		},
	},
	"http-server": {
		Intro:    "Serve HTTP responses with handlers and the default router.",
		Concepts: []string{"http.HandleFunc", "http.ResponseWriter", "*http.Request", "http.ListenAndServe"},
		Explanation: []string{
			"Handlers are functions with the signature func(w http.ResponseWriter, r *http.Request).",
			"http.HandleFunc registers a handler for a URL path on the default router.",
			"http.ListenAndServe starts accepting requests on a port and blocks until the server stops.",
		},
		Mistake: "A handler that writes nothing or writes after returning produces an empty response.",
		Exercise: Exercise{
			Prompt:       "Add a /time handler that responds with the current time using time.Now().Format(time.RFC3339).",
			Requirements: []string{"Register the handler with http.HandleFunc.", "Write the formatted time to w.", "Test it with curl from another terminal."},
			Hint:         "Import time and call fmt.Fprintf(w, \"%s\\n\", time.Now().Format(time.RFC3339)).",
		},
	},
	"tcp-server": {
		Intro:    "Accept TCP connections and exchange messages with net.Listen.",
		Concepts: []string{"net.Listen", "listener.Accept", "net.Conn", "goroutine per connection"},
		Explanation: []string{
			"net.Listen(\"tcp\", \":8090\") opens a TCP listener on a local port.",
			"Accept blocks until a client connects and returns a net.Conn for that client.",
			"Handling each connection in a goroutine lets the server serve multiple clients.",
		},
		Mistake: "Leaving connections open without closing them exhausts server resources.",
		Exercise: Exercise{
			Prompt:       "Change the server response to include the original message as well as the uppercase version.",
			Requirements: []string{"Keep a copy of the trimmed message.", "Format both versions in the ACK response.", "Test with netcat or a small Go client."},
			Hint:         "Build the response with fmt.Sprintf before writing it to the connection.",
		},
	},
	"context": {
		Intro:    "Cancel long-running work with context.Context.",
		Concepts: []string{"request context", "ctx.Done()", "cancellation", "context.Cause"},
		Explanation: []string{
			"Each HTTP request carries a context that is canceled when the client disconnects or the request ends.",
			"Selecting on ctx.Done() lets a handler stop waiting early instead of wasting time.",
			"ctx.Err() reports why the context was canceled.",
		},
		Mistake: "Ignoring ctx.Done() in long handlers means work continues even after the client has gone away.",
		Exercise: Exercise{
			Prompt:       "Add a second handler that waits 2 seconds using select on ctx.Done() and time.After, then returns \"done\".",
			Requirements: []string{"Use a select with both cases.", "Return early if the context is canceled.", "Test with curl and by cancelling it."},
			Hint:         "On the time.After case, write the response; on ctx.Done(), return an error response.",
		},
	},
	"spawning-processes": {
		Intro:    "Run external programs from Go with os/exec.",
		Concepts: []string{"exec.Command", "cmd.Output", "stdin/stdout pipes", "exit errors"},
		Explanation: []string{
			"exec.Command prepares an external program with its arguments without involving a shell.",
			"Output runs the command and returns its stdout or an error if it exits non-zero.",
			"Pipes let you feed input to a child process and read its output.",
		},
		Mistake: "Command arguments are passed individually, not as a single shell string; quoting rules of a shell do not apply.",
		Exercise: Exercise{
			Prompt:       "Run the command echo with two arguments and print its output.",
			Requirements: []string{"Use exec.Command(\"echo\", \"hello\", \"gophl\").", "Call Output and check the error.", "Print the output."},
			Hint:         "fmt.Print(string(out)) prints the bytes returned by Output.",
		},
	},
	"execing-processes": {
		Intro:    "Replace the current Go process with another program using syscall.Exec.",
		Concepts: []string{"exec.LookPath", "syscall.Exec", "process replacement", "Unix vs Windows"},
		Explanation: []string{
			"syscall.Exec replaces the current process image with another executable, so it never returns on success.",
			"exec.LookPath finds the absolute path of a command like ls.",
			"You pass the program name plus arguments and the environment to Exec.",
		},
		Mistake: "syscall.Exec is Unix-specific and does not exist on Windows; use os/exec for portable process spawning.",
		Exercise: Exercise{
			Prompt:       "Change the exec example to replace the process with the command \"echo\" and arguments hello from go.",
			Requirements: []string{"Look up echo with exec.LookPath.", "Pass echo, hello, from, go in args.", "Run the example and observe the output."},
			Hint:         "The first element of args must be the program name, followed by its arguments.",
		},
	},
	"signals": {
		Intro:    "Handle operating-system signals gracefully with signal.NotifyContext.",
		Concepts: []string{"signal.NotifyContext", "SIGINT and SIGTERM", "ctx.Done()", "graceful shutdown"},
		Explanation: []string{
			signalNotifyExplanation(),
			"Waiting on ctx.Done() blocks until one of the configured signals arrives.",
			"context.Cause reports the signal that canceled the context.",
		},
		Mistake: "Doing cleanup only after the blocking call can leave resources open when a signal arrives; use defer.",
		Exercise: Exercise{
			Prompt:       "Print a \"shutting down\" message before exiting after a signal is received.",
			Requirements: []string{"Add a print after ctx.Done().", "Run the example and let gophl send the interrupt.", "Confirm the message appears last."},
			Hint:         "Add fmt.Println(\"shutting down\") alongside the existing exiting message.",
		},
	},
	"exit": {
		Intro:    "Stop a program immediately with a specific exit status using os.Exit.",
		Concepts: []string{"os.Exit", "exit codes", "deferred calls skipped", "status 0 vs non-zero"},
		Explanation: []string{
			"os.Exit terminates the process immediately with the given status code.",
			"Deferred functions are not run when os.Exit is called.",
			"A zero status conventionally means success; non-zero indicates an error.",
		},
		Mistake: "Relying on deferred cleanup to run after os.Exit causes resources to be left unclosed.",
		Exercise: Exercise{
			Prompt:       "Change the exit status to 0 and observe the difference in the run result.",
			Requirements: []string{"Replace os.Exit(3) with os.Exit(0).", "Run the example.", "Note that the deferred print still does not run."},
			Hint:         "A zero exit status means success, though os.Exit still skips deferred calls.",
		},
	},
}

func makeBufferedExplanation() string {
	return "make(chan T, n) creates a channel with a buffer that can hold n values."
}

func signalNotifyExplanation() string {
	return "signal.NotifyContext returns a context that is canceled when one of the listed signals arrives."
}
