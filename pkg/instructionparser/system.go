package instructionparser

import (
	"encoding/binary"
	"fmt"
)

type SystemParser struct{}

type SystemInstruction struct {
	Type string
	Data map[string]interface{}
}

func (p *SystemParser) Parse(data []byte) (interface{}, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("invalid system instruction data")
	}

	discriminator := binary.LittleEndian.Uint32(data[0:4])

	switch discriminator {
	case 0: // CreateAccount
		return p.parseCreateAccount(data)
	case 2: // Transfer
		return p.parseTransfer(data)
	case 3: // CreateAccountWithSeed
		return p.parseCreateAccountWithSeed(data)
	default:
		return p.parseUnknown(data)
	}
}

func (p *SystemParser) parseTransfer(data []byte) (*SystemInstruction, error) {
	if len(data) < 12 {
		return nil, fmt.Errorf("invalid transfer instruction data")
	}

	lamports := binary.LittleEndian.Uint64(data[4:12])

	return &SystemInstruction{
		Type: "Transfer",
		Data: map[string]interface{}{
			"lamports": lamports,
		},
	}, nil
}

func (p *SystemParser) parseCreateAccount(data []byte) (*SystemInstruction, error) {
	if len(data) < 52 {
		return nil, fmt.Errorf("invalid create account instruction data")
	}

	lamports := binary.LittleEndian.Uint64(data[4:12])
	space := binary.LittleEndian.Uint64(data[12:20])

	return &SystemInstruction{
		Type: "CreateAccount",
		Data: map[string]interface{}{
			"lamports": lamports,
			"space":    space,
		},
	}, nil
}

func (p *SystemParser) parseCreateAccountWithSeed(data []byte) (*SystemInstruction, error) {
	return &SystemInstruction{
		Type: "CreateAccountWithSeed",
		Data: map[string]interface{}{},
	}, nil
}

func (p *SystemParser) parseUnknown(data []byte) (*SystemInstruction, error) {
	discriminator := binary.LittleEndian.Uint32(data[0:4])

	return &SystemInstruction{
		Type: "Unknown",
		Data: map[string]interface{}{
			"discriminator": discriminator,
			"raw_data":      data,
		},
	}, nil
}
