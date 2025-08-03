package queue

import types "Architect/src/Types"

type ResponseQueue struct {
	channel chan types.ProcessorResponse
}

func NewResponseQueue() ResponseQueue {

	return ResponseQueue{
		channel: make(chan types.ProcessorResponse, 100),
	}

}

func (mq *ResponseQueue) Push(response types.ProcessorResponse) {
	mq.channel <- response
	// fmt.Println("message pushed")
}

func (mq *ResponseQueue) Response_Stream() <-chan types.ProcessorResponse {
	return mq.channel
}
