package interpreter

import (
	"arkana/pkg/ast"
	"arkana/pkg/scanner"
	"fmt"
)

// Evaluate walks the tree post-order and returns the node's value
func (in *Interpreter) Evaluate(e ast.Expr) any {
	switch n := e.(type) {
	case ast.Variable:
		return in.env.Get(n.Name)
	case ast.Assign:
		value := in.Evaluate(n.Value)
		return in.env.Assign(n.Name, value)
	case ast.Literal:
		if str, ok := n.Value.(string); ok {
			return unescape(str)
		}

		return n.Value
	case ast.Grouping:
		return in.Evaluate(n.Expression)
	case ast.CallExpr:
		callee := in.Evaluate(n.Callee)

		args := make([]any, 0, len(n.Args))
		for _, arg := range n.Args {
			args = append(args, in.Evaluate(arg)) // left to right, in the caller's environment
		}

		fn, isCallable := callee.(Callable)
		if !isCallable {
			panic(RuntimeError{Token: n.Paren, Message: "Can only call functions."})
		}

		if len(args) != fn.Arity() {
			panic(RuntimeError{
				Token:   n.Paren,
				Message: fmt.Sprintf("Expected %d arguments but got %d.", fn.Arity(), len(args)),
			})
		}

		if in.depth >= maxCallDepth {
			panic(RuntimeError{
				Token:   n.Paren,
				Message: fmt.Sprintf("Stack overflow: exceeded the maximum call depth of %d.", maxCallDepth),
			})
		}
		in.depth++
		defer func() { in.depth-- }()

		if native, isNative := fn.(*NativeFunc); isNative {
			return callNative(native, in, args, n.Paren)
		}

		return fn.Call(in, args)
	case ast.Unary:
		right := in.Evaluate(n.Right)

		switch n.Operator.Type {
		case scanner.MINUS:
			checkNumberOperand(n.Operator, right)
			switch x := right.(type) {
			case int:
				return -x
			case float64:
				return -x
			}

		case scanner.NOT:
			return !isTruthy(right)
		}

		panic("Unknown unary operator: " + n.Operator.Lexeme)

	case ast.Binary:
		left := in.Evaluate(n.Left)

		// && and || check since it decides from left value before touchign the right
		switch n.Operator.Type {
		case scanner.OR:
			if isTruthy(left) {
				return left
			}
			return in.Evaluate(n.Right)
		case scanner.AND:
			if !isTruthy(left) {
				return left
			}
			return in.Evaluate(n.Right)
		}

		right := in.Evaluate(n.Right) // every other operator needs both sides

		leftInt, leftIsInt := left.(int)
		rightInt, rightIsInt := right.(int)
		bothInt := leftIsInt && rightIsInt
		leftFloat, isLeftNum := toFloat(left)
		rightFloat, isRightNum := toFloat(right)

		switch n.Operator.Type {
		case scanner.PLUS:
			leftStringOp, isTrueLeft := left.(string)
			rightStringOp, isTrueRight := right.(string)

			// returns concatenated string if both are string
			if isTrueLeft && isTrueRight {
				return leftStringOp + rightStringOp
			}

			if !isLeftNum || !isRightNum {
				panic(RuntimeError{Token: n.Operator, Message: "Operands must be two numbers or two strings."})
			}

			// int + int stays int
			if bothInt {
				return leftInt + rightInt
			}
			// any float involved: both sides as float
			return leftFloat + rightFloat

		case scanner.MINUS:
			checkNumberOperands(n.Operator, left, right)

			if bothInt {
				return leftInt - rightInt
			}

			return leftFloat - rightFloat

		case scanner.STAR:
			checkNumberOperands(n.Operator, left, right)

			if bothInt {
				return leftInt * rightInt
			}
			return leftFloat * rightFloat

		case scanner.SLASH:
			checkNumberOperands(n.Operator, left, right)
			if rightFloat == 0 {
				panic(RuntimeError{Token: n.Operator, Message: "Division by zero."})
			}
			return leftFloat / rightFloat // int / int promotes to float

		case scanner.SLASH_SLASH:
			checkNumberOperands(n.Operator, left, right)
			if !bothInt {
				panic(RuntimeError{Token: n.Operator, Message: "Operands must be integers."})
			}
			if rightInt == 0 {
				panic(RuntimeError{Token: n.Operator, Message: "Division by zero."})
			}
			return leftInt / rightInt // truncates toward zero

		case scanner.PERCENT:
			checkNumberOperands(n.Operator, left, right)
			if !bothInt {
				panic(RuntimeError{Token: n.Operator, Message: "Operands must be integers."})
			}

			if rightInt == 0 {
				panic(RuntimeError{Token: n.Operator, Message: "Modulo by zero."})
			}

			return leftInt % rightInt

		case scanner.LESS, scanner.LESS_EQUAL, scanner.GREATER, scanner.GREATER_EQUAL:
			checkNumberOperands(n.Operator, left, right)
			leftOp, _ := toFloat(left)
			rightOp, _ := toFloat(right)

			switch n.Operator.Type {
			case scanner.LESS:
				return leftOp < rightOp
			case scanner.LESS_EQUAL:
				return leftOp <= rightOp
			case scanner.GREATER:
				return leftOp > rightOp
			case scanner.GREATER_EQUAL:
				return leftOp >= rightOp
			}
		case scanner.EQUAL_EQUAL:
			return isEqual(left, right)
		case scanner.NOT_EQUAL:
			return !isEqual(left, right)
		default:
			panic("Unknown binary operator: " + n.Operator.Lexeme)
		}

		panic("Unknown expression type.")
	}
	panic("Unknown expression type.")
}
