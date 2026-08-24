package modtest

import (
	"github.com/urfave/cli/v2"
)

func Hello() {
	if false {
		_ = cli.ActionFunc(nil)
	}
}
