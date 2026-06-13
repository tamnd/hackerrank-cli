package cli

import (
	"errors"

	"github.com/tamnd/hackerrank-cli/hackerrank"
)

func isNotFound(err error) bool {
	return errors.Is(err, hackerrank.ErrNotFound)
}
