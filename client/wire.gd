extends RefCounted
# Fixed subset of JSON Schema used by wire.schema.json. Raw frames never
# control the schema. Unknown fields and fractional numbers fail closed.
static var schema:Dictionary

static func valid(payload:Variant,kind:String) -> bool:
    if not schema:
        var doc=JSON.parse_string(FileAccess.get_file_as_string("res://wire.schema.json"))
        if not doc is Dictionary or not doc.has("$defs"):
            return false
        schema=doc["$defs"]
    if not schema.has(kind):
        return false
    return matches(payload,schema[kind])

static func matches(value:Variant,rule:Dictionary) -> bool:
    if rule.has("$ref"):
        return matches(value,schema[rule["$ref"].get_file()])
    if rule.has("enum"):
        return value in rule["enum"]
    if rule.has("const"):
        return value==rule["const"]
    match rule.get("type",""):
        "object":
            if not value is Dictionary:
                return false
            if not rule.has("properties"):
                for n in value.values():
                    if not matches(n,rule.additionalProperties):
                        return false
                return true
            if value.size()!=rule.required.size():
                return false
            for k in rule.required:
                if not value.has(k) or not matches(value[k],rule.properties[k]):
                    return false
            return true
        "string":
            if not value is String:
                return false
            if rule.has("pattern") and RegEx.create_from_string(rule.pattern).search(value)==null:
                return false
            return value.length()>=rule.get("minLength",0) and value.length()<=rule.get("maxLength",1048576)
        "integer":
            return (value is int or value is float) and is_finite(float(value)) and absf(float(value))<2147483648 and float(value)==floorf(float(value))
        "boolean":
            return value is bool
        "array":
            if not value is Array:
                return false
            for item in value:
                if not matches(item,rule.items):
                    return false
            return true
    return false
