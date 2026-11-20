//go:build js && wasm

// Browser build: render(specYaml) returns JSON with the Jenkinsfile, the Bamboo spec and lint findings.
package main

import (
	"encoding/json"
	"syscall/js"

	"github.com/gerardrecinto/mobilepipe/internal/pipe"
)

func main() {
	js.Global().Set("mobilepipeRender", js.FuncOf(func(_ js.Value, args []js.Value) any {
		s, err := pipe.Parse([]byte(args[0].String()))
		if err != nil {
			b, _ := json.Marshal(map[string]string{"error": err.Error()})
			return string(b)
		}
		bam, err := pipe.BambooSpec(s)
		if err != nil {
			b, _ := json.Marshal(map[string]string{"error": err.Error()})
			return string(b)
		}
		f := pipe.Lint(s)
		if f == nil {
			f = []pipe.Finding{}
		}
		b, _ := json.Marshal(map[string]any{"jenkins": pipe.Jenkinsfile(s), "bamboo": bam, "findings": f})
		return string(b)
	}))
	select {}
}
