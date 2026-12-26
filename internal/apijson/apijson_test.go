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

func TestCoerceQuotedFloats(t *testing.T) {
	t.Run("float64", func(t *testing.T) {
		type target struct {
			V float64 `json:"v"`
		}
		cases := []struct {
			name      string
			rawVal    string
			want      float64
			wantState FieldState
		}{
			{name: "NaN", rawVal: `"NaN"`, want: 0, wantState: FieldInvalid},
			{name: "lowercase nan", rawVal: `"nan"`, want: 0, wantState: FieldInvalid},
			{name: "signed NaN", rawVal: `"-NaN"`, want: 0, wantState: FieldInvalid},
			{name: "padded NaN", rawVal: `" NaN "`, want: 0, wantState: FieldInvalid},
			{name: "+Inf", rawVal: `"+Inf"`, want: 0, wantState: FieldInvalid},
			{name: "-Inf", rawVal: `"-Inf"`, want: 0, wantState: FieldInvalid},
			{name: "Inf", rawVal: `"Inf"`, want: 0, wantState: FieldInvalid},
			{name: "Infinity", rawVal: `"Infinity"`, want: 0, wantState: FieldInvalid},
			{name: "-Infinity", rawVal: `"-Infinity"`, want: 0, wantState: FieldInvalid},
			{name: "padded +Inf", rawVal: `" +Inf "`, want: 0, wantState: FieldInvalid},
			{name: "float64 overflow", rawVal: `"1e309"`, want: 0, wantState: FieldInvalid},
			{name: "float64 negative overflow", rawVal: `"-1e309"`, want: 0, wantState: FieldInvalid},
			{name: "zero", rawVal: `"0"`, want: 0, wantState: FieldPresent},
			{name: "negative zero", rawVal: `"-0"`, want: 0, wantState: FieldPresent},
			{name: "integer string", rawVal: `"42"`, want: 42, wantState: FieldPresent},
			{name: "padded finite decimal", rawVal: `" 1.5 "`, want: 1.5, wantState: FieldPresent},
			{name: "scientific finite", rawVal: `"-3.25e2"`, want: -325, wantState: FieldPresent},
			{name: "max float64", rawVal: `"1.7976931348623157e+308"`, want: math.MaxFloat64, wantState: FieldPresent},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				payload := `{"v":` + tc.rawVal + `}`
				var dst target
				meta, err := UnmarshalObject([]byte(payload), &dst)
				if err != nil {
					t.Fatalf("UnmarshalObject(%s) err = %v", payload, err)
				}
				if meta.Fields["v"] != tc.wantState {
					t.Fatalf("state = %d, want %d (decoded=%v)", meta.Fields["v"], tc.wantState, dst.V)
				}
				if math.IsNaN(dst.V) || math.IsInf(dst.V, 0) || dst.V != tc.want {
					t.Fatalf("V = %v, want %v", dst.V, tc.want)
				}
				if string(meta.Raw) != payload {
					t.Fatalf("meta.Raw = %s, want %s", meta.Raw, payload)
				}
			})
		}
	})

	t.Run("float32", func(t *testing.T) {
		type target struct {
			V float32 `json:"v"`
		}
		cases := []struct {
			name      string
			rawVal    string
			want      float32
			wantState FieldState
		}{
			{name: "NaN", rawVal: `"NaN"`, want: 0, wantState: FieldInvalid},
			{name: "+Inf", rawVal: `"+Inf"`, want: 0, wantState: FieldInvalid},
			{name: "-Inf", rawVal: `"-Inf"`, want: 0, wantState: FieldInvalid},
			{name: "positive overflow", rawVal: `"1e39"`, want: 0, wantState: FieldInvalid},
			{name: "negative overflow", rawVal: `"-1e39"`, want: 0, wantState: FieldInvalid},
			{name: "just above MaxFloat32", rawVal: `"3.5e38"`, want: 0, wantState: FieldInvalid},
			{name: "finite decimal", rawVal: `"1.5"`, want: 1.5, wantState: FieldPresent},
			{name: "scientific finite", rawVal: `"-3.25e2"`, want: -325, wantState: FieldPresent},
			{name: "within MaxFloat32", rawVal: `"3.4028234e+38"`, want: 3.4028234e+38, wantState: FieldPresent},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				payload := `{"v":` + tc.rawVal + `}`
				var dst target
				meta, err := UnmarshalObject([]byte(payload), &dst)
				if err != nil {
					t.Fatalf("UnmarshalObject(%s) err = %v", payload, err)
				}
				if meta.Fields["v"] != tc.wantState {
					t.Fatalf("state = %d, want %d (decoded=%v)", meta.Fields["v"], tc.wantState, dst.V)
				}
				if math.IsNaN(float64(dst.V)) || math.IsInf(float64(dst.V), 0) || dst.V != tc.want {
					t.Fatalf("V = %v, want %v", dst.V, tc.want)
				}
				if string(meta.Raw) != payload {
					t.Fatalf("meta.Raw = %s, want %s", meta.Raw, payload)
				}
			})
		}
	})
}

func TestCoerceExactIntegers(t *testing.T) {
	t.Run("int64", func(t *testing.T) {
		type target struct {
			N int64 `json:"n"`
		}
		cases := []struct {
			name        string
			token       string
			quotedOnly  bool
			want        int64
			wantState   FieldState
		}{
			{name: "2^53-1 decimal", token: "9007199254740991.0", want: 9007199254740991, wantState: FieldPresent},
			{name: "2^53 decimal", token: "9007199254740992.0", want: 9007199254740992, wantState: FieldPresent},
			{name: "2^53+1 decimal", token: "9007199254740993.0", want: 9007199254740993, wantState: FieldPresent},
			{name: "negative 2^53+1 decimal", token: "-9007199254740993.0", want: -9007199254740993, wantState: FieldPresent},
			{name: "2^53+1 exponent", token: "9.007199254740993e15", want: 9007199254740993, wantState: FieldPresent},
			{name: "negative 2^53+1 exponent", token: "-9.007199254740993E+15", want: -9007199254740993, wantState: FieldPresent},
			{name: "2^53+1 negative exponent", token: "90071992547409930e-1", want: 9007199254740993, wantState: FieldPresent},
			{name: "2^53+0.5 fractional", token: "9007199254740992.5", want: 0, wantState: FieldInvalid},
			{name: "2^53+1.5 fractional", token: "9007199254740993.5", want: 0, wantState: FieldInvalid},
			{name: "2^53+1 near-integral fraction", token: "9007199254740993.0000000000000001", want: 0, wantState: FieldInvalid},

			{name: "MaxInt64 decimal", token: "9223372036854775807.0", want: math.MaxInt64, wantState: FieldPresent},
			{name: "MaxInt64 exponent", token: "9.223372036854775807e18", want: math.MaxInt64, wantState: FieldPresent},
			{name: "MaxInt64+1 decimal", token: "9223372036854775808.0", want: 0, wantState: FieldInvalid},
			{name: "MaxInt64+1 exponent", token: "9.223372036854775808e18", want: 0, wantState: FieldInvalid},
			{name: "MinInt64 decimal", token: "-9223372036854775808.0", want: math.MinInt64, wantState: FieldPresent},
			{name: "MinInt64 exponent", token: "-9.223372036854775808e18", want: math.MinInt64, wantState: FieldPresent},
			{name: "MinInt64-1 decimal", token: "-9223372036854775809.0", want: 0, wantState: FieldInvalid},
			{name: "MinInt64-1 exponent", token: "-9.223372036854775809e18", want: 0, wantState: FieldInvalid},
			{name: "MaxInt64 near-integral fraction", token: "9223372036854775807.00000000000000000001", want: 0, wantState: FieldInvalid},
			{name: "1e18", token: "1e18", want: 1000000000000000000, wantState: FieldPresent},
			{name: "-1e18", token: "-1e18", want: -1000000000000000000, wantState: FieldPresent},
			{name: "1e19 overflow", token: "1e19", want: 0, wantState: FieldInvalid},

			{name: "zero decimal", token: "0.0", want: 0, wantState: FieldPresent},
			{name: "negative zero decimal", token: "-0.0", want: 0, wantState: FieldPresent},
			{name: "zero extreme positive exponent", token: "0e1000000000", want: 0, wantState: FieldPresent},
			{name: "zero extreme negative exponent", token: "0.0e-1000000000", want: 0, wantState: FieldPresent},
			{name: "exact negative exponent", token: "100e-2", want: 1, wantState: FieldPresent},
			{name: "trailing zeros cancel negative exponent", token: "1000000000000000000000e-20", want: 10, wantState: FieldPresent},
			{name: "leading fractional zeros cancel positive exponent", token: "0.00000000000000000001e20", want: 1, wantState: FieldPresent},

			{name: "near-integral above 1", token: "1.0000000000000001", want: 0, wantState: FieldInvalid},
			{name: "near-integral below 1", token: "0.9999999999999999", want: 0, wantState: FieldInvalid},
			{name: "1e-1 fractional", token: "1e-1", want: 0, wantState: FieldInvalid},
			{name: "12345e-2 fractional", token: "12345e-2", want: 0, wantState: FieldInvalid},

			{name: "extreme positive exponent", token: "1e1000000000", want: 0, wantState: FieldInvalid},
			{name: "extreme negative sign positive exponent", token: "-1e1000000000", want: 0, wantState: FieldInvalid},
			{name: "extreme negative exponent", token: "1e-1000000000", want: 0, wantState: FieldInvalid},
			{name: "float64-overflowing exponent", token: "1e309", want: 0, wantState: FieldInvalid},
			{name: "int64-overflowing exponent", token: "1e999999999999999999999999999", want: 0, wantState: FieldInvalid},

			{name: "quoted leading plus decimal", token: "+42.0", quotedOnly: true, want: 42, wantState: FieldPresent},
			{name: "quoted trailing dot", token: "1.", quotedOnly: true, want: 1, wantState: FieldPresent},
			{name: "quoted leading dot zero", token: ".0", quotedOnly: true, want: 0, wantState: FieldPresent},
			{name: "quoted leading dot exponent", token: ".5e1", quotedOnly: true, want: 5, wantState: FieldPresent},
			{name: "quoted empty", token: "", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted dot only", token: ".", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted incomplete exponent", token: "1e", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted signed incomplete exponent", token: "1e+", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted trailing garbage", token: "1e2x", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted NaN", token: "NaN", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted +Inf", token: "+Inf", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted hex", token: "0x10", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted underscore", token: "1_000.0", quotedOnly: true, want: 0, wantState: FieldInvalid},
			{name: "quoted rational", token: "6/3", quotedOnly: true, want: 0, wantState: FieldInvalid},
		}

		for _, tc := range cases {
			variants := []struct {
				label string
				raw   string
			}{
				{label: "quoted", raw: `"` + tc.token + `"`},
			}
			if !tc.quotedOnly {
				variants = append([]struct {
					label string
					raw   string
				}{{label: "unquoted", raw: tc.token}}, variants...)
			}
			for _, v := range variants {
				t.Run(tc.name+"/"+v.label, func(t *testing.T) {
					payload := `{"n":` + v.raw + `}`
					var dst target
					meta, err := UnmarshalObject([]byte(payload), &dst)
					if err != nil {
						t.Fatalf("UnmarshalObject(%s) err = %v", payload, err)
					}
					if meta.Fields["n"] != tc.wantState {
						t.Fatalf("state = %d, want %d (decoded=%d)", meta.Fields["n"], tc.wantState, dst.N)
					}
					if dst.N != tc.want {
						t.Fatalf("N = %d, want %d", dst.N, tc.want)
					}
					if string(meta.Raw) != payload {
						t.Fatalf("meta.Raw = %s, want %s", meta.Raw, payload)
					}
				})
			}
		}
	})

	t.Run("int8 range", func(t *testing.T) {
		type target struct {
			N int8 `json:"n"`
		}
		cases := []struct {
			raw       string
			want      int8
			wantState FieldState
		}{
			{raw: `127.0`, want: 127, wantState: FieldPresent},
			{raw: `"127.0"`, want: 127, wantState: FieldPresent},
			{raw: `-128.0`, want: -128, wantState: FieldPresent},
			{raw: `"-128.0"`, want: -128, wantState: FieldPresent},
			{raw: `128.0`, want: 0, wantState: FieldInvalid},
			{raw: `"128.0"`, want: 0, wantState: FieldInvalid},
			{raw: `-129.0`, want: 0, wantState: FieldInvalid},
			{raw: `"-129.0"`, want: 0, wantState: FieldInvalid},
			{raw: `1e2`, want: 100, wantState: FieldPresent},
			{raw: `1e3`, want: 0, wantState: FieldInvalid},
		}
		for _, tc := range cases {
			payload := `{"n":` + tc.raw + `}`
			var dst target
			meta, err := UnmarshalObject([]byte(payload), &dst)
			if err != nil {
				t.Fatalf("UnmarshalObject(%s) err = %v", payload, err)
			}
			if meta.Fields["n"] != tc.wantState || dst.N != tc.want {
				t.Fatalf("%s: got (%d, state=%d), want (%d, state=%d)", payload, dst.N, meta.Fields["n"], tc.want, tc.wantState)
			}
		}
	})
}
