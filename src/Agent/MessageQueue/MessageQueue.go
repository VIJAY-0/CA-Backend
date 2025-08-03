package queue

import (
	types "Architect/src/Types"
)

type MessageQueue struct {
	channel chan types.Message
}

func NewMessageQueue() MessageQueue {

	return MessageQueue{
		channel: make(chan types.Message, 100),
	}

}

func (mq *MessageQueue) Push(message types.Message) {
	mq.channel <- message
	// fmt.Println("message pushed")
}

func (mq *MessageQueue) Message_Stream() <-chan types.Message {
	return mq.channel
}
