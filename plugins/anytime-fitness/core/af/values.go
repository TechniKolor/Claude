package af

// Helpers for working with decoded JSON values the way the original Python
// server did: dict.get semantics, Python truthiness, float()/int()/str().
// All JSON is decoded with UseNumber, so numbers arrive as json.Number and
// keep their literal form (3.0 stays "3.0", like Python's float repr).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Obj is a decoded JSON object.
type Obj = map[string]any

// OMap is a JSON object that keeps key order (Python dicts do). Used for the
// top-level data files and the task-type list.
type OMap struct {
	Keys []string
	M    map[string]any
}

func NewOMap() *OMap { return &OMap{M: map[string]any{}} }

func (o *OMap) Get(k string) (any, bool) { v, ok := o.M[k]; return v, ok }

func (o *OMap) Set(k string, v any) {
	if _, ok := o.M[k]; !ok {
		o.Keys = append(o.Keys, k)
	}
	o.M[k] = v
}

func (o *OMap) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.Keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := marshal(k)
		b.Write(kb)
		b.WriteByte(':')
		vb, err := marshal(o.M[k])
		if err != nil {
			return nil, err
		}
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// decodeOMap reads a JSON object keeping the order of its top-level keys.
func decodeOMap(data []byte) (*OMap, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := t.(json.Delim); !ok || d != '{' {
		return nil, fmt.Errorf("expected a JSON object")
	}
	o := NewOMap()
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		o.Set(kt.(string), v)
	}
	return o, nil
}

func decodeAny(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

func marshal(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// MarshalIndent is json.MarshalIndent without HTML escaping (like Python's json.dumps(indent=2)).
func MarshalIndent(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

// get is dict.get(k, def): a present key returns its value even when it is null.
func get(m Obj, k string, def any) any {
	if m == nil {
		return def
	}
	if v, ok := m[k]; ok {
		return v
	}
	return def
}

// req is dict[k]: a missing key is an error, worded like Python's KeyError.
func req(m Obj, k string) (any, error) {
	if v, ok := m[k]; ok {
		return v, nil
	}
	return nil, fmt.Errorf("'%s'", k)
}

func asObj(v any) Obj {
	if o, ok := v.(Obj); ok {
		return o
	}
	if o, ok := v.(*OMap); ok {
		return o.M
	}
	return nil
}

// orObj is `v or {}` for a value expected to be an object.
func orObj(v any) Obj {
	if o := asObj(v); o != nil {
		return o
	}
	return Obj{}
}

func truthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case json.Number:
		f, err := x.Float64()
		return err != nil || f != 0
	case float64:
		return x != 0
	case int:
		return x != 0
	case []any:
		return len(x) > 0
	case []string:
		return len(x) > 0
	case Obj:
		return len(x) > 0
	case *OMap:
		return len(x.Keys) > 0
	}
	return true
}

// or returns the first truthy value, else the last one (Python's `a or b or c`).
func or(vs ...any) any {
	for _, v := range vs {
		if truthy(v) {
			return v
		}
	}
	return vs[len(vs)-1]
}

func pyTypeName(v any) string {
	switch v.(type) {
	case nil:
		return "NoneType"
	case bool:
		return "bool"
	case string:
		return "str"
	case []any:
		return "list"
	case Obj, *OMap:
		return "dict"
	case json.Number:
		if !strings.ContainsAny(string(v.(json.Number)), ".eE") {
			return "int"
		}
	case int:
		return "int"
	}
	return "float"
}

// toFloat is Python's float(x).
func toFloat(v any) (float64, error) {
	switch x := v.(type) {
	case json.Number:
		return strconv.ParseFloat(string(x), 64)
	case float64:
		return x, nil
	case int:
		return float64(x), nil
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		switch s {
		case "inf", "+inf", "infinity", "+infinity":
			return math.Inf(1), nil
		case "-inf", "-infinity":
			return math.Inf(-1), nil
		case "nan", "+nan", "-nan":
			return math.NaN(), nil
		}
		f, err := strconv.ParseFloat(strings.ReplaceAll(s, "_", ""), 64)
		if err != nil || strings.HasPrefix(s, "0x") {
			return 0, fmt.Errorf("could not convert string to float: '%s'", x)
		}
		return f, nil
	}
	return 0, fmt.Errorf("float() argument must be a string or a real number, not '%s'", pyTypeName(v))
}

// toInt is Python's int(x).
func toInt(v any) (int, error) {
	switch x := v.(type) {
	case json.Number:
		if i, err := strconv.Atoi(string(x)); err == nil {
			return i, nil
		}
		f, err := strconv.ParseFloat(string(x), 64)
		if err != nil {
			return 0, err
		}
		return int(f), nil
	case float64:
		return int(x), nil
	case int:
		return x, nil
	case bool:
		if x {
			return 1, nil
		}
		return 0, nil
	case string:
		i, err := strconv.Atoi(strings.ReplaceAll(strings.TrimSpace(x), "_", ""))
		if err != nil {
			return 0, fmt.Errorf("invalid literal for int() with base 10: '%s'", x)
		}
		return i, nil
	}
	return 0, fmt.Errorf("int() argument must be a string, a bytes-like object or a real number, not '%s'", pyTypeName(v))
}

// pyFloat formats a float the way Python's repr/str does (shortest form, "3.0" not "3").
func pyFloat(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case math.IsNaN(f):
		return "nan"
	}
	if f != 0 && (math.Abs(f) >= 1e16 || math.Abs(f) < 1e-4) {
		s := strconv.FormatFloat(f, 'e', -1, 64) // 1e+16, 1.5e-05
		mant, exp, _ := strings.Cut(s, "e")
		sign := exp[0]
		exp = strings.TrimLeft(exp[1:], "0")
		if len(exp) < 2 {
			exp = strings.Repeat("0", 2-len(exp)) + exp
		}
		return mant + "e" + string(sign) + exp
	}
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.ContainsAny(s, ".") {
		s += ".0"
	}
	return s
}

// pyStr is Python's str(x) / f-string formatting of a JSON value.
func pyStr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case bool:
		if x {
			return "True"
		}
		return "False"
	case string:
		return x
	case json.Number:
		s := string(x)
		if strings.ContainsAny(s, ".eE") {
			if f, err := strconv.ParseFloat(s, 64); err == nil {
				return pyFloat(f)
			}
		}
		return s
	case float64:
		return pyFloat(x)
	case int:
		return strconv.Itoa(x)
	}
	b, _ := marshal(v)
	return string(b)
}

// round2 is Python's round(x, 2) (correctly rounded, ties to even).
func round2(x float64) float64 {
	f, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', 2, 64), 64)
	return f
}

func str(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return pyStr(v)
}
