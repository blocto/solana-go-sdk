package instructionparser

import (
	"fmt"

	"github.com/blocto/solana-go-sdk/common"
)

type InstructionParser interface {
	Parse(data []byte) (interface{}, error)
}

type ParsedInstruction struct {
	ProgramID common.PublicKey
	Type      string
	Data      interface{}
}

func ParseInstruction(programID common.PublicKey, data []byte) (*ParsedInstruction, error) {
	var parser InstructionParser
	var instrType string

	switch programID {
	case common.TokenProgramID:
		parser = &TokenParser{}
		instrType = "Token"
	case common.SystemProgramID:
		parser = &SystemParser{}
		instrType = "System"
	case common.SPLAssociatedTokenAccountProgramID:
		parser = &ATAParser{}
		instrType = "AssociatedToken"
	default:
		return parseGeneric(programID, data)
	}

	parsed, err := parser.Parse(data)
	if err != nil {
		return nil, err
	}

	return &ParsedInstruction{
		ProgramID: programID,
		Type:      instrType,
		Data:      parsed,
	}, nil
}

func parseGeneric(programID common.PublicKey, data []byte) (*ParsedInstruction, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty instruction data")
	}

	return &ParsedInstruction{
		ProgramID: programID,
		Type:      "Generic",
		Data: map[string]interface{}{
			"discriminator": data[0],
			"raw_data":      data,
		},
	}, nil
}
