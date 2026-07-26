// Command genvectors prints deterministic transaction golden vectors (0x02
// DynamicFee and 0x16 FeeDelegate) as JSON, sourced from the Go SDK. The output
// is pasted into conformance/vectors/core.json so the TypeScript SDK can be held
// to byte-identical results. Signatures are deterministic (RFC 6979).
//
// Run: go run ./cmd/genvectors
package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/0xmhha/accounts/crypto"
	"github.com/0xmhha/accounts/tx"
	"github.com/0xmhha/accounts/types"
)

func hx(b []byte) string { return "0x" + hex.EncodeToString(b) }

func main() {
	senderKey, _ := crypto.PrivKeyFromBytes(mustHex("4646464646464646464646464646464646464646464646464646464646464646"))
	feePayerKey, _ := crypto.PrivKeyFromBytes(mustHex("0000000000000000000000000000000000000000000000000000000000000001"))
	to, _ := types.HexToAddress("0x3535353535353535353535353535353535353535")
	chainID := big.NewInt(8283)

	// 0x02 DynamicFee.
	dyn := &tx.DynamicFeeTx{
		ChainID: chainID, Nonce: 3, GasTipCap: big.NewInt(1_000_000_000), GasFeeCap: big.NewInt(20_000_000_000),
		Gas: 21000, To: &to, Value: big.NewInt(1_000_000_000_000_000_000),
	}
	_ = dyn.Sign(senderKey)
	dynVec := map[string]any{
		"privKey": "0x4646464646464646464646464646464646464646464646464646464646464646",
		"chainId": 8283, "nonce": 3, "gasTipCap": "1000000000", "gasFeeCap": "20000000000",
		"gas": 21000, "to": to.Hex(), "value": "1000000000000000000",
		"sigHash": hx(dyn.SigHash()),
		"v":       dyn.V.Int64(), "r": hx(dyn.R.Bytes()), "s": hx(dyn.S.Bytes()),
		"raw": hx(dyn.Encode()),
	}

	// 0x16 FeeDelegate.
	fd := &tx.FeeDelegateTx{Sender: tx.DynamicFeeTx{
		ChainID: chainID, Nonce: 5, GasTipCap: big.NewInt(1_000_000_000), GasFeeCap: big.NewInt(20_000_000_000),
		Gas: 21000, To: &to, Value: big.NewInt(500_000_000_000_000_000),
	}}
	_ = fd.Sign(senderKey, feePayerKey)
	fpHash, _ := fd.FeePayerSigHash()
	raw16, _ := fd.Encode()
	fdVec := map[string]any{
		"senderKey":   "0x4646464646464646464646464646464646464646464646464646464646464646",
		"feePayerKey": "0x0000000000000000000000000000000000000000000000000000000000000001",
		"chainId":     8283, "nonce": 5, "gasTipCap": "1000000000", "gasFeeCap": "20000000000",
		"gas": 21000, "to": to.Hex(), "value": "500000000000000000",
		"feePayer":        fd.FeePayer.Hex(),
		"senderSigHash":   hx(fd.SenderSigHash()),
		"feePayerSigHash": hx(fpHash),
		"senderV":         fd.Sender.V.Int64(), "senderR": hx(fd.Sender.R.Bytes()), "senderS": hx(fd.Sender.S.Bytes()),
		"fv": fd.FV.Int64(), "fr": hx(fd.FR.Bytes()), "fs": hx(fd.FS.Bytes()),
		"raw": hx(raw16),
	}

	out, _ := json.MarshalIndent(map[string]any{"dynamicFee": dynVec, "feeDelegate": fdVec}, "", "  ")
	fmt.Println(string(out))
}

func mustHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}
