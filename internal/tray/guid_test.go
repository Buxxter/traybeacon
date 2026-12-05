package tray

import "testing"

func TestGUIDForIsStable(t *testing.T) {
	t.Parallel()

	first := GUIDFor("Electricity")
	second := GUIDFor("Electricity")
	if first != second {
		t.Fatal("GUIDFor is not deterministic")
	}
	if first == GUIDFor("Backup") {
		t.Fatal("different names produced the same GUID")
	}
}

func TestGUIDForVersionAndVariant(t *testing.T) {
	t.Parallel()

	guid := GUIDFor("DeepSeek API")
	if version := guid.Data3 >> 12; version != 5 {
		t.Errorf("version nibble = %d, want 5", version)
	}
	if variant := guid.Data4[0] >> 6; variant != 2 {
		t.Errorf("variant bits = %d, want 2", variant)
	}
}
