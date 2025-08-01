package types

type ProcessorResponse struct {
	Text                  string
	Is_func_call_response bool
	Func_response         string
	Func_name             string
	Id                    string
}

type Message struct {
	Sender      string
	Reciver     string
	Message     string
	ReplyNeeded bool
}
