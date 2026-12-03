package interpreter

import "arkana/pkg/scanner"

type NativeFunc struct {
	name  string
	arity int
	fn    func(in *Interpreter, args []any) any
}

func (n *NativeFunc) Arity() int { return n.arity }
func (n *NativeFunc) Call(in *Interpreter, args []any) any {
	return n.fn(in, args)
}

// callNative wraps the native function call in a recover block to catch panics and convert them to RuntimeErrors
func callNative(fn *NativeFunc, in *Interpreter, args []any, paren scanner.Token) any {
	defer func() {
		if r := recover(); r != nil {
			if msg, ok := r.(string); ok {
				panic(RuntimeError{Token: paren, Message: msg})
			}
			panic(r)
		}
	}()
	return fn.Call(in, args)
}

// defineNative creates a new binding in the current environment for a native function
func (in *Interpreter) defineNative(name string, arity int, fn func(*Interpreter, []any) any) {
	in.env.Define(
		scanner.Token{Lexeme: name},
		kind(0),
		true,
		&NativeFunc{name: name, arity: arity, fn: fn},
	)
}

func (in *Interpreter) defineNatives() {
	in.defineNative("draw", 1, drawCard{}.Call)
	in.defineNative("scry", 1, scryCard)
	in.defineNative("oracle", 1, oracleAsk)
}
