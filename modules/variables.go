package modules

import (
  "encoding/json"
  "github.com/grafana/sobek"
  "go.k6.io/k6/js/modules"
  "sync"
)

type variableRoot struct {
  mutex  sync.Mutex
  shared map[string]json.RawMessage
}
type variableInstance struct {
  root       *variableRoot
  vu         modules.VU
  iteration  map[string]json.RawMessage
  persistent map[string]json.RawMessage
  last       int64
  started    bool
}

func init() {
  modules.Register("k6/x/variables", &variableRoot{shared: make(map[string]json.RawMessage)})
}
func (r *variableRoot) NewModuleInstance(vu modules.VU) modules.Instance {
  return &variableInstance{root: r, vu: vu, iteration: map[string]json.RawMessage{},
    persistent: map[string]json.RawMessage{}}
}
func (v *variableInstance) Exports() modules.Exports {
  return modules.Exports{Default: map[string]any{
    "set": v.set, "setAll": v.setAll, "get": v.get, "getAll": v.getAll,
    "has": v.has, "remove": v.remove, "clear": v.clear, "apply": v.apply,
    "beginIteration": v.begin,
  }}
}
func (v *variableInstance) syncIteration() {
  state := v.vu.State()
  if state == nil {
    panic(v.vu.Runtime().NewTypeError("variables require VU execution context"))
  }
  if !v.started || v.last != int64(state.Iteration) {
    v.iteration = map[string]json.RawMessage{}
    v.last = int64(state.Iteration)
    v.started = true
  }
}
func (v *variableInstance) begin() { v.syncIteration(); clear(v.iteration) }
func (v *variableInstance) scope(value sobek.Value, fallback string) string {
  if sobek.IsUndefined(value) {
    return fallback
  }
  scope := value.String()
  if scope != "iteration" && scope != "vu" && scope != "shared" {
    panic(v.vu.Runtime().NewTypeError("invalid variable scope: " + scope))
  }
  return scope
}
func (v *variableInstance) storage(scope string) map[string]json.RawMessage {
  switch scope {
  case "shared":
    return v.root.shared
  case "vu":
    return v.persistent
  default:
    return v.iteration
  }
}
func (v *variableInstance) encode(value sobek.Value) json.RawMessage {
  rt := v.vu.Runtime()
  stringify, _ := sobek.AssertFunction(rt.Get("JSON").ToObject(rt).Get("stringify"))
  raw, err := stringify(sobek.Undefined(), value)
  if err != nil {
    panic(err)
  }
  if sobek.IsUndefined(raw) {
    panic(rt.NewTypeError("variable must be JSON serializable"))
  }
  return json.RawMessage(raw.String())
}
func (v *variableInstance) set(call sobek.FunctionCall) sobek.Value {
  v.syncIteration()
  scope := v.scope(call.Argument(2), "iteration")
  raw := v.encode(call.Argument(1))
  v.root.mutex.Lock()
  defer v.root.mutex.Unlock()
  v.storage(scope)[call.Argument(0).String()] = raw
  return sobek.Undefined()
}
func (v *variableInstance) setAll(call sobek.FunctionCall) sobek.Value {
  v.syncIteration()
  scope := v.scope(call.Argument(1), "iteration")
  obj, ok := call.Argument(0).(*sobek.Object)
  if !ok || obj.ClassName() != "Object" {
    panic(v.vu.Runtime().NewTypeError("expected variables object"))
  }
  entries := map[string]json.RawMessage{}
  for _, key := range obj.Keys() {
    entries[key] = v.encode(obj.Get(key))
  }
  v.root.mutex.Lock()
  defer v.root.mutex.Unlock()
  for key, raw := range entries {
    v.storage(scope)[key] = raw
  }
  return sobek.Undefined()
}
func (v *variableInstance) snapshot(scope string) map[string]any {
  v.syncIteration()
  v.root.mutex.Lock()
  defer v.root.mutex.Unlock()
  result := map[string]any{}
  scopes := []string{scope}
  if scope == "" {
    scopes = []string{"shared", "vu", "iteration"}
  }
  for _, s := range scopes {
    for key, raw := range v.storage(s) {
      var value any
      if err := json.Unmarshal(raw, &value); err != nil {
        panic(v.vu.Runtime().NewGoError(err))
      }
      result[key] = value
    }
  }
  return result
}
func (v *variableInstance) get(call sobek.FunctionCall) sobek.Value {
  values := v.snapshot(v.scope(call.Argument(1), ""))
  value, exists := values[call.Argument(0).String()]
  if !exists {
    return sobek.Undefined()
  }
  return v.vu.Runtime().ToValue(value)
}
func (v *variableInstance) getAll(call sobek.FunctionCall) sobek.Value {
  return v.vu.Runtime().ToValue(v.snapshot(v.scope(call.Argument(0), "")))
}
func (v *variableInstance) has(call sobek.FunctionCall) sobek.Value {
  _, exists := v.snapshot(v.scope(call.Argument(1), ""))[call.Argument(0).String()]
  return v.vu.Runtime().ToValue(exists)
}
func (v *variableInstance) remove(call sobek.FunctionCall) sobek.Value {
  v.syncIteration()
  scope := v.scope(call.Argument(1), "iteration")
  v.root.mutex.Lock()
  defer v.root.mutex.Unlock()
  delete(v.storage(scope), call.Argument(0).String())
  return sobek.Undefined()
}
func (v *variableInstance) clear(call sobek.FunctionCall) sobek.Value {
  v.syncIteration()
  scope := v.scope(call.Argument(0), "iteration")
  v.root.mutex.Lock()
  defer v.root.mutex.Unlock()
  clear(v.storage(scope))
  return sobek.Undefined()
}
func (v *variableInstance) apply(entry any) any { return applyVariables(v.snapshot(""), entry) }
