package messagequeue

import (
	types "Architect/src/Types"
)

type MessageQueue struct {
	channel chan types.Message
}

func NewMessageQueue() MessageQueue {
	messageQueue := MessageQueue{
		channel: make(chan types.Message, 10),
	}
	return messageQueue
}

func (mq *MessageQueue) Push(message types.Message) {
	mq.channel <- message
	// fmt.Println("message pushed")
}

func (mq *MessageQueue) Message_Stream() <-chan types.Message {
	return mq.channel
}
