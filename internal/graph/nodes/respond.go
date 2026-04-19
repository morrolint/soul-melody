package nodes

import (
	"fmt"

	"github.com/cloudwego/eino/schema"
)

type Respond struct{}

func NewRespond() *Respond {
	return &Respond{}
}

func (r *Respond) FinalMessage(msg *schema.Message) (*schema.Message, error) {
	if msg == nil {
		return nil, fmt.Errorf("respond node: empty result")
	}
	return msg, nil
}

func (r *Respond) StreamMessage(eventMsg *schema.Message) (*schema.Message, error) {
	if eventMsg == nil {
		return nil, nil
	}
	return eventMsg, nil
}
