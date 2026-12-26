package apijson

import (
	"encoding/json"
	"math"
	"testing"
	"time"
)

type opt struct {
	set bool
	v   string
}

func (o opt) IsOmitted() bool { return !o.set }
func (o opt) MarshalJSON() ([]byte, error) {
	return json.Marshal(o.v)
}

type params struct {
	Name    string `json:"name"`
	Nick    opt    `json:"nick"`
	Skip    string `json:"-"`
	private string
	HTML    string `json:"html,omitempty"`
}

func TestMarshalObject(t *testing.T) {
	got, err := MarshalObject(params{Name: "a", HTML: "<&>", private: "x"})
	if err != nil || string(got) != `{"name":"a","html":"<&>"}` {
		t.Fatalf("got %s, %v", got, err)
	}
	got, _ = MarshalObject(&params{Nick: opt{set: true, v: "n"}})
	if string(got) != `{"name":"","nick":"n","html":""}` {
		t.Fatalf("got %s", got)
	}
	var nilParams *params
	if got, _ := MarshalObject(nilParams); string(got) != "null" {
		t.Fatalf("nil: %s", got)
	}
	if _, err := MarshalObject(struct {
		C chan int `json:"c"`
	}{}); err == nil {
		t.Fatal("want an error for an unsupported type")
	}
}

type inner struct {
	A int64 `json:"a"`
}

type resp struct {
	S     string            `json:"s"`
	I     int64             `json:"i"`
	F     float64           `json:"f"`
	B     bool              `json:"b"`
	T     time.Time         `json:"t"`
	L     []int64           `json:"l"`
	M     map[string]int64  `json:"m"`
	O     inner             `json:"o"`
	Any   any               `json:"any"`
	Bad   int64             `json:"bad"`
	BadL  []int64           `json:"bad_l"`
	BadM  map[string]int64  `json:"bad_m"`
	BadT  time.Time         `json:"bad_t"`
	BadTS time.Time         `json:"bad_ts"`
	BadB  bool              `json:"bad_b"`
	BadF  float64           `json:"bad_f"`
	BadS  string            `json:"bad_s"`
	Nulls map[string]string `json:"nulls"`
}

func TestUnmarshalObjectCoerces(t *testing.T) {
	data := `{
		"s": 12.5, "i": "42", "f": "1.5", "b": "true", "t": "2025-06-01 10:00:00",
		"l": [1, "2", null, 3.0], "m": {"x": "7", "y": null}, "o": {"a": 1},
		"any": [1, "a"], "bad": "x", "bad_l": "x", "bad_m": [1], "bad_t": 5,
		"bad_ts": "yesterday", "bad_b": 3, "bad_f": true, "bad_s": {"a": 1},
		"nulls": null, "extra": 1
	}`
	var r resp
	meta, err := UnmarshalObject([]byte(data), &r)
	if err != nil {
		t.Fatal(err)
	}
	if r.S != "12.5" || r.I != 42 || r.F != 1.5 || !r.B || r.T.Hour() != 10 || r.O.A != 1 {
		t.Errorf("coerced %+v", r)
	}
	if len(r.L) != 4 || r.L[1] != 2 || r.L[2] != 0 || r.L[3] != 3 {
		t.Errorf("list %v", r.L)
	}
	if r.M["x"] != 7 || r.M["y"] != 0 {
		t.Errorf("map %v", r.M)
	}
	for _, k := range []string{"bad", "bad_l", "bad_m", "bad_t", "bad_ts", "bad_b", "bad_f", "bad_s"} {
		if meta.Fields[k] != FieldInvalid {
			t.Errorf("%s: state %d, want invalid", k, meta.Fields[k])
		}
	}
	if meta.Fields["nulls"] != FieldNull || meta.Fields["s"] != FieldPresent {
		t.Error("states")
	}
	if _, ok := meta.Extra["extra"]; !ok || len(meta.Extra) != 1 {
		t.Errorf("extra %v", meta.Extra)
	}
}

func TestUnmarshalObjectNonObjects(t *testing.T) {
	var r resp
	for _, data := range []string{`null`, `[1,2]`, `"text"`, ``, `  `} {
		meta, err := UnmarshalObject([]byte(data), &r)
		if err != nil || meta.Fields != nil || string(meta.Raw) != data {
			t.Errorf("%q: %+v %v", data, meta, err)
		}
	}
	for _, data := range []string{`{bad`, `[1,`} {
		if _, err := UnmarshalObject([]byte(data), &r); err == nil {
			t.Errorf("%q: want an error", data)
		}
	}
}

func TestIntOverflowIsInvalid(t *testing.T) {
	var r struct {
		N int8 `json:"n"`
	}
	meta, _ := UnmarshalObject([]byte(`{"n": "300"}`), &r)
	if meta.Fields["n"] != FieldInvalid {
		t.Fatal("overflow accepted")
	}
}

func TestFields(t *testing.T) {
	idx, names := Fields(reflectTypeOf(params{}), "json")
	if len(idx) != 3 || names[0] != "name" || names[2] != "html" {
		t.Fatalf("%v %v", idx, names)
	}
}

func TestMarshalObjectFastPaths(t *testing.T) {
	type allScalars struct {
		S   string  `json:"s"`
		Esc string  `json:"esc"`
		B   bool    `json:"b"`
		I   int64   `json:"i"`
		U   uint64  `json:"u"`
		F32 float32 `json:"f32"`
		F64 float64 `json:"f64"`
		Sci float64 `json:"sci"`
	}
	v := allScalars{S: "plain", Esc: "a\"b\n日本語", B: true, I: -42, U: 99, F32: 1.5, F64: 2.25, Sci: 1e-9}
	got, err := MarshalObject(v)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"s":"plain","esc":"a\"b\n日本語","b":true,"i":-42,"u":99,"f32":1.5,"f64":2.25,"sci":1e-9}`
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
	// Marshal scalar fast paths
	for _, tc := range []struct {
		v    any
		want string
	}{
		{"hello", `"hello"`},
		{true, "true"},
		{false, "false"},
		{int(7), "7"},
		{int64(-9), "-9"},
	} {
		b, err := Marshal(tc.v)
		if err != nil || string(b) != tc.want {
			t.Fatalf("Marshal(%v) = %s, %v; want %s", tc.v, b, err, tc.want)
		}
	}
}

func TestUnmarshalObjectEdgeCases(t *testing.T) {
	type target struct {
		Name string  `json:"name"`
		Flag bool    `json:"flag"`
		N    int64   `json:"n"`
		U    uint64  `json:"u"`
		F    float64 `json:"f"`
	}
	// Escaped key name, duplicate key overridden by null, whitespace around values, nested extra object.
	data := `{ "na\u006de" : "first" , "name" : null , "flag" : false , "n" : -12 , "u" : 7 , "f" : 3.5 , "extra\nkey" : {"a":"\"}"} }`
	var r target
	meta, err := UnmarshalObject([]byte(data), &r)
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "" || meta.Fields["name"] != FieldNull {
		t.Fatalf("duplicate key + null: name=%q state=%d", r.Name, meta.Fields["name"])
	}
	if r.Flag || r.N != -12 || r.U != 7 || r.F != 3.5 {
		t.Fatalf("decoded %+v", r)
	}
	if string(meta.Extra["extra\nkey"]) != `{"a":"\"}"}` {
		t.Fatalf("extra = %s", meta.Extra["extra\nkey"])
	}
	// Empty object produces non-nil Fields map.
	var empty target
	meta, err = UnmarshalObject([]byte(`{   }`), &empty)
	if err != nil || meta.Fields == nil || len(meta.Fields) != 0 {
		t.Fatalf("empty object: %+v %v", meta, err)
	}
}

func TestExtraFieldsIsolatedFromRaw(t *testing.T) {
	type target struct {
		Known string `json:"known"`
	}
	orig := `{"extra":[1,2],"known":"ok"}`
	var r target
	meta, err := UnmarshalObject([]byte(orig), &r)
	if err != nil {
		t.Fatal(err)
	}
	extra := meta.Extra["extra"]
	if string(extra) != `[1,2]` {
		t.Fatalf("extra = %s", extra)
	}
	// Mutate in place and append past the end; meta.Raw must stay untouched.
	extra[0] = '{'
	_ = append(extra, []byte(`,"known":"corrupted"}`)...)
	if string(meta.Raw) != orig {
		t.Fatalf("meta.Raw mutated: got %s, want %s", meta.Raw, orig)
	}
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(meta.Raw, &probe); err != nil || string(probe["known"]) != `"ok"` {
		t.Fatalf("known field lookup after extra mutation: %v, %s", err, probe["known"])
	}
}

func TestUnmarshalObjectDuplicateFieldsLastValueWins(t *testing.T) {
	type nested struct {
		A int64 `json:"a"`
		B int64 `json:"b"`
	}
	type target struct {
		M map[string]int64 `json:"m"`
		O nested           `json:"o"`
	}
	data := `{"m":{"a":1},"m":{"b":2},"o":{"a":1,"b":2},"o":{"b":9}}`
	var r target
	meta, err := UnmarshalObject([]byte(data), &r)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.M) != 1 || r.M["b"] != 2 {
		t.Fatalf("duplicate map merged instead of last-value-wins: %v", r.M)
	}
	if _, hasA := r.M["a"]; hasA {
		t.Fatalf("stale map key 'a' survived: %v", r.M)
	}
	if r.O.A != 0 || r.O.B != 9 {
		t.Fatalf("duplicate struct merged instead of last-value-wins: %+v", r.O)
	}
	if meta.Fields["m"] != FieldPresent || meta.Fields["o"] != FieldPresent {
		t.Fatalf("field states: %+v", meta.Fields)
	}
}

func TestMarshalObjectInterfaceOmittable(t *testing.T) {
	type withInterface struct {
		Keep string    `json:"keep"`
		Any  any       `json:"any"`
		Omit Omittable `json:"omit"`
	}
	got, err := MarshalObject(withInterface{Keep: "a", Any: opt{}})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"keep":"a","omit":null}` {
		t.Fatalf("omitted Opt inside any was not omitted: %s", got)
	}
	got, err = MarshalObject(withInterface{Keep: "a", Any: opt{set: true, v: "v"}, Omit: opt{}})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"keep":"a","any":"v"}` {
		t.Fatalf("set Opt inside any / omitted Omittable interface: %s", got)
	}
	got, err = MarshalObject(withInterface{Keep: "a", Any: nil, Omit: opt{set: true, v: "z"}})
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"keep":"a","any":null,"omit":"z"}` {
		t.Fatalf("nil any / set Omittable interface: %s", got)
	}
}
