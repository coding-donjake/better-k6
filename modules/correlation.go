package modules

import (
  "fmt"
  "github.com/grafana/sobek"
  "go.k6.io/k6/js/modules"
  "strconv"
  "strings"
)

type correlationRoot struct{}
type correlationInstance struct{ vu modules.VU }

func init() { modules.Register("k6/x/correlation", &correlationRoot{}) }
func (r *correlationRoot) NewModuleInstance(vu modules.VU) modules.Instance {
  return &correlationInstance{vu: vu}
}
func (c *correlationInstance) Exports() modules.Exports {
  return modules.Exports{Default: map[string]any{
    "extractValue": c.extract, "extractValues": c.extractAll,
    "extractRegex": c.regex, "extractBetween": c.between,
  }}
}
func (c *correlationInstance) extract(value sobek.Value, path sobek.Value) sobek.Value {
  keys := strings.Split(path.String(), ".")
  if obj, ok := path.(*sobek.Object); ok && obj.ClassName() == "Array" {
    keys = nil
    for i := int64(0); i < obj.Get("length").ToInteger(); i++ {
      keys = append(keys, obj.Get(strconv.FormatInt(i, 10)).String())
    }
  }
  for _, key := range keys {
    if value == nil || sobek.IsNull(value) || sobek.IsUndefined(value) {
      return sobek.Undefined()
    }
    obj, ok := value.(*sobek.Object)
    if !ok {
      return sobek.Undefined()
    }
    found := false
    for _, own := range obj.Keys() {
      if own == key {
        found = true
        break
      }
    }
    if !found {
      return sobek.Undefined()
    }
    value = obj.Get(key)
  }
  return value
}
func (c *correlationInstance) extractAll(text string, mappings map[string]sobek.Value) sobek.Value {
  rt := c.vu.Runtime()
  result := rt.NewObject()
  for name, mapping := range mappings {
    obj, ok := mapping.(*sobek.Object)
    if !ok {
      panic(rt.NewTypeError("invalid boundary mapping: " + name))
    }
    left, right := obj.Get("left"), obj.Get("right")
    if left == nil || right == nil || sobek.IsUndefined(left) || sobek.IsUndefined(right) ||
      sobek.IsNull(left) || sobek.IsNull(right) {
      panic(rt.NewTypeError("missing boundaries: " + name))
    }
    occurrence := int64(1)
    if value := obj.Get("occurrence"); value != nil && !sobek.IsUndefined(value) {
      occurrence = value.ToInteger()
    }
    extracted, found := findBoundary(text, left.String(), right.String(), occurrence)
    if !found {
      panic(rt.NewTypeError("correlation boundary not found or invalid: " + name))
    }
    if err := result.Set(name, extracted); err != nil {
      panic(err)
    }
  }
  return result
}

func findBoundary(text, left, right string, occurrence int64) (string, bool) {
  if left == "" || right == "" || occurrence < 1 {
    return "", false
  }
  for i := int64(1); i <= occurrence; i++ {
    start := strings.Index(text, left)
    if start < 0 {
      return "", false
    }
    text = text[start+len(left):]
    end := strings.Index(text, right)
    if end < 0 {
      return "", false
    }
    if i == occurrence {
      return text[:end], true
    }
    text = text[end+len(right):]
  }
  return "", false
}
func (c *correlationInstance) regex(call sobek.FunctionCall) sobek.Value {
  rt := c.vu.Runtime()
  group := int64(1)
  if !sobek.IsUndefined(call.Argument(2)) {
    group = call.Argument(2).ToInteger()
  }
  regex, err := rt.New(rt.Get("RegExp"), call.Argument(1))
  if err != nil {
    panic(err)
  }
  exec, _ := sobek.AssertFunction(regex.Get("exec"))
  match, err := exec(regex, call.Argument(0))
  if err != nil {
    panic(err)
  }
  if !sobek.IsNull(match) {
    value := match.ToObject(rt).Get(fmt.Sprint(group))
    if value != nil && !sobek.IsUndefined(value) {
      return value
    }
  }
  panic(rt.NewTypeError("correlation regex not found"))
}
func (c *correlationInstance) between(text, left, right string) string {
  if value, found := findBoundary(text, left, right, 1); found {
    return value
  }
  panic(c.vu.Runtime().NewTypeError("correlation delimiter not found"))
}
