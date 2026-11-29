package modules

import (
  "encoding/csv"
  "encoding/json"
  "fmt"
  "path/filepath"
  "regexp"
  "strings"
  "sync"

  "github.com/grafana/sobek"
  "go.k6.io/k6/js/modules"
  "go.k6.io/k6/js/modules/k6/data"
)

type parameterRoot struct {
  mutex    sync.Mutex
  counters map[string]int64
  shared   *data.RootModule
}

type parameterInstance struct {
  root     *parameterRoot
  vu       modules.VU
  datasets map[string]*sobek.Object
}

func init() {
  modules.Register("k6/x/parameters", &parameterRoot{
    counters: make(map[string]int64), shared: data.New(),
  })
}

func (root *parameterRoot) NewModuleInstance(vu modules.VU) modules.Instance {
  return &parameterInstance{root: root, vu: vu, datasets: make(map[string]*sobek.Object)}
}

func (p *parameterInstance) Exports() modules.Exports {
  return modules.Exports{Default: map[string]any{
    "loadParameter": p.load, "getParameterData": p.next, "getIndex": p.index,
    "getCount": p.count, "reset": p.reset, "applyVariables": applyVariables,
  }}
}

func (p *parameterInstance) load(call sobek.FunctionCall) sobek.Value {
  rt := p.vu.Runtime()
  if p.vu.State() != nil {
    panic(rt.NewTypeError("loadParameter must run in init context"))
  }
  name := call.Argument(0).String()
  source := call.Argument(1)
  if name == "" || sobek.IsUndefined(source) {
    panic(rt.NewTypeError("name and source required"))
  }
  if _, exists := p.datasets[name]; exists {
    panic(rt.NewTypeError("duplicate dataset: " + name))
  }
  format := ""
  if !sobek.IsUndefined(call.Argument(2)) {
    format = call.Argument(2).String()
  }
  constructor := p.root.shared.NewModuleInstance(p.vu).Exports().Named["SharedArray"]
  callback := rt.ToValue(func(sobek.FunctionCall) sobek.Value {
    if path, ok := source.Export().(string); ok {
      open, ok := sobek.AssertFunction(rt.Get("open"))
      if !ok {
        panic(rt.NewTypeError("k6 open is unavailable"))
      }
      raw, err := open(sobek.Undefined(), rt.ToValue(path))
      if err != nil {
        panic(err)
      }
      if format == "" {
        format = strings.TrimPrefix(filepath.Ext(path), ".")
      }
      rows, err := parseRows(raw.String(), format)
      if err != nil {
        panic(rt.NewGoError(err))
      }
      return rt.NewArray(rows...)
    }
    if obj, ok := source.(*sobek.Object); !ok || obj.ClassName() != "Array" {
      panic(rt.NewTypeError("source must be a file path or array"))
    }
    return source
  })
  array, err := rt.New(rt.ToValue(constructor), rt.ToValue(name), callback)
  if err != nil {
    panic(rt.NewGoError(err))
  }
  p.datasets[name] = array
  return sobek.Undefined()
}

func parseRows(raw, format string) ([]any, error) {
  raw = strings.TrimPrefix(raw, "\ufeff")
  rows := []any{}
  switch strings.ToLower(format) {
  case "json":
    if err := json.Unmarshal([]byte(raw), &rows); err != nil {
      return nil, err
    }
    if rows == nil {
      return nil, fmt.Errorf("expected JSON array")
    }
  case "csv", "tsv":
    reader := csv.NewReader(strings.NewReader(raw))
    if strings.EqualFold(format, "tsv") {
      reader.Comma = '\t'
    }
    records, err := reader.ReadAll()
    if err != nil {
      return nil, err
    }
    if len(records) == 0 {
      return rows, nil
    }
    seen := map[string]bool{}
    for _, key := range records[0] {
      if key == "" || seen[key] {
        return nil, fmt.Errorf("invalid or duplicate header: %s", key)
      }
      seen[key] = true
    }
    for _, record := range records[1:] {
      row := map[string]any{}
      for i, key := range records[0] {
        row[key] = record[i]
      }
      rows = append(rows, row)
    }
  case "txt":
    for _, line := range strings.Split(raw, "\n") {
      line = strings.TrimSuffix(line, "\r")
      if line != "" {
        rows = append(rows, line)
      }
    }
  default:
    return nil, fmt.Errorf("unsupported parameter format: %s", format)
  }
  return rows, nil
}

func (p *parameterInstance) dataset(name string) *sobek.Object {
  array := p.datasets[name]
  if array == nil {
    panic(p.vu.Runtime().NewTypeError("unknown dataset: " + name))
  }
  return array
}

func (p *parameterInstance) count(name string) int64 {
  return p.dataset(name).Get("length").ToInteger()
}

func (p *parameterInstance) next(name string) sobek.Value {
  array := p.dataset(name)
  count := array.Get("length").ToInteger()
  p.root.mutex.Lock()
  index := p.root.counters[name]
  if index >= count {
    p.root.mutex.Unlock()
    panic(p.vu.Runtime().NewTypeError("parameter dataset exhausted: " + name))
  }
  p.root.counters[name]++
  p.root.mutex.Unlock()
  return array.Get(fmt.Sprint(index))
}

func (p *parameterInstance) index(name string) int64 {
  p.dataset(name)
  p.root.mutex.Lock()
  defer p.root.mutex.Unlock()
  return p.root.counters[name]
}

func (p *parameterInstance) reset(name string) {
  p.dataset(name)
  p.root.mutex.Lock()
  defer p.root.mutex.Unlock()
  delete(p.root.counters, name)
}

var placeholder = regexp.MustCompile(`<!var-([^>]+)>`)

func applyVariables(values map[string]any, entry any) any {
  switch value := entry.(type) {
  case string:
    return placeholder.ReplaceAllStringFunc(value, func(token string) string {
      key := placeholder.FindStringSubmatch(token)[1]
      replacement, exists := values[key]
      if !exists {
        return token
      }
      if replacement == nil {
        return "null"
      }
      switch replacement.(type) {
      case map[string]any, []any:
        raw, _ := json.Marshal(replacement)
        return string(raw)
      default:
        return fmt.Sprint(replacement)
      }
    })
  case map[string]any:
    result := make(map[string]any, len(value))
    for key, item := range value {
      result[key] = applyVariables(values, item)
    }
    return result
  case []any:
    result := make([]any, len(value))
    for i, item := range value {
      result[i] = applyVariables(values, item)
    }
    return result
  default:
    return entry
  }
}
