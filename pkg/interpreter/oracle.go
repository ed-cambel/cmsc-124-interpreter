package interpreter

import (
	"math/rand"
	"strings"
)

// the 20 classic magic 8 ball replies: 10 yes, 5 maybe, 5 no
var oracleAnswers = []string{
	"It is certain", "It is decidedly so", "Without a doubt", "Yes definitely", "You may rely on it",
	"As I see it, yes", "Most likely", "Outlook good", "Yes", "Signs point to yes",
	"Reply hazy, try again", "Ask again later", "Better not tell you now", "Cannot predict now", "Concentrate and ask again",
	"Don't count on it", "My reply is no", "My sources say no", "Outlook not so good", "Very doubtful",
}

// oracleAsk answers a question with one reply chosen at random
// the reply does not depend on the question, like a real magic 8 ball
func oracleAsk(in *Interpreter, args []any) any {
	question, isScroll := args[0].(string)
	if !isScroll {
		panic("oracle: question must be a scroll")
	}

	if strings.TrimSpace(question) == "" {
		panic("oracle: question must not be empty")
	}

	return oracleAnswers[rand.Intn(len(oracleAnswers))]
}
