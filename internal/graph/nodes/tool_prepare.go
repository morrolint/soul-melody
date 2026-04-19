package nodes

import (
	"fmt"

	"github.com/cloudwego/eino/schema"
)

type ToolPrepare struct{}

func NewToolPrepare() *ToolPrepare {
	return &ToolPrepare{}
}

func (t *ToolPrepare) Collect(msg *schema.Message) (*schema.Message, error) {
	if msg == nil {
		return nil, fmt.Errorf("tool_prepare node: empty assistant message")
	}
	return msg, nil
}
