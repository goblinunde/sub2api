package main

import (
	"log"

	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
	"entgo.io/ent/schema/field"
)

func main() {
	cfg := &gen.Config{
		IDType: &field.TypeInfo{Type: field.TypeInt64},
	}

	if err := entc.Generate("./ent/schema", cfg, entc.FeatureNames(
		"sql/upsert",
		"intercept",
		"sql/execquery",
		"sql/lock",
	)); err != nil {
		log.Fatal(err)
	}
}
