package minitask10

import "fmt"

type Message struct {
	from    string
	content string
}

func NewMessage(from, content string) Message {
	return Message{
		from:    from,
		content: content,
	}
}

func ReadAll(wb <-chan Message) {
	for msg := range wb {
		fmt.Printf("%s - %s\n", msg.content, msg.from)
	}
}

func SendMsg(wb chan<- Message, msg Message) {
	wb <- msg
}

func RunWhiteboard() {
	wb := make(chan Message)
	msgs := []Message{
		{from: "Dad", content: "I'm out for the weekend"},
		{from: "Mom", content: "CLEAN YOUR ROOM GUYS"},
		{from: "Sister", content: "I'll be out for the night"},
		{from: "Brother", content: "Be back at 9PM"},
	}

	go func() {
		defer close(wb)
		for _, msg := range msgs {
			SendMsg(wb, msg)
		}
	}()

	ReadAll(wb)
}

func RunWhiteboardMtx() {

}
