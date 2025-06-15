package instructionparser

import (
	"encoding/binary"
	"fmt"
)

type TokenParser struct{}

type TokenInstruction struct {
	Type   string
	Amount *uint64
	Data   map[string]interface{}
}

func (p *TokenParser) Parse(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty token instruction data")
	}

	discriminator := data[0]

	switch discriminator {
	case 0: // InitializeMint
		return p.parseInitializeMint(data)
	case 1: // InitializeAccount
		return p.parseInitializeAccount(data)
	case 3: // Transfer
		return p.parseTransfer(data)
	case 7: // MintTo
		return p.parseMintTo(data)
	case 8: // Burn
		return p.parseBurn(data)
	case 9: // CloseAccount
		return p.parseCloseAccount(data)
	case 12: // TransferChecked
		return p.parseTransferChecked(data)
	case 13: // MintToChecked
		return p.parseMintToChecked(data)
	case 15: // BurnChecked
		return p.parseBurnChecked(data)
	default:
		return p.parseUnknown(data)
	}
}

func (p *TokenParser) parseTransfer(data []byte) (*TokenInstruction, error) {
	if len(data) < 9 {
		return nil, fmt.Errorf("invalid transfer instruction data")
	}

	amount := binary.LittleEndian.Uint64(data[1:9])

	return &TokenInstruction{
		Type:   "Transfer",
		Amount: &amount,
		Data: map[string]interface{}{
			"amount": amount,
		},
	}, nil
}

func (p *TokenParser) parseTransferChecked(data []byte) (*TokenInstruction, error) {
	if len(data) < 10 {
		return nil, fmt.Errorf("invalid transfer checked instruction data")
	}

	amount := binary.LittleEndian.Uint64(data[1:9])
	decimals := data[9]

	return &TokenInstruction{
		Type:   "TransferChecked",
		Amount: &amount,
		Data: map[string]interface{}{
			"amount":   amount,
			"decimals": decimals,
		},
	}, nil
}

func (p *TokenParser) parseMintTo(data []byte) (*TokenInstruction, error) {
	if len(data) < 9 {
		return nil, fmt.Errorf("invalid mint to instruction data")
	}

	amount := binary.LittleEndian.Uint64(data[1:9])

	return &TokenInstruction{
		Type:   "MintTo",
		Amount: &amount,
		Data: map[string]interface{}{
			"amount": amount,
		},
	}, nil
}

func (p *TokenParser) parseBurn(data []byte) (*TokenInstruction, error) {
	if len(data) < 9 {
		return nil, fmt.Errorf("invalid burn instruction data")
	}

	amount := binary.LittleEndian.Uint64(data[1:9])

	return &TokenInstruction{
		Type:   "Burn",
		Amount: &amount,
		Data: map[string]interface{}{
			"amount": amount,
		},
	}, nil
}

func (p *TokenParser) parseInitializeMint(data []byte) (*TokenInstruction, error) {
	if len(data) < 67 {
		return nil, fmt.Errorf("invalid initialize mint instruction data")
	}

	decimals := data[1]

	return &TokenInstruction{
		Type: "InitializeMint",
		Data: map[string]interface{}{
			"decimals": decimals,
		},
	}, nil
}

func (p *TokenParser) parseInitializeAccount(data []byte) (*TokenInstruction, error) {
	return &TokenInstruction{
		Type: "InitializeAccount",
		Data: map[string]interface{}{},
	}, nil
}

func (p *TokenParser) parseCloseAccount(data []byte) (*TokenInstruction, error) {
	return &TokenInstruction{
		Type: "CloseAccount",
		Data: map[string]interface{}{},
	}, nil
}

func (p *TokenParser) parseMintToChecked(data []byte) (*TokenInstruction, error) {
	if len(data) < 10 {
		return nil, fmt.Errorf("invalid mint to checked instruction data")
	}

	amount := binary.LittleEndian.Uint64(data[1:9])
	decimals := data[9]

	return &TokenInstruction{
		Type:   "MintToChecked",
		Amount: &amount,
		Data: map[string]interface{}{
			"amount":   amount,
			"decimals": decimals,
		},
	}, nil
}

func (p *TokenParser) parseBurnChecked(data []byte) (*TokenInstruction, error) {
	if len(data) < 10 {
		return nil, fmt.Errorf("invalid burn checked instruction data")
	}

	amount := binary.LittleEndian.Uint64(data[1:9])
	decimals := data[9]

	return &TokenInstruction{
		Type:   "BurnChecked",
		Amount: &amount,
		Data: map[string]interface{}{
			"amount":   amount,
			"decimals": decimals,
		},
	}, nil
}

func (p *TokenParser) parseUnknown(data []byte) (*TokenInstruction, error) {
	return &TokenInstruction{
		Type: "Unknown",
		Data: map[string]interface{}{
			"discriminator": data[0],
			"raw_data":      data,
		},
	}, nil
}
