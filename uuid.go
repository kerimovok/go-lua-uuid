package uuid

import (
	"github.com/google/uuid"
	lua "github.com/yuin/gopher-lua"
)

// Loader loads the uuid module
func Loader(L *lua.LState) int {
	mod := L.SetFuncs(L.NewTable(), exports)
	L.Push(mod)
	return 1
}

var exports = map[string]lua.LGFunction{
	"new":      newUUID,
	"v4":       v4,
	"parse":    parse,
	"is_valid": isValid,
}

// newUUID generates a new UUID v4
// Usage: uuid.new() -> string
func newUUID(L *lua.LState) int {
	id := uuid.New()
	L.Push(lua.LString(id.String()))
	return 1
}

// v4 generates a new UUID v4 (alias for new)
// Usage: uuid.v4() -> string
func v4(L *lua.LState) int {
	id := uuid.New()
	L.Push(lua.LString(id.String()))
	return 1
}

// parse parses a UUID string and validates it
// Usage: uuid.parse(str) -> string, error
func parse(L *lua.LState) int {
	str := L.CheckString(1)

	id, err := uuid.Parse(str)
	if err != nil {
		L.Push(lua.LNil)
		L.Push(lua.LString(err.Error()))
		return 2
	}

	L.Push(lua.LString(id.String()))
	return 1
}

// isValid checks if a string is a valid UUID
// Usage: uuid.is_valid(str) -> boolean
func isValid(L *lua.LState) int {
	str := L.CheckString(1)

	_, err := uuid.Parse(str)
	L.Push(lua.LBool(err == nil))
	return 1
}
