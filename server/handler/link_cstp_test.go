package handler

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCstpDataLenValid 验证 CSTP DATA 帧长度校验。
// 核心回归点：声明长度超过实际读取字节数时必须拒绝，
// 否则会把 sync.Pool 中残留的其它用户数据写回隧道造成信息泄露。
func TestCstpDataLenValid(t *testing.T) {
	ast := assert.New(t)

	tests := []struct {
		name    string
		dataLen uint16
		n       int
		want    bool
	}{
		// 合法：帧长恰好为头部 + 负载
		{"exact 1460 payload", 1460, 8 + 1460, true},
		{"small payload", 4, 12, true},
		{"empty payload", 0, 8, true},
		// 漏洞场景：声明长度大于实际读取字节数（PoC 中 36 字节帧声明 1460）
		{"declared larger than read", 1460, 36, false},
		{"one byte short", 9, 16, false},
		// 头部都不完整
		{"shorter than header", 0, 7, false},
		{"zero read", 0, 0, false},
		// 超过缓冲区上限
		{"exceeds buffer size", uint16(BufferSize), 8 + BufferSize, false},
		{"max uint16", 65535, BufferSize, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ast.Equal(tt.want, cstpDataLenValid(tt.dataLen, tt.n))
		})
	}
}

// TestCstpFrameLeakRejected 模拟攻击帧：从池中取得含残留数据的缓冲区，
// 写入一个头部声明大长度、但只收到少量字节的帧，验证切片长度不会越过 n。
func TestCstpFrameLeakRejected(t *testing.T) {
	ast := assert.New(t)

	pl := getPayload()
	defer putPayload(pl)

	// 模拟池中残留的敏感数据
	for i := range pl.Data {
		pl.Data[i] = 0xAB
	}

	frameLen := 36
	declaredLen := uint16(1460)
	binary.BigEndian.PutUint16(pl.Data[4:6], declaredLen)

	// 只有前 frameLen 字节属于当前帧
	ast.False(cstpDataLenValid(declaredLen, frameLen),
		"攻击帧必须被拒绝，不得按声明长度切片")
}
