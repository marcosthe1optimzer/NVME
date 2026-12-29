package platform

import "testing"

func TestDriverJoin(t *testing.T) {
	dev := []Driver{{Name: "Réseau 日本語", ID: "PCI_1", Code: "28"}, {Name: "Unmatched", ID: "PCI_2"}, {Name: "Mouse"}}
	pkg := []Driver{{ID: "pci_1", Provider: "Realtek", Version: "1.1"}, {ID: "PCI_3", Provider: "AMD", Version: "2.0"}, {Provider: "unrelated"}}
	rows := JoinDrivers(dev, pkg)
	if len(rows) != 5 || rows[0].Provider != "Realtek" || rows[0].Code != "28" || rows[0].Name != dev[0].Name || rows[1].Version != "" || rows[2].Provider != "" || rows[3].Present != "" || dev[0].Version != "" {
		t.Fatal(rows)
	}
}
func TestMissingProvider(t *testing.T) {
	var a []Driver
	if DecodeProvider(nil, &a) == nil || DecodeProvider([]byte("Error"), &a) == nil {
		t.Fatal("invalid provider accepted")
	}
	data := []byte(`[{"Name":"图形","ID":"123"}]`)
	if DecodeProvider(data, &a) != nil || JoinDrivers(a, nil)[0].Name != "图形" || len(JoinDrivers(nil, a)) != 1 {
		t.Fatal(a)
	}
}
