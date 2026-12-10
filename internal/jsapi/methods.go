// Package jsapi is the shared authority describing which JavaScript built-in
// instance methods the compiler may emit and the runtime actually implements.
// Validation and code generation both consult this catalog so unsupported
// methods fail with TSG3002 instead of producing silently wrong Go.
package jsapi

import "strings"

// Receiver identifies the intrinsic family that owns a method.
type Receiver uint8

const (
	ReceiverUnknown Receiver = iota
	ReceiverString
	ReceiverArray
	ReceiverObject
	ReceiverFunction
	ReceiverPromise
	ReceiverNumber
	ReceiverRegExp
	ReceiverMap
	ReceiverSet
	ReceiverWeakMap
)

var methodReceivers = map[string][]Receiver{
	// String.prototype
	"charAt":            {ReceiverString},
	"charCodeAt":        {ReceiverString},
	"codePointAt":       {ReceiverString},
	"at":                {ReceiverString, ReceiverArray},
	"slice":             {ReceiverString, ReceiverArray},
	"substring":         {ReceiverString},
	"substr":            {ReceiverString},
	"indexOf":           {ReceiverString, ReceiverArray},
	"lastIndexOf":       {ReceiverString, ReceiverArray},
	"includes":          {ReceiverString, ReceiverArray},
	"startsWith":        {ReceiverString},
	"endsWith":          {ReceiverString},
	"split":             {ReceiverString},
	"replace":           {ReceiverString},
	"toLowerCase":       {ReceiverString},
	"toLocaleLowerCase": {ReceiverString},
	"toUpperCase":       {ReceiverString},
	"toLocaleUpperCase": {ReceiverString},
	"trim":              {ReceiverString},
	"trimStart":         {ReceiverString},
	"trimEnd":           {ReceiverString},
	"repeat":            {ReceiverString},
	"concat":            {ReceiverString, ReceiverArray},
	"padStart":          {ReceiverString},
	"padEnd":            {ReceiverString},
	"match":             {ReceiverString},
	"localeCompare":     {ReceiverString},
	"test":              {ReceiverRegExp},
	// Array.prototype
	"push":          {ReceiverArray},
	"pop":           {ReceiverArray},
	"shift":         {ReceiverArray},
	"unshift":       {ReceiverArray},
	"join":          {ReceiverArray},
	"reverse":       {ReceiverArray},
	"forEach":       {ReceiverArray, ReceiverMap, ReceiverSet},
	"map":           {ReceiverArray},
	"filter":        {ReceiverArray},
	"some":          {ReceiverArray},
	"every":         {ReceiverArray},
	"find":          {ReceiverArray},
	"findIndex":     {ReceiverArray},
	"findLast":      {ReceiverArray},
	"findLastIndex": {ReceiverArray},
	"reduce":        {ReceiverArray},
	"reduceRight":   {ReceiverArray},
	"sort":          {ReceiverArray},
	"fill":          {ReceiverArray},
	"copyWithin":    {ReceiverArray},
	"splice":        {ReceiverArray},
	"flat":          {ReceiverArray},
	"flatMap":       {ReceiverArray},
	// Number.prototype
	"toFixed":        {ReceiverNumber},
	"toLocaleString": {ReceiverNumber},
	// Object.prototype
	"hasOwnProperty":       {ReceiverObject},
	"propertyIsEnumerable": {ReceiverObject},
	"toString":             {ReceiverObject, ReceiverArray, ReceiverFunction, ReceiverMap, ReceiverSet},
	"valueOf":              {ReceiverObject, ReceiverArray, ReceiverMap, ReceiverSet},
	// Object static methods
	"fromEntries": {ReceiverObject},
	// Function.prototype
	"call":  {ReceiverFunction},
	"apply": {ReceiverFunction},
	"bind":  {ReceiverFunction},
	// Promise.prototype
	"then":    {ReceiverPromise},
	"catch":   {ReceiverPromise},
	"finally": {ReceiverPromise},
	// Map.prototype / Set.prototype / WeakMap.prototype
	"get":     {ReceiverMap, ReceiverWeakMap},
	"set":     {ReceiverMap, ReceiverWeakMap},
	"has":     {ReceiverMap, ReceiverSet, ReceiverWeakMap},
	"delete":  {ReceiverMap, ReceiverSet, ReceiverWeakMap},
	"add":     {ReceiverSet},
	"clear":   {ReceiverMap, ReceiverSet},
	"keys":    {ReceiverMap, ReceiverSet},
	"values":  {ReceiverMap, ReceiverSet},
	"entries": {ReceiverMap, ReceiverSet},
	// Host-served style surfaces (Pi theme proxy). The members are provided
	// by the host bridge; the runtime proxy fails closed with a named error
	// when the style surface is not served in the current context.
	"fg":            {ReceiverObject},
	"bg":            {ReceiverObject},
	"bold":          {ReceiverObject},
	"italic":        {ReceiverObject},
	"underline":     {ReceiverObject},
	"inverse":       {ReceiverObject},
	"strikethrough": {ReceiverObject},
	"style":         {ReceiverObject},
	"getFgAnsi":     {ReceiverObject},
	"getBgAnsi":     {ReceiverObject},
	// Host-served TUI surface (Pi custom-overlay factory). The first factory
	// argument is the host-owned TUI object; requestRender is provided by the
	// host bridge, not declared in extension source.
	"requestRender": {ReceiverObject},
	// Node event-target surface. addEventListener/removeEventListener are the
	// standard EventTarget members (AbortSignal and friends are host-served).
	"addEventListener":    {ReceiverObject},
	"removeEventListener": {ReceiverObject},
	// node:child_process surface. kill is the ChildProcess member and end is the
	// writable-stream member; both objects are host-served and opaque to source.
	"kill": {ReceiverObject},
	"end":  {ReceiverObject},
	// Date.prototype members served by the runtime Date object.
	"getTime":            {ReceiverObject},
	"toISOString":        {ReceiverObject},
	"toLocaleDateString": {ReceiverObject},
	"toLocaleTimeString": {ReceiverObject},
	"toTimeString":       {ReceiverObject},
	"getFullYear":        {ReceiverObject},
	"getMonth":           {ReceiverObject},
	"getDate":            {ReceiverObject},
	"getDay":             {ReceiverObject},
	"getHours":           {ReceiverObject},
	"getMinutes":         {ReceiverObject},
	"getSeconds":         {ReceiverObject},
	"getMilliseconds":    {ReceiverObject},
	"setTime":            {ReceiverObject},
	"setDate":            {ReceiverObject},
	"setHours":           {ReceiverObject},
}

// Supported reports whether name has a conformant runtime implementation.
func Supported(name string) bool {
	_, ok := methodReceivers[name]
	return ok
}

// Receivers returns the intrinsic families that implement name.
func Receivers(name string) []Receiver {
	return append([]Receiver(nil), methodReceivers[name]...)
}

// Classify infers an intrinsic family from a TypeScript type rendering.
func Classify(typeText string) Receiver {
	t := strings.ToLower(typeText)
	switch {
	case strings.Contains(t, "regexp"):
		return ReceiverRegExp
	case t == "weakmap" || strings.HasPrefix(t, "weakmap<"):
		return ReceiverWeakMap
	case t == "map" || strings.HasPrefix(t, "map<"):
		return ReceiverMap
	case t == "set" || strings.HasPrefix(t, "set<"):
		return ReceiverSet
	case strings.Contains(t, "number"):
		return ReceiverNumber
	case strings.Contains(t, "promise") || strings.Contains(t, "thenable"):
		return ReceiverPromise
	case strings.Contains(t, "string"):
		return ReceiverString
	case strings.Contains(t, "array<") || strings.Contains(t, "readonlyarray<") || strings.HasSuffix(t, "[]"):
		return ReceiverArray
	case strings.Contains(t, "=>") || strings.Contains(t, "function"):
		return ReceiverFunction
	case strings.Contains(t, "object") || strings.Contains(t, "record<"):
		return ReceiverObject
	default:
		return ReceiverUnknown
	}
}

// Allows reports whether name may be accessed on a value of the given type.
// Unknown (user-defined or untyped) receivers may use any catalogued method;
// unknown method names are always rejected.
func Allows(typeText, name string) bool {
	receivers, ok := methodReceivers[name]
	if !ok {
		return false
	}
	class := Classify(typeText)
	if class == ReceiverUnknown {
		return true
	}
	for _, r := range receivers {
		if r == class || r == ReceiverObject {
			return true
		}
	}
	return false
}
