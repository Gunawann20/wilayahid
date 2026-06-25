package services_test

import (
	"context"
	"testing"

	jsondriver "wilayahid/internal/drivers/json"
	"wilayahid/internal/services"
)

func TestTreeAndAncestors(t *testing.T) {
	driver, err := jsondriver.New("../validator/testdata")
	if err != nil {
		t.Fatalf("create driver: %v", err)
	}

	svc := services.New(driver)
	ctx := context.Background()

	tree, err := svc.Tree(ctx, "32", 3)
	if err != nil {
		t.Fatalf("tree: %v", err)
	}
	if len(tree) != 1 || tree[0].Type != "province" {
		t.Fatalf("unexpected tree root: %+v", tree)
	}
	if len(tree[0].Children) != 1 || tree[0].Children[0].Type != "regency" {
		t.Fatalf("expected regency child: %+v", tree[0].Children)
	}
	if len(tree[0].Children[0].Children) != 1 {
		t.Fatalf("expected district child: %+v", tree[0].Children[0].Children)
	}

	ancestors, err := svc.Ancestors(ctx, "3201011001")
	if err != nil {
		t.Fatalf("ancestors: %v", err)
	}
	if ancestors.Type != "village" || len(ancestors.Ancestors) != 3 {
		t.Fatalf("unexpected ancestors: %+v", ancestors)
	}
	if ancestors.Ancestors[0].Type != "province" {
		t.Fatalf("expected province ancestor first: %+v", ancestors.Ancestors)
	}
}

func TestInferEntityType(t *testing.T) {
	cases := map[string]string{
		"32":          "province",
		"3201":        "regency",
		"320101":      "district",
		"3201011001":  "village",
	}

	for id, want := range cases {
		got, err := services.InferEntityType(id)
		if err != nil {
			t.Fatalf("infer %s: %v", id, err)
		}
		if string(got) != want {
			t.Fatalf("infer %s = %s, want %s", id, got, want)
		}
	}
}
