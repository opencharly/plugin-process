package process

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesANameAndWhetherItRuns(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#ProcessCheck": {
		`{"name":"nginx"}`:                 true,
		`{"name":"nginx","present":false}`: true,
		`{"name":"tmux: server"}`:          true,
		`{"name":""}`:                      false,
		`{"present":true}`:                 false,
		`"nginx"`:                          false,
		`{"name":"nginx","running":true}`:  false,
		`{"name":"nginx","present":"yes"}`: false,
		`{"name":"nginx","phase":"ready"}`: false,
		`{"process":{"name":"nginx"}}`:     false,
	}})
}
