package island

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func raw(t *testing.T, vs ...any) []json.RawMessage {
	t.Helper()
	out := make([]json.RawMessage, len(vs))
	for i, v := range vs {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		out[i] = b
	}
	return out
}

func TestCallBindingReturnShapes(t *testing.T) {
	type pair struct{ A, B int }
	boom := errors.New("boom")
	cases := []struct {
		name    string
		f       any
		params  []json.RawMessage
		want    any
		wantErr string
	}{
		{"nothing", func() {}, nil, nil, ""},
		{"value", func(a, b int) pair { return pair{a, b} }, raw(t, 1, 2), pair{1, 2}, ""},
		{"error only nil", func(s string) error { return nil }, raw(t, "x"), nil, ""},
		{"error only set", func(s string) error { return boom }, raw(t, "x"), nil, "boom"},
		{"value and error", func() (int, error) { return 0, boom }, nil, nil, "boom"},
		{"value and nil error", func() (string, error) { return "ok", nil }, nil, "ok", ""},
		{"variadic", func(xs ...int) int { return len(xs) }, raw(t, 1, 2, 3), 3, ""},
		{"too few args", func(a, b int) {}, raw(t, 1), nil, "function arguments mismatch"},
		{"bad arg type", func(a int) {}, raw(t, "nope"), nil, "cannot unmarshal"},
	}
	for _, c := range cases {
		got, err := callBinding(c.f, c.params)
		if c.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("%s: err = %v, want %q", c.name, err, c.wantErr)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%s: got %v, %v; want %v", c.name, got, err, c.want)
		}
	}
}

func TestHandleCallSettlesThePromise(t *testing.T) {
	b := map[string]any{
		"add":  func(a, b int) int { return a + b },
		"fail": func() error { return errors.New(`bad "quote"`) },
	}
	if got, want := handleCall(`{"id":7,"method":"add","params":[2,3]}`, b), `window._rpc[7].resolve(5)`; !strings.Contains(got, want) {
		t.Errorf("add: %s, want it to contain %s", got, want)
	}
	if got, want := handleCall(`{"id":8,"method":"fail","params":[]}`, b), `window._rpc[8].reject("bad \"quote\"")`; !strings.Contains(got, want) {
		t.Errorf("fail: %s, want it to contain %s", got, want)
	}
	if got := handleCall(`{"id":9,"method":"nope","params":[]}`, b); !strings.Contains(got, `reject("unknown function nope")`) {
		t.Errorf("unknown: %s", got)
	}
	if got := handleCall(`not json`, b); got != "" {
		t.Errorf("garbage must be ignored, got %s", got)
	}
}

func TestBridgeScriptDefinesEveryBinding(t *testing.T) {
	s := bridgeScript([]string{"closeIsland", "getServers"})
	for _, want := range []string{`bind("closeIsland")`, `bind("getServers")`, `messageHandlers.jbn.postMessage`} {
		if !strings.Contains(s, want) {
			t.Errorf("bridge script lacks %s", want)
		}
	}
}

func TestEveryServiceBindingIsAFunction(t *testing.T) {
	bs := (&service{}).bindings()
	for name, f := range bs {
		if reflect.TypeOf(f).Kind() != reflect.Func {
			t.Errorf("%s is not a function", name)
		}
	}
	if len(bs) != 38 {
		t.Errorf("%d bindings, want 38", len(bs))
	}
}
