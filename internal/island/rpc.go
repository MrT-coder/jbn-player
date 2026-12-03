package island

import (
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
)

// This is the page <-> Go bridge for web views that only offer "post a
// string to the host" and "run this script" (WebKitGTK). It keeps the
// contract of go-webview2's Bind, which the page was written against: each
// binding is window.<name>(...args) returning a promise; the arguments arrive
// as JSON; a function returns nothing, a value, an error, or a value and an
// error; an error rejects the promise with its message.

// rpcCall is one call from the page.
type rpcCall struct {
	ID     int               `json:"id"`
	Method string            `json:"method"`
	Params []json.RawMessage `json:"params"`
}

var errorType = reflect.TypeOf((*error)(nil)).Elem()

// callBinding calls f with params decoded into its parameter types.
func callBinding(f any, params []json.RawMessage) (any, error) {
	v := reflect.ValueOf(f)
	t := v.Type()
	if t.Kind() != reflect.Func {
		return nil, errors.New("not a function")
	}
	numIn := t.NumIn()
	if (t.IsVariadic() && len(params) < numIn-1) || (!t.IsVariadic() && len(params) != numIn) {
		return nil, errors.New("function arguments mismatch")
	}
	args := make([]reflect.Value, 0, len(params))
	for i, raw := range params {
		var at reflect.Type
		if t.IsVariadic() && i >= numIn-1 {
			at = t.In(numIn - 1).Elem()
		} else {
			at = t.In(i)
		}
		arg := reflect.New(at)
		if err := json.Unmarshal(raw, arg.Interface()); err != nil {
			return nil, err
		}
		args = append(args, arg.Elem())
	}
	res := v.Call(args)
	switch len(res) {
	case 0:
		return nil, nil
	case 1:
		if res[0].Type().Implements(errorType) {
			if err, _ := res[0].Interface().(error); err != nil {
				return nil, err
			}
			return nil, nil
		}
		return res[0].Interface(), nil
	case 2:
		if !res[1].Type().Implements(errorType) {
			return nil, errors.New("second return value must be an error")
		}
		if err, _ := res[1].Interface().(error); err != nil {
			return nil, err
		}
		return res[0].Interface(), nil
	}
	return nil, errors.New("function may only return a value or a value+error")
}

// handleCall decodes one message from the page, runs the binding and returns
// the script that settles its promise ("" when the message is unusable).
func handleCall(msg string, bindings map[string]any) string {
	var c rpcCall
	if err := json.Unmarshal([]byte(msg), &c); err != nil || c.ID <= 0 {
		return ""
	}
	f, ok := bindings[c.Method]
	if !ok {
		return replyScript(c.ID, nil, errors.New("unknown function "+c.Method))
	}
	res, err := callBinding(f, c.Params)
	return replyScript(c.ID, res, err)
}

// replyScript resolves (or rejects) the promise of call id.
func replyScript(id int, res any, err error) string {
	slot := "window._rpc[" + strconv.Itoa(id) + "]"
	if err == nil {
		b, merr := json.Marshal(res)
		if merr == nil {
			return "if(" + slot + "){" + slot + ".resolve(" + string(b) + ");" + slot + "=undefined}"
		}
		err = merr
	}
	return "if(" + slot + "){" + slot + ".reject(" + jsString(err.Error()) + ");" + slot + "=undefined}"
}

// bridgeScript defines window.<name> for every binding; calls are posted to
// the host through WebKit's script message handler "jbn".
func bridgeScript(names []string) string {
	var b strings.Builder
	b.WriteString(`(function(){var RPC=window._rpc=(window._rpc||{nextSeq:1});`)
	b.WriteString(`function bind(name){window[name]=function(){var seq=RPC.nextSeq++;`)
	b.WriteString(`var p=new Promise(function(resolve,reject){RPC[seq]={resolve:resolve,reject:reject}});`)
	b.WriteString(`window.webkit.messageHandlers.jbn.postMessage(JSON.stringify({id:seq,method:name,params:Array.prototype.slice.call(arguments)}));`)
	b.WriteString(`return p}}`)
	for _, n := range names {
		b.WriteString("bind(" + jsString(n) + ");")
	}
	b.WriteString(`})()`)
	return b.String()
}

// jsString quotes s as a JavaScript string literal (JSON is a subset; U+2028
// and U+2029 are escaped by encoding/json too).
func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
