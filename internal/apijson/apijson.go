// Package apijson encodes request parameters and decodes responses.
//
// Encoding skips optional fields that were never set (see didit.Opt).
// Decoding is lenient: a field whose JSON value does not fit its Go type is
// left at its zero value and reported as invalid instead of failing the whole
// response, and fields the Go type does not know are kept.
package apijson

import (
	"bytes"
	"encoding"
	"encoding/json"
	"math"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Omittable is implemented by optional values; an omitted value is not sent.
type Omittable interface {
	IsOmitted() bool
}

// FieldState says how a known field appeared in a decoded object.
type FieldState uint8

// Field states.
const (
	// FieldPresent: the field had a value that fits its Go type.
	FieldPresent FieldState = iota + 1
	// FieldNull: the field was JSON null.
	FieldNull
	// FieldInvalid: the field had a value that does not fit its Go type; the
	// Go field holds its zero value.
	FieldInvalid
)

// Metadata describes a decoded JSON object.
type Metadata struct {
	Raw    json.RawMessage
	Fields map[string]FieldState
	Extra  map[string]json.RawMessage
}

type fieldInfo struct {
	index        int
	name         string
	jsonKeyColon []byte
	omittable    bool
	isInterface  bool
	zeroOmitted  bool
	directEncode bool
	directDecode bool
}

type cachedFields struct {
	list   []fieldInfo
	byName map[string]fieldInfo
}

var (
	omittableType       = reflect.TypeOf((*Omittable)(nil)).Elem()
	jsonMarshalerType   = reflect.TypeOf((*json.Marshaler)(nil)).Elem()
	textMarshalerType   = reflect.TypeOf((*encoding.TextMarshaler)(nil)).Elem()
	jsonUnmarshalerType = reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()
	textUnmarshalerType = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()
)

func isScalarKind(k reflect.Kind) bool {
	switch k {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

var (
	jsonFieldCache sync.Map // reflect.Type -> *cachedFields (tag == "json")
	fieldCache     sync.Map // struct{t reflect.Type; tag string} -> *cachedFields
)

func jsonStructFields(t reflect.Type) *cachedFields {
	if cached, ok := jsonFieldCache.Load(t); ok {
		return cached.(*cachedFields)
	}
	cf := buildStructFields(t, "json")
	jsonFieldCache.Store(t, cf)
	return cf
}

func structFields(t reflect.Type, tag string) *cachedFields {
	if tag == "json" {
		return jsonStructFields(t)
	}
	key := struct {
		t   reflect.Type
		tag string
	}{t, tag}
	if cached, ok := fieldCache.Load(key); ok {
		return cached.(*cachedFields)
	}
	cf := buildStructFields(t, tag)
	fieldCache.Store(key, cf)
	return cf
}

func buildStructFields(t reflect.Type, tag string) *cachedFields {
	cf := &cachedFields{}
	if tag == "json" {
		cf.byName = make(map[string]fieldInfo)
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get(tag), ",")
		if name == "" || name == "-" {
			continue
		}
		info := fieldInfo{index: i, name: name}
		if tag == "json" {
			keyBytes, _ := Marshal(name) // strings always encode
			info.jsonKeyColon = append(keyBytes, ':')
			info.isInterface = f.Type.Kind() == reflect.Interface
			info.omittable = f.Type.Implements(omittableType)
			if info.omittable && !info.isInterface {
				info.zeroOmitted = reflect.Zero(f.Type).Interface().(Omittable).IsOmitted()
			}
			if isScalarKind(f.Type.Kind()) {
				ptr := reflect.PointerTo(f.Type)
				info.directEncode = !f.Type.Implements(jsonMarshalerType) && !ptr.Implements(jsonMarshalerType) &&
					!f.Type.Implements(textMarshalerType) && !ptr.Implements(textMarshalerType)
				info.directDecode = !ptr.Implements(jsonUnmarshalerType) && !ptr.Implements(textUnmarshalerType)
			}
			cf.byName[name] = info
		}
		cf.list = append(cf.list, info)
	}
	return cf
}

// Fields returns the exported struct fields of t carrying tag, in order, as
// (field index, tag name) pairs.
func Fields(t reflect.Type, tag string) (indexes []int, names []string) {
	list := structFields(t, tag).list
	indexes = make([]int, len(list))
	names = make([]string, len(list))
	for i, f := range list {
		indexes[i] = f.index
		names[i] = f.name
	}
	return indexes, names
}

func isSimpleASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x20 || c >= 0x80 || c == '"' || c == '\\' {
			return false
		}
	}
	return true
}

func isSimpleASCIIBytes(b []byte) bool {
	for _, c := range b {
		if c < 0x20 || c >= 0x80 || c == '"' || c == '\\' {
			return false
		}
	}
	return true
}

func appendDirectScalar(buf []byte, fv reflect.Value) ([]byte, bool) {
	switch fv.Kind() {
	case reflect.String:
		s := fv.String()
		if !isSimpleASCII(s) {
			return buf, false
		}
		buf = append(buf, '"')
		buf = append(buf, s...)
		return append(buf, '"'), true
	case reflect.Bool:
		return strconv.AppendBool(buf, fv.Bool()), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.AppendInt(buf, fv.Int(), 10), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.AppendUint(buf, fv.Uint(), 10), true
	case reflect.Float32:
		f := fv.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return buf, false
		}
		return appendJSONFloat(buf, f, 32), true
	case reflect.Float64:
		f := fv.Float()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return buf, false
		}
		return appendJSONFloat(buf, f, 64), true
	}
	return buf, false
}

// appendJSONFloat matches encoding/json's floatEncoder formatting.
func appendJSONFloat(b []byte, f float64, bits int) []byte {
	abs := math.Abs(f)
	fmtByte := byte('f')
	if abs != 0 && (bits == 64 && (abs < 1e-6 || abs >= 1e21) || bits == 32 && (float32(abs) < 1e-6 || float32(abs) >= 1e21)) {
		fmtByte = 'e'
	}
	b = strconv.AppendFloat(b, f, fmtByte, -1, bits)
	if fmtByte == 'e' {
		// clean up e-09 to e-9 (matching encoding/json)
		n := len(b)
		if n >= 4 && b[n-4] == 'e' && b[n-3] == '-' && b[n-2] == '0' {
			b[n-2] = b[n-1]
			b = b[:n-1]
		}
	}
	return b
}

// MarshalObject encodes the json-tagged fields of the struct v, in field
// order, skipping omitted optional values. It is used by the generated
// MarshalJSON methods of parameter types.
func MarshalObject(v any) ([]byte, error) {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return []byte("null"), nil
		}
		rv = rv.Elem()
	}
	list := jsonStructFields(rv.Type()).list
	out := make([]byte, 0, 64)
	out = append(out, '{')
	var encBuf bytes.Buffer
	var enc *json.Encoder
	first := true
	for _, f := range list {
		fv := rv.Field(f.index)
		if f.omittable || f.isInterface {
			if f.zeroOmitted && fv.IsZero() {
				continue
			}
			if !f.isInterface || !fv.IsNil() {
				if o, ok := fv.Interface().(Omittable); ok && o.IsOmitted() {
					continue
				}
			}
		}
		if !first {
			out = append(out, ',')
		}
		first = false
		out = append(out, f.jsonKeyColon...)
		if f.directEncode {
			if next, ok := appendDirectScalar(out, fv); ok {
				out = next
				continue
			}
		}
		if enc == nil {
			enc = json.NewEncoder(&encBuf)
			enc.SetEscapeHTML(false)
		} else {
			encBuf.Reset()
		}
		if err := enc.Encode(fv.Interface()); err != nil {
			return nil, err
		}
		b := encBuf.Bytes()
		if len(b) > 0 && b[len(b)-1] == '\n' {
			b = b[:len(b)-1]
		}
		out = append(out, b...)
	}
	out = append(out, '}')
	return out, nil
}

// Marshal is json.Marshal without HTML escaping and without the trailing
// newline.
func Marshal(v any) ([]byte, error) {
	switch x := v.(type) {
	case string:
		if isSimpleASCII(x) {
			b := make([]byte, 0, len(x)+2)
			b = append(b, '"')
			b = append(b, x...)
			return append(b, '"'), nil
		}
	case bool:
		if x {
			return []byte("true"), nil
		}
		return []byte("false"), nil
	case int:
		return strconv.AppendInt(make([]byte, 0, 20), int64(x), 10), nil
	case int64:
		return strconv.AppendInt(make([]byte, 0, 20), x, 10), nil
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// UnmarshalObject decodes the JSON object data into the struct pointed to by
// dst and describes what it found. A JSON value that is not an object leaves
// dst unchanged and is not an error; invalid JSON is.
func UnmarshalObject(data []byte, dst any) (Metadata, error) {
	rawCopy := make([]byte, len(data))
	copy(rawCopy, data)
	meta := Metadata{Raw: rawCopy}
	trimmed := bytes.TrimSpace(rawCopy)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		if len(trimmed) > 0 {
			var probe any
			if err := json.Unmarshal(trimmed, &probe); err != nil {
				return meta, err
			}
		}
		return meta, nil
	}
	if !json.Valid(trimmed) {
		var probe any
		return meta, json.Unmarshal(trimmed, &probe)
	}
	rv := reflect.ValueOf(dst).Elem()
	cf := jsonStructFields(rv.Type())
	meta.Fields = make(map[string]FieldState)
	i := skipJSONSpace(trimmed, 1) // skip '{'
	if i < len(trimmed) && trimmed[i] == '}' {
		return meta, nil
	}
	for i < len(trimmed) {
		keyEnd := scanJSONString(trimmed, i)
		keyRaw := trimmed[i:keyEnd]
		i = skipJSONSpace(trimmed, keyEnd)
		i++ // skip ':'
		i = skipJSONSpace(trimmed, i)
		valEnd := scanJSONValue(trimmed, i)
		valRaw := trimmed[i:valEnd]

		keyInner := keyRaw[1 : len(keyRaw)-1]
		var f fieldInfo
		var known bool
		var keyName string
		if isSimpleASCIIBytes(keyInner) {
			f, known = cf.byName[string(keyInner)]
			if !known {
				keyName = string(keyInner)
			}
		} else {
			_ = json.Unmarshal(keyRaw, &keyName)
			f, known = cf.byName[keyName]
		}
		if known {
			fv := rv.Field(f.index)
			if meta.Fields[f.name] != 0 {
				fv.Set(reflect.Zero(fv.Type()))
			}
			if isNull(valRaw) {
				meta.Fields[f.name] = FieldNull
			} else if decodeValue(valRaw, fv, f.directDecode) {
				meta.Fields[f.name] = FieldPresent
			} else {
				meta.Fields[f.name] = FieldInvalid
			}
		} else {
			if meta.Extra == nil {
				meta.Extra = make(map[string]json.RawMessage)
			}
			meta.Extra[keyName] = bytes.Clone(valRaw)
		}

		i = skipJSONSpace(trimmed, valEnd)
		if i >= len(trimmed) || trimmed[i] == '}' {
			break
		}
		i++ // skip ','
		i = skipJSONSpace(trimmed, i)
	}
	return meta, nil
}

func skipJSONSpace(b []byte, i int) int {
	for i < len(b) && (b[i] == ' ' || b[i] == '\t' || b[i] == '\n' || b[i] == '\r') {
		i++
	}
	return i
}

// scanJSONString returns the index immediately after the closing quote of a
// validated JSON string starting at b[i] == '"'.
func scanJSONString(b []byte, i int) int {
	i++ // skip opening '"'
	for i < len(b) {
		c := b[i]
		if c == '"' {
			return i + 1
		}
		if c == '\\' {
			i += 2
			continue
		}
		i++
	}
	return i
}

// scanJSONValue returns the index immediately after a validated JSON value
// starting at b[i].
func scanJSONValue(b []byte, i int) int {
	switch b[i] {
	case '"':
		return scanJSONString(b, i)
	case '{', '[':
		depth := 0
		for i < len(b) {
			switch b[i] {
			case '"':
				i = scanJSONString(b, i)
				continue
			case '{', '[':
				depth++
			case '}', ']':
				depth--
				if depth == 0 {
					return i + 1
				}
			}
			i++
		}
		return i
	default:
		for i < len(b) {
			switch b[i] {
			case ' ', '\t', '\n', '\r', ',', '}', ']':
				return i
			}
			i++
		}
		return i
	}
}

func isNull(raw json.RawMessage) bool {
	if len(raw) == 4 && raw[0] == 'n' && raw[1] == 'u' && raw[2] == 'l' && raw[3] == 'l' {
		return true
	}
	if len(raw) > 4 && (raw[0] <= ' ' || raw[len(raw)-1] <= ' ') {
		trimmed := bytes.TrimSpace(raw)
		return len(trimmed) == 4 && trimmed[0] == 'n' && trimmed[1] == 'u' && trimmed[2] == 'l' && trimmed[3] == 'l'
	}
	return false
}

var timeType = reflect.TypeOf(time.Time{})

// decodeValue decodes raw into v, coercing near misses (a number sent as a
// string, a date-time without a time zone, ...). It reports whether the value
// could be decoded; on failure v is left at its zero value.
func decodeValue(raw json.RawMessage, v reflect.Value, direct bool) bool {
	if direct && len(raw) > 0 {
		if raw[0] <= ' ' || raw[len(raw)-1] <= ' ' {
			raw = bytes.TrimSpace(raw)
		}
		switch v.Kind() {
		case reflect.String:
			if len(raw) >= 2 && raw[0] == '"' && raw[len(raw)-1] == '"' && isSimpleASCIIBytes(raw[1:len(raw)-1]) {
				v.SetString(string(raw[1 : len(raw)-1]))
				return true
			}
		case reflect.Bool:
			if len(raw) == 4 && raw[0] == 't' && raw[1] == 'r' && raw[2] == 'u' && raw[3] == 'e' {
				v.SetBool(true)
				return true
			}
			if len(raw) == 5 && raw[0] == 'f' && raw[1] == 'a' && raw[2] == 'l' && raw[3] == 's' && raw[4] == 'e' {
				v.SetBool(false)
				return true
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if raw[0] == '-' || (raw[0] >= '0' && raw[0] <= '9') {
				if n, err := strconv.ParseInt(string(raw), 10, 64); err == nil && !v.OverflowInt(n) {
					v.SetInt(n)
					return true
				}
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if raw[0] >= '0' && raw[0] <= '9' {
				if n, err := strconv.ParseUint(string(raw), 10, 64); err == nil && !v.OverflowUint(n) {
					v.SetUint(n)
					return true
				}
			}
		case reflect.Float32, reflect.Float64:
			if raw[0] == '-' || (raw[0] >= '0' && raw[0] <= '9') {
				if f, err := strconv.ParseFloat(string(raw), 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && !v.OverflowFloat(f) {
					v.SetFloat(f)
					return true
				}
			}
		}
	}
	if err := json.Unmarshal(raw, v.Addr().Interface()); err == nil {
		return true
	}
	v.Set(reflect.Zero(v.Type()))
	switch {
	case v.Type() == timeType:
		var s string
		if json.Unmarshal(raw, &s) != nil {
			return false
		}
		t, ok := parseTime(s)
		if ok {
			v.Set(reflect.ValueOf(t))
		}
		return ok
	case v.Kind() == reflect.Slice:
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return false
		}
		out := reflect.MakeSlice(v.Type(), len(items), len(items))
		for i, item := range items {
			if !isNull(item) {
				decodeValue(item, out.Index(i), false)
			}
		}
		v.Set(out)
		return true
	case v.Kind() == reflect.Map && v.Type().Key().Kind() == reflect.String:
		var items map[string]json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return false
		}
		out := reflect.MakeMapWithSize(v.Type(), len(items))
		for key, item := range items {
			elem := reflect.New(v.Type().Elem()).Elem()
			if !isNull(item) {
				decodeValue(item, elem, false)
			}
			out.SetMapIndex(reflect.ValueOf(key).Convert(v.Type().Key()), elem)
		}
		v.Set(out)
		return true
	}
	return coerceScalar(raw, v)
}

func coerceScalar(raw json.RawMessage, v reflect.Value) bool {
	text := string(bytes.TrimSpace(raw))
	var s string
	isString := json.Unmarshal(raw, &s) == nil
	switch v.Kind() {
	case reflect.String:
		if text == "true" || text == "false" || (len(text) > 0 && (text[0] == '-' || (text[0] >= '0' && text[0] <= '9'))) {
			v.SetString(text)
			return true
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if isString {
			text = strings.TrimSpace(s)
		}
		if n, err := strconv.ParseInt(text, 10, 64); err == nil && !v.OverflowInt(n) {
			v.SetInt(n)
			return true
		}
		if n, ok := parseExactInt64(text); ok && !v.OverflowInt(n) {
			v.SetInt(n)
			return true
		}
	case reflect.Float32, reflect.Float64:
		if isString {
			if f, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && !v.OverflowFloat(f) {
				v.SetFloat(f)
				return true
			}
		}
	case reflect.Bool:
		if isString {
			if b, err := strconv.ParseBool(strings.TrimSpace(s)); err == nil {
				v.SetBool(b)
				return true
			}
		}
	}
	return false
}

// parseExactInt64 parses a decimal number string with an optional fraction
// and base-10 exponent into an exact int64. It succeeds only when the syntax
// is a valid decimal number, the mathematical value is an exact integer, and
// it fits in int64.
func parseExactInt64(s string) (int64, bool) {
	n := len(s)
	if n == 0 {
		return 0, false
	}
	i := 0
	neg := false
	switch s[i] {
	case '-':
		neg = true
		i++
	case '+':
		i++
	}

	intStart := i
	for i < n && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	intPart := s[intStart:i]

	var fracPart string
	if i < n && s[i] == '.' {
		i++
		fracStart := i
		for i < n && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		fracPart = s[fracStart:i]
	}

	if len(intPart) == 0 && len(fracPart) == 0 {
		return 0, false
	}

	var exp int64
	if i < n && (s[i] == 'e' || s[i] == 'E') {
		i++
		expNeg := false
		if i < n && (s[i] == '-' || s[i] == '+') {
			expNeg = s[i] == '-'
			i++
		}
		expStart := i
		// Saturate exponent magnitude past len(s)+32: |scale0| <= len(s), so any
		// larger positive exponent guarantees overflow and any larger negative
		// exponent guarantees a fractional value for non-zero significands.
		limit := int64(n) + 32
		var expMag int64
		for i < n && s[i] >= '0' && s[i] <= '9' {
			if expMag < limit {
				expMag = expMag*10 + int64(s[i]-'0')
				if expMag > limit {
					expMag = limit
				}
			}
			i++
		}
		if i == expStart {
			return 0, false
		}
		if expNeg {
			exp = -expMag
		} else {
			exp = expMag
		}
	}

	if i != n {
		return 0, false
	}

	first := -1
	last := -1
	for idx := 0; idx < len(intPart); idx++ {
		if intPart[idx] != '0' {
			if first == -1 {
				first = idx
			}
			last = idx
		}
	}
	for idx := 0; idx < len(fracPart); idx++ {
		if fracPart[idx] != '0' {
			pos := len(intPart) + idx
			if first == -1 {
				first = pos
			}
			last = pos
		}
	}
	if first == -1 {
		return 0, true
	}

	sigLen := int64(last - first + 1)
	scale := int64(len(intPart)) - 1 - int64(last) + exp
	if scale < 0 || sigLen > 19 || scale > 19-sigLen {
		return 0, false
	}

	var u uint64
	for pos := first; pos <= last; pos++ {
		var d byte
		if pos < len(intPart) {
			d = intPart[pos]
		} else {
			d = fracPart[pos-len(intPart)]
		}
		u = u*10 + uint64(d-'0')
	}
	for k := int64(0); k < scale; k++ {
		u *= 10
	}

	if neg {
		const maxNeg uint64 = 1 << 63
		if u > maxNeg {
			return 0, false
		}
		if u == maxNeg {
			return math.MinInt64, true
		}
		return -int64(u), true
	}
	if u > math.MaxInt64 {
		return 0, false
	}
	return int64(u), true
}

var timeLayouts = []string{
	time.RFC3339Nano,
	"2006-01-02T15:04:05.999999999",
	"2006-01-02 15:04:05.999999999Z07:00",
	"2006-01-02 15:04:05.999999999",
	"2006-01-02",
}

func parseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
