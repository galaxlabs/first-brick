package doctype

import "testing"

func TestSlugifyNames(t *testing.T) {
	tests := map[string]string{
		"Core":            "core",
		"DocField":        "docfield",
		"DocType Action":  "doctype_action",
		"Customer Group":  "customer_group",
		"123 Test":        "dt_123_test",
		"  Weird--Name  ": "weird_name",
	}

	for input, expected := range tests {
		if got := SlugifyDocTypeName(input); got != expected {
			t.Fatalf("SlugifyDocTypeName(%q) = %q, expected %q", input, got, expected)
		}
	}
}

func TestBuildDocTypeJSONPath(t *testing.T) {
	got, err := BuildDocTypeJSONPath("Selling", "Customer Group")
	if err != nil {
		t.Fatal(err)
	}

	expected := "modules/selling/doctype/customer_group/customer_group.json"
	if got != expected {
		t.Fatalf("BuildDocTypeJSONPath() = %q, expected %q", got, expected)
	}
}
