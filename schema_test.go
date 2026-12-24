package port

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesAPortOrAnEndpoint(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#PortCheck": {
		`{"port":8080}`:                      true,
		`{"port":8080,"present":false}`:      true,
		`{"endpoint":"web"}`:                 true,
		`{"endpoint":"web","present":false}`: true,
		`{"port":8080,"endpoint":"web"}`:     false,
		`{"present":true}`:                   false,
		`{"port":0}`:                         false,
		`{"port":70000}`:                     false,
		`{"port":"8080"}`:                    false,
		`{"endpoint":""}`:                    false,
		`8080`:                               false,
		`{"port":8080,"host":"db.internal"}`: false,
		`{"port":8080,"reachable":true}`:     false,
		`{"port":8080,"listening":true}`:     false,
		`{"port":8080,"phase":"ready"}`:      false,
		`{"port":{"port":8080}}`:             false,
	}})
}
