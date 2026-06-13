package cli

import (
	"errors"

	"github.com/tamnd/zenodo-cli/zenodo"
)

func isNotFound(err error) bool {
	return errors.Is(err, zenodo.ErrNotFound)
}
