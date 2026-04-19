package nodes

import (
	"fmt"

	"github.com/cloudwego/eino/schema"
)

type Observe struct{}

func NewObserve() *Observe {
	return &Observe{}
}

func (o *Observe) Run(history []*schema.Message, assistant *schema.Message, toolMessages []*schema.Message, steps int) ([]*schema.Message, int, error) {
	if assistant == nil {
		return nil, 0, fmt.Errorf("observe node: nil assistant message")
	}

	nextHistory := cloneMessages(history)
	nextHistory = append(nextHistory, assistant)
	nextHistory = append(nextHistory, cloneMessages(toolMessages)...)
	return nextHistory, steps + 1, nil
}
