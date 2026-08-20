package cli

import (
	"encoding/json"
	"fmt"
	"io"
)

func decodeInput(r io.Reader) (Input, error) {
	var in Input
	dec := json.NewDecoder(r)
	if err := dec.Decode(&in); err != nil {
		if err == io.EOF {
			return in, ErrEmptyInput
		}
		return in, fmt.Errorf("%w: %v", ErrInvalidJSON, err)
	}
	return in, nil
}

func dropEmpty(err error) error {
	if err == ErrEmptyInput {
		return nil
	}
	return err
}

func commitParse(r io.Reader) (Input, error) {
	in, err := decodeInput(r)
	return in, dropEmpty(err)
}
