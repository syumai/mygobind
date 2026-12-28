package main

import (
	"encoding/json"
	"strings"
)

func projectSchema(keys []string) string {
	var actions []string
	for _, k := range keys {
		if name, ok := strings.CutPrefix(k, "Shell."); ok {
			actions = append(actions, name)
		}
	}
	names, err := json.Marshal(actions)
	if err != nil {
		panic(err)
	}
	return `{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://mygobind.syumai.dev/mygobind.schema.json",
  "title": "mygobind project (experimental)",
  "type": "object",
  "required": ["mygobind"],
  "$defs": {
    "strings": {"type": "array", "items": {"type": "string", "minLength": 1}},
    "endpoints": {
      "type": "array",
      "items": {
        "type": "object", "additionalProperties": false,
        "required": ["network", "host", "port"],
        "properties": {
          "network": {"enum": ["tcp", "udp"]},
          "host": {"type": "string", "minLength": 1},
          "port": {"type": "integer", "minimum": 1, "maximum": 65535}
        }
      }
    }
  },
  "properties": {
    "name": {"type": "string"},
    "version": {"type": "string", "default": "0.1.0"},
    "out": {"type": "string", "default": "dist"},
    "mygobind": {
      "type": "object", "required": ["entry"], "additionalProperties": false,
      "properties": {
        "webEntry":{"type":"string","pattern":"\\.(jsx?|tsx?)$"},
        "clientEntry":{"type":"string","pattern":"\\.(jsx?|tsx?)$"},
        "webRoot":{"type":"string","minLength":1},
        "entry": {"type": "string", "pattern": "\\.(js|ts|py|php|pl|rb)$"},
        "permissions": {
          "type": "object", "additionalProperties": false,
          "properties": {
            "webTemp":{"type":"boolean","default":false},
            "env": {"$ref": "#/$defs/strings"},
            "fs": {
              "type": "object", "required": ["root"], "additionalProperties": false,
              "properties": {
                "root": {"type": "string", "description": "Absolute host directory at runtime"},
                "write": {"type": "boolean", "default": false}
              }
            },
            "stdin": {"type": "boolean", "default": false},
            "stdout": {"type": "boolean", "default": true},
            "stderr": {"type": "boolean", "default": true},
            "resolve": {"$ref": "#/$defs/strings"},
            "dial": {"$ref": "#/$defs/endpoints"},
            "listen": {"$ref": "#/$defs/endpoints"},
            "exec": {"type": "array", "items": {"$ref": "#/$defs/strings", "minItems": 1}},
            "clipboard": {"type": "array", "items": {"enum": ["read", "write"]}},
            "shell": {"type": "array", "items": {"enum": ` + string(names) + `}}
          }
        }
      }
    }
  }
}
`
}
