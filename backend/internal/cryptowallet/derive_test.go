package cryptowallet

import (
	"strings"
	"testing"

	"github.com/tyler-smith/go-bip39"
)

func TestEVMKeyBIP39Vector(t *testing.T) {
	const mnemonic = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	const expected = "0x9858EfFD232B4033E47d90003D41EC34EcaEda94"
	d, err := NewDeriver(mnemonic)
	if err != nil {
		t.Fatal(err)
	}
	_, address, err := d.EVMKey(0)
	if err != nil {
		t.Fatal(err)
	}
	if address.Hex() != expected {
		t.Fatalf("address = %s, want %s", address.Hex(), expected)
	}
}

func TestNewMnemonicIsValid24Words(t *testing.T) {
	mnemonic, err := NewMnemonic()
	if err != nil {
		t.Fatal(err)
	}
	if !bip39.IsMnemonicValid(mnemonic) {
		t.Fatalf("generated invalid mnemonic: %q", mnemonic)
	}
	if got := len(strings.Fields(mnemonic)); got != 24 {
		t.Fatalf("word count = %d, want 24", got)
	}
}

func TestDeriverRejectsInvalidMnemonicAndIndex(t *testing.T) {
	if _, err := NewDeriver("not a valid mnemonic"); err == nil {
		t.Fatal("expected invalid mnemonic error")
	}
	d, err := NewDeriver("abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.EVMKey(1 << 31); err == nil {
		t.Fatal("expected hardened leaf index to be rejected")
	}
}
