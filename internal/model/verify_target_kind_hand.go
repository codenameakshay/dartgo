package model

var targetKindDisplayStrings = [...]string{"classes", "constructors", "directives", "enums", "enum values", "extensions", "extension types", "fields", "top-level functions", "libraries", "getters", "methods", "mixins", "optional parameters", "overridable members", "parameters", "setters", "top-level variables", "types (classes, enums, mixins, or typedefs)", "typedefs", "type parameters", "export directives", "import directives", "\"part of\" directives"}

// DisplayString is meta's TargetKind.displayString.
func (k TargetKind) DisplayString() string { return targetKindDisplayStrings[k] }
