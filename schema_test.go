package port

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestTheSchemaTakesAPortOrAnEndpoint(t *testing.T) {
	ctx := cuecontext.New()
	module, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatal(err)
	}
	def := module.LookupPath(cue.ParsePath("#PortCheck"))
	if err := def.Err(); err != nil {
		t.Fatal(err)
	}
	for input, valid := range map[string]bool{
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
	} {
		err := def.Unify(ctx.CompileString(input)).Validate(cue.Concrete(true))
		if (err == nil) != valid {
			t.Errorf("%s: %v, want valid=%v", input, err, valid)
		}
	}
}
