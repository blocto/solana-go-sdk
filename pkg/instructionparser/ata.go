package instructionparser

import "fmt"

type ATAParser struct{}

type ATAInstruction struct {
	Type string
	Data map[string]interface{}
}

func (p *ATAParser) Parse(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return &ATAInstruction{
			Type: "Create",
			Data: map[string]interface{}{},
		}, nil
	}

	return nil, fmt.Errorf("unknown ATA instruction")
}
